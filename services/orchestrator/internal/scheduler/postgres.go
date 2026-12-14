package scheduler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

type Store struct {
	DB *sql.DB
}

type Claim struct {
	Stage string
	Fence int64
}

func (store Store) Register(ctx context.Context, tenant, workflow string, graph map[string][]string) error {
	if len(graph) == 0 || len(graph) > 256 {
		return errors.New("workflow must contain between 1 and 256 stages")
	}
	if _, err := Ready(graph, nil, nil); err != nil {
		return err
	}
	tx, err := store.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "INSERT INTO orchestrator.workflows (tenant_id, workflow_id) VALUES ($1,$2)", tenant, workflow); err != nil {
		return err
	}
	for stage, parents := range graph {
		encoded, err := json.Marshal(append([]string{}, parents...))
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO orchestrator.workflow_tasks (tenant_id, workflow_id, stage, parents)
			VALUES ($1, $2, $3, ARRAY(SELECT jsonb_array_elements_text($4::jsonb)))`,
			tenant, workflow, stage, string(encoded)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (store Store) Claim(ctx context.Context, tenant, workflow string) (Claim, bool, error) {
	var claim Claim
	err := store.DB.QueryRowContext(ctx, `
		SELECT stage, fence FROM orchestrator.claim_workflow_task($1, $2, interval '2 minutes')`,
		tenant, workflow).Scan(&claim.Stage, &claim.Fence)
	if errors.Is(err, sql.ErrNoRows) {
		return Claim{}, false, nil
	}
	return claim, err == nil, err
}

func (store Store) Finish(ctx context.Context, tenant, workflow string, claim Claim, digest *string) (bool, error) {
	var accepted bool
	err := store.DB.QueryRowContext(ctx, "SELECT orchestrator.finish_workflow_task($1,$2,$3,$4,$5)",
		tenant, workflow, claim.Stage, claim.Fence, digest).Scan(&accepted)
	return accepted, err
}

func (store Store) Cancel(ctx context.Context, tenant, workflow string) (bool, error) {
	var accepted bool
	err := store.DB.QueryRowContext(ctx, "SELECT orchestrator.cancel_workflow($1,$2)",
		tenant, workflow).Scan(&accepted)
	return accepted, err
}

// RunNext runs one ready stage. The handler returns a checksum for an immutable
// result. A failed handler releases the claim for retry within its budget.
func (store Store) RunNext(
	ctx context.Context, tenant, workflow string,
	run func(context.Context, Claim) (string, error),
) (bool, error) {
	claim, found, err := store.Claim(ctx, tenant, workflow)
	if err != nil || !found {
		return found, err
	}
	digest, taskErr := run(ctx, claim)
	var result *string
	if taskErr == nil {
		result = &digest
	}
	accepted, finishErr := store.Finish(ctx, tenant, workflow, claim, result)
	if finishErr == nil && !accepted {
		finishErr = errors.New("workflow task lease was lost")
	}
	return true, errors.Join(taskErr, finishErr)
}
