package scheduler

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestPostgresWorkflowExecution(t *testing.T) {
	dsn := os.Getenv("KNOWLEDGEOS_TEST_WORKFLOW_DSN")
	if dsn == "" {
		t.Skip("set KNOWLEDGEOS_TEST_WORKFLOW_DSN to a disposable migrated database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := Store{DB: db}
	var workflow string
	if err := db.QueryRowContext(ctx, "SELECT gen_random_uuid()").Scan(&workflow); err != nil {
		t.Fatal(err)
	}
	const tenant = "workflow-integration"
	if err := store.Register(ctx, tenant, workflow, map[string][]string{
		"text": nil, "images": nil, "publish": {"text", "images"},
	}); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM orchestrator.workflows WHERE tenant_id=$1 AND workflow_id=$2", tenant, workflow)

	type claimed struct {
		claim Claim
		found bool
		err   error
	}
	results := make(chan claimed, 2)
	for range 2 {
		go func() {
			claim, found, err := store.Claim(ctx, tenant, workflow)
			results <- claimed{claim, found, err}
		}()
	}
	roots := map[string]Claim{}
	for range 2 {
		result := <-results
		if result.err != nil || !result.found {
			t.Fatalf("claim: %+v", result)
		}
		roots[result.claim.Stage] = result.claim
	}
	if roots["text"].Fence != 1 || roots["images"].Fence != 1 {
		t.Fatalf("expected two distinct root claims: %+v", roots)
	}
	digest := strings.Repeat("a", 64)
	if ok, err := store.Finish(ctx, tenant, workflow, roots["text"], &digest); err != nil || !ok {
		t.Fatalf("complete text: %v, %v", ok, err)
	}
	if _, found, err := store.Claim(ctx, tenant, workflow); err != nil || found {
		t.Fatalf("publication was not blocked: %v, %v", found, err)
	}
	if ok, err := store.Finish(ctx, tenant, workflow, roots["images"], nil); err != nil || !ok {
		t.Fatalf("release images for retry: %v, %v", ok, err)
	}

	for _, expected := range []Claim{{Stage: "images", Fence: 2}, {Stage: "publish", Fence: 1}} {
		ran, err := store.RunNext(ctx, tenant, workflow, func(_ context.Context, claim Claim) (string, error) {
			if claim != expected {
				t.Errorf("ran %+v, want %+v", claim, expected)
			}
			return digest, nil
		})
		if err != nil || !ran {
			t.Fatalf("execute %s: %v, %v", expected.Stage, ran, err)
		}
	}
	if _, found, err := store.Claim(ctx, tenant, workflow); err != nil || found {
		t.Fatalf("completed workflow still had work: %v, %v", found, err)
	}
}
