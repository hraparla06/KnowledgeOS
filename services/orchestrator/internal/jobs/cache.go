package jobs

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func manifestReference(root, tenant, artifact, profile string) string {
	fingerprint := sha256.Sum256([]byte(profile + "\x00" + artifact))
	return filepath.Join(root, tenant, "extraction-cache", fmt.Sprintf("%x", fingerprint))
}

func cachedManifest(root, tenant, artifact, profile string) string {
	if profile == "" {
		return ""
	}
	file, err := os.Open(manifestReference(root, tenant, artifact, profile))
	if err != nil {
		return ""
	}
	defer file.Close()
	reference, err := io.ReadAll(io.LimitReader(file, 65))
	digest := string(reference)
	if err != nil || !digestPattern.MatchString(digest) || verifyExtractionManifest(root, tenant, digest, artifact) != nil {
		return ""
	}
	return digest
}

func storeManifestReference(root, tenant, artifact, profile, digest string) error {
	if profile == "" {
		return nil
	}
	path := manifestReference(root, tenant, artifact, profile)
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	staged, err := os.CreateTemp(directory, ".reference-")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	defer staged.Close()
	if _, err := staged.WriteString(digest); err != nil {
		return err
	}
	if err := staged.Sync(); err != nil {
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	return os.Rename(staged.Name(), path)
}
