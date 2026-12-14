BEGIN;

CREATE TABLE orchestrator.workflows (
    tenant_id text NOT NULL,
    workflow_id uuid NOT NULL,
    cancelled boolean NOT NULL DEFAULT false,
    PRIMARY KEY (tenant_id, workflow_id)
);

CREATE TABLE orchestrator.workflow_tasks (
    tenant_id text NOT NULL,
    workflow_id uuid NOT NULL,
    stage text NOT NULL,
    parents text[] NOT NULL,
    state text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'running', 'succeeded', 'failed', 'cancelled')),
    fence bigint NOT NULL DEFAULT 0,
    attempt_limit bigint NOT NULL DEFAULT 3,
    lease_until timestamptz,
    output_sha256 text CHECK (output_sha256 ~ '^[0-9a-f]{64}$'),
    PRIMARY KEY (tenant_id, workflow_id, stage),
    FOREIGN KEY (tenant_id, workflow_id) REFERENCES orchestrator.workflows ON DELETE CASCADE,
    CHECK ((state = 'running') = (lease_until IS NOT NULL)),
    CHECK ((state = 'succeeded') = (output_sha256 IS NOT NULL))
);

CREATE FUNCTION orchestrator.claim_workflow_task(p_tenant text, p_workflow uuid, p_lease interval)
RETURNS SETOF orchestrator.workflow_tasks
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    IF p_lease IS NULL OR p_lease <= interval '0' OR p_lease > interval '5 minutes' THEN
        RAISE EXCEPTION 'invalid lease duration' USING ERRCODE = '22023';
    END IF;
    PERFORM 1 FROM orchestrator.workflows AS w
    WHERE w.tenant_id = p_tenant AND w.workflow_id = p_workflow AND NOT w.cancelled
    FOR UPDATE;
    IF NOT FOUND THEN RETURN; END IF;

    UPDATE orchestrator.workflow_tasks AS t SET state = 'failed', lease_until = NULL
    WHERE t.tenant_id = p_tenant AND t.workflow_id = p_workflow AND t.state = 'running'
      AND t.fence >= t.attempt_limit AND t.lease_until <= clock_timestamp();

    RETURN QUERY
    WITH candidate AS (
        SELECT t.stage FROM orchestrator.workflow_tasks AS t
        WHERE t.tenant_id = p_tenant AND t.workflow_id = p_workflow
          AND t.fence < t.attempt_limit
          AND (t.state = 'queued' OR (t.state = 'running' AND t.lease_until <= clock_timestamp()))
          AND NOT EXISTS (
              SELECT 1 FROM unnest(t.parents) AS required(parent_stage)
              WHERE NOT EXISTS (
                  SELECT 1 FROM orchestrator.workflow_tasks AS parent
                  WHERE parent.tenant_id = t.tenant_id AND parent.workflow_id = t.workflow_id
                    AND parent.stage = required.parent_stage AND parent.state = 'succeeded'
              )
          )
        ORDER BY t.stage LIMIT 1
    )
    UPDATE orchestrator.workflow_tasks AS t
    SET state = 'running', fence = t.fence + 1, lease_until = clock_timestamp() + p_lease
    FROM candidate AS c
    WHERE t.tenant_id = p_tenant AND t.workflow_id = p_workflow AND t.stage = c.stage
    RETURNING t.*;
END;
$$;

CREATE FUNCTION orchestrator.finish_workflow_task(
    p_tenant text, p_workflow uuid, p_stage text, p_fence bigint, p_digest text
) RETURNS boolean
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    UPDATE orchestrator.workflow_tasks AS t
    SET state = CASE WHEN p_digest IS NULL AND t.fence >= t.attempt_limit THEN 'failed'
                     WHEN p_digest IS NULL THEN 'queued' ELSE 'succeeded' END,
        lease_until = NULL, output_sha256 = p_digest
    WHERE t.tenant_id = p_tenant AND t.workflow_id = p_workflow AND t.stage = p_stage
      AND t.state = 'running' AND t.fence = p_fence AND t.lease_until > clock_timestamp();
    RETURN FOUND;
END;
$$;

CREATE FUNCTION orchestrator.cancel_workflow(p_tenant text, p_workflow uuid) RETURNS boolean
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    UPDATE orchestrator.workflows SET cancelled = true
    WHERE tenant_id = p_tenant AND workflow_id = p_workflow AND NOT cancelled;
    IF NOT FOUND THEN RETURN false; END IF;

    UPDATE orchestrator.workflow_tasks SET state = 'cancelled', lease_until = NULL
    WHERE tenant_id = p_tenant AND workflow_id = p_workflow AND state IN ('queued', 'running');
    RETURN true;
END;
$$;

COMMIT;
