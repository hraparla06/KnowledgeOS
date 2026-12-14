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
