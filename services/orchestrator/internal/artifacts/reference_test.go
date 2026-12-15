package artifacts

import (
	"encoding/json"
	"os"
	"testing"
)

func TestReferenceKeyIsScopedAndVersioned(t *testing.T) {
	data, err := os.ReadFile("../../../../contracts/artifacts/reference-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Reference Reference `json:"reference"`
		Key       string    `json:"key"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	ref := fixture.Reference
	if key, err := ref.Key("alice"); err != nil || key != fixture.Key {
		t.Fatalf("key = %q, error = %v", key, err)
	}
	if _, err := ref.Key("bob"); err == nil {
		t.Fatal("cross-tenant reference was accepted")
	}
	ref.Kind = "../manifest"
	if _, err := ref.Key("alice"); err == nil {
		t.Fatal("invalid artifact kind accepted")
	}
}
