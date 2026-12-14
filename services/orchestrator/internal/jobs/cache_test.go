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
	content := []byte("manifest")
	digest := fmt.Sprintf("%x", sha256.Sum256(content))
	path := filepath.Join(directory, digest+".json")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	artifact := strings.Repeat("a", 64)
	if err := storeManifestReference(root, "local", artifact, "profile-1", digest); err != nil {
		t.Fatal(err)
	}
	if got := cachedManifest(root, "local", artifact, "profile-1"); got != digest {
		t.Fatalf("cache returned %q, want %q", got, digest)
	}
	if got := cachedManifest(root, "local", artifact, "profile-2"); got != "" {
		t.Fatal("different extraction profile reused a manifest")
	}
	if err := os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := cachedManifest(root, "local", artifact, "profile-1"); got != "" {
		t.Fatal("corrupt manifest was reused")
	}
}
