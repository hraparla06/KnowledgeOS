package pdfapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestStagePDFReusesVerifiedContent(t *testing.T) {
	root := t.TempDir()
	content := []byte("%PDF-1.4")
	hash := sha256.Sum256(content)
	key := hex.EncodeToString(hash[:])
	for range 2 {
		if err := stagePDF(root, key, content); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, localTenant, "pdf", key+".pdf")
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, content) {
		t.Fatalf("invalid artifact: %q (%v)", got, err)
	}
	if err := os.WriteFile(path, []byte("corruption"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := stagePDF(root, key, content); err == nil {
		t.Fatal("reused a corrupted artifact")
	}
}

func TestPortableManifestReadFailsClosed(t *testing.T) {
	root, portable := t.TempDir(), t.TempDir()
	content := []byte(`{"schema_version":1,"spans":[{"page":1,"text":"evidence"}]}`)
	hash := sha256.Sum256(content)
	digest := hex.EncodeToString(hash[:])
	legacy := filepath.Join(root, localTenant, "manifest", digest+".json")
	path := filepath.Join(portable, "v1", localTenant, "manifest", digest)
	for _, target := range []string{legacy, path} {
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	hits, err := readManifest(root, portable, digest, "version")
	if err != nil || len(hits) != 1 || hits[0].Snippet != "evidence" {
		t.Fatalf("portable read: %v, %v", hits, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := readManifest(root, portable, digest, "version"); err == nil {
		t.Fatal("portable read unexpectedly used the legacy copy")
	}
	if _, err := readManifest(root, "", digest, "version"); err != nil {
		t.Fatalf("legacy read: %v", err)
	}
}
