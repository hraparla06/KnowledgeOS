package jobs

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCachedManifestRequiresMatchingFingerprintAndContent(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "local", "manifest")
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	artifact := strings.Repeat("a", 64)
	content := fmt.Appendf(nil, `{"schema_version":1,"source_sha256":%q}`, artifact)
	digest := fmt.Sprintf("%x", sha256.Sum256(content))
	path := filepath.Join(directory, digest+".json")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	if err := storeManifestReference(root, "local", artifact, "profile-1", digest); err != nil {
		t.Fatal(err)
	}
	if got := cachedManifest(root, "local", artifact, "profile-1"); got != digest {
		t.Fatalf("cache returned %q, want %q", got, digest)
	}
	if got := cachedManifest(root, "local", artifact, "profile-2"); got != "" {
		t.Fatal("different extraction profile reused a manifest")
	}
	other := strings.Repeat("b", 64)
	if err := storeManifestReference(root, "local", other, "profile-1", digest); err != nil {
		t.Fatal(err)
	}
	if got := cachedManifest(root, "local", other, "profile-1"); got != "" {
		t.Fatal("reused a valid manifest belonging to a different source")
	}
	if err := os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := cachedManifest(root, "local", artifact, "profile-1"); got != "" {
		t.Fatal("corrupt manifest was reused")
	}
}

func TestExtractionManifestRejectsUnsupportedVersion(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "local", "manifest")
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	artifact := strings.Repeat("a", 64)
	for _, content := range [][]byte{
		fmt.Appendf(nil, `{"source_sha256":%q}`, artifact),
		fmt.Appendf(nil, `{"schema_version":2,"source_sha256":%q}`, artifact),
	} {
		digest := fmt.Sprintf("%x", sha256.Sum256(content))
		if err := os.WriteFile(filepath.Join(directory, digest+".json"), content, 0600); err != nil {
			t.Fatal(err)
		}
		if err := verifyExtractionManifest(root, "local", digest, artifact); err == nil {
			t.Fatalf("accepted unsupported manifest: %s", content)
		}
	}
}
