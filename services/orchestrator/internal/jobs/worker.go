package jobs

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type PDFWorker struct {
	VerifyS3             bool
	Catalog              *sql.DB
	Jobs                 *sql.DB
	ArtifactRoot         string
	PortableArtifactRoot string
	Python               string
	WorkerDir            string
	CacheProfile         string
}

func (worker PDFWorker) ProcessNext(ctx context.Context) error {
	var tenant, job, version string
	var attempt int64
	err := worker.Jobs.QueryRowContext(ctx, `
		SELECT tenant_id, job_id, source_version_id, attempt
		FROM orchestrator.claim_pdf_job(interval '2 minutes')`,
	).Scan(&tenant, &job, &version, &attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	artifact, err := worker.sourceDigest(ctx, tenant, version)
	if err != nil {
		return err
	}
	digest := cachedManifest(worker.ArtifactRoot, tenant, artifact, worker.CacheProfile)
	if digest != "" && worker.verifyResult(ctx, tenant, digest, artifact) != nil {
		digest = ""
	}
	if digest == "" {
		digest, err = worker.extract(ctx, tenant, artifact)
		if err != nil {
			return err
		}
		if err := worker.verifyResult(ctx, tenant, digest, artifact); err != nil {
			return err
		}
		// The cache is optional. A failed reference write does not discard a valid result.
		_ = storeManifestReference(worker.ArtifactRoot, tenant, artifact, worker.CacheProfile, digest)
	}

	var accepted bool
	err = worker.Jobs.QueryRowContext(ctx,
		"SELECT orchestrator.complete_pdf_job($1, $2, $3, $4)",
		tenant, job, attempt, digest,
	).Scan(&accepted)
	if err != nil {
		return err
	}
	if !accepted {
		return errors.New("PDF job lease expired before acceptance")
	}
	return nil
}

func (worker PDFWorker) extract(ctx context.Context, tenant, artifact string) (string, error) {
	base := filepath.Join(worker.ArtifactRoot, tenant)
	destination := filepath.Join(base, "manifest")
	if err := os.MkdirAll(destination, 0700); err != nil {
		return "", err
	}

	command := exec.CommandContext(ctx, worker.Python, "-B", "-m", "knowledgeos_worker.pdf_task",
		filepath.Join(base, "pdf", artifact+".pdf"), artifact, destination)
	command.Dir = worker.WorkerDir
	output, err := command.Output()
	if err != nil {
		return "", errors.New("PDF extraction failed")
	}
	filename := strings.TrimSpace(string(output))
	digest, valid := strings.CutSuffix(filename, ".json")
	if !valid || !digestPattern.MatchString(digest) {
		return "", errors.New("PDF worker returned an invalid manifest reference")
	}

	return digest, nil
}

func (worker PDFWorker) sourceDigest(ctx context.Context, tenant, version string) (string, error) {
	if tenant != "local" {
		return "", errors.New("unsupported PDF artifact scope")
	}
	var artifact string
	err := worker.Catalog.QueryRowContext(ctx, `
		SELECT artifact_sha256 FROM catalog.source_versions
		WHERE tenant_id = $1 AND source_version_id = $2`, tenant, version,
	).Scan(&artifact)
	if err != nil {
		return "", err
	}
	if !digestPattern.MatchString(artifact) {
		return "", errors.New("invalid PDF source digest")
	}
	return artifact, nil
}
