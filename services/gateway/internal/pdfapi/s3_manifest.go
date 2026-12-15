package pdfapi

import (
	"context"
	"errors"
	"io"
	"os/exec"
)

func (backend PostgresBackend) readPublishedManifest(ctx context.Context, digest, version string) ([]Hit, error) {
	if !backend.S3ManifestReads {
		return readManifest(backend.ArtifactRoot, backend.PortableArtifactRoot, digest, version)
	}
	const limit = 32 << 20
	if !sha256Hex.MatchString(digest) {
		return nil, errors.New("invalid manifest digest")
	}
	task, cancel := context.WithCancel(ctx)
	defer cancel()
	command := exec.CommandContext(task, "/opt/artifact-python/bin/python", "-B", "-m",
		"knowledgeos_worker.verify_artifact", localTenant, digest, "--emit")
	command.Dir = "/opt/artifact-worker"
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(output, limit+1))
	if readErr != nil || len(data) > limit {
		cancel()
	}
	if err := command.Wait(); err != nil || readErr != nil {
		return nil, errors.New("S3 manifest read failed")
	}
	return decodeManifest(data, digest, version)
}
