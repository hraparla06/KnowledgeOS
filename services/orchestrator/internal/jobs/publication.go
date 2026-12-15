package jobs

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// PublishNext transfers an accepted worker result to the catalog. The catalog
// function is replay-safe if the job checkpoint cannot be written immediately.
func (worker PDFWorker) PublishNext(ctx context.Context) error {
	tx, err := worker.Jobs.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var job, tenant, version, digest string
	err = tx.QueryRowContext(ctx, `
		SELECT job_id, tenant_id, source_version_id, manifest_sha256
		FROM orchestrator.jobs
		WHERE state = 'succeeded' AND published_at IS NULL AND EXISTS (
            SELECT 1 FROM orchestrator.ready_job_stages AS ready
            WHERE ready.tenant_id = jobs.tenant_id AND ready.job_id = jobs.job_id
              AND ready.stage = 'publish'
        )
		ORDER BY created_at, job_id LIMIT 1 FOR UPDATE SKIP LOCKED`,
	).Scan(&job, &tenant, &version, &digest)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if tenant != "local" || !digestPattern.MatchString(digest) {
		return errors.New("invalid manifest reference")
	}
	artifact, err := worker.sourceDigest(ctx, tenant, version)
	if err != nil {
		return err
	}
	if err := worker.verifyResult(ctx, tenant, digest, artifact); err != nil {
		return err
	}

	var generation sql.NullString
	err = worker.Catalog.QueryRowContext(ctx, `
		SELECT catalog.publish_pdf_generation(c.tenant_id, c.collection_id,
			v.source_version_id, $3, c.active_generation_id)
		FROM catalog.source_versions AS v
		JOIN catalog.sources AS s ON s.tenant_id = v.tenant_id AND s.source_id = v.source_id
		JOIN catalog.collections AS c ON c.tenant_id = s.tenant_id AND c.collection_id = s.collection_id
		WHERE v.tenant_id = $1 AND v.source_version_id = $2`, tenant, version, digest).Scan(&generation)
	if err != nil {
		return err
	}
	if !generation.Valid {
		return errors.New("catalog publication conflicted with another update")
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE orchestrator.jobs SET published_at = clock_timestamp()
		WHERE tenant_id = $1 AND job_id = $2`, tenant, job); err != nil {
		return err
	}
	return tx.Commit()
}

func verifyExtractionManifest(root, tenant, digest, artifact string) error {
	return verifyManifestFile(filepath.Join(root, tenant, "manifest", digest+".json"), digest, artifact)
}

func (worker PDFWorker) verifyResult(ctx context.Context, tenant, digest, artifact string) error {
	if worker.VerifyS3 {
		if err := verifyExtractionManifest(worker.ArtifactRoot, tenant, digest, artifact); err != nil {
			return err
		}
		info, err := os.Stat(filepath.Join(worker.ArtifactRoot, tenant, "manifest", digest+".json"))
		if err != nil {
			return err
		}
		command := exec.CommandContext(ctx, worker.Python, "-B", "-m",
			"knowledgeos_worker.verify_artifact", tenant, digest, strconv.FormatInt(info.Size(), 10))
		command.Dir = worker.WorkerDir
		if err := command.Run(); err != nil {
			return errors.New("S3 manifest verification failed")
		}
		return nil
	}
	if worker.PortableArtifactRoot == "" {
		return verifyExtractionManifest(worker.ArtifactRoot, tenant, digest, artifact)
	}
	return verifyManifestFile(filepath.Join(worker.PortableArtifactRoot, "v1", tenant, "manifest", digest), digest, artifact)
}

func verifyManifestFile(path, digest, artifact string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	const maxManifest = 32 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxManifest+1))
	if err != nil {
		return err
	}
	hash := sha256.Sum256(data)
	if len(data) > maxManifest || hex.EncodeToString(hash[:]) != digest {
		return errors.New("manifest failed content verification")
	}
	var manifest struct {
		Version int    `json:"schema_version"`
		Source  string `json:"source_sha256"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	if manifest.Version != 1 {
		return errors.New("unsupported extraction manifest version")
	}
	if manifest.Source != artifact {
		return errors.New("manifest does not match source artifact")
	}
	return nil
}
