BEGIN;
ALTER TABLE orchestrator.jobs DROP CONSTRAINT jobs_state_check;
ALTER TABLE orchestrator.jobs ADD CONSTRAINT jobs_state_check
    CHECK (state IN ('queued', 'running', 'succeeded', 'failed', 'cancelled'));

ALTER TABLE orchestrator.jobs ADD COLUMN attempt_limit bigint NOT NULL DEFAULT 3;

CREATE OR REPLACE FUNCTION orchestrator.claim_pdf_job(p_lease interval)
RETURNS SETOF orchestrator.jobs
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    IF p_lease IS NULL OR p_lease <= interval '0' OR p_lease > interval '5 minutes' THEN
        RAISE EXCEPTION 'invalid lease duration' USING ERRCODE = '22023';
    END IF;
    WITH exhausted AS (
        SELECT j.tenant_id, j.job_id FROM orchestrator.jobs AS j
        WHERE j.state = 'running' AND j.attempt >= j.attempt_limit AND j.lease_until <= clock_timestamp()
        ORDER BY j.lease_until, j.tenant_id, j.job_id
        LIMIT 100 FOR UPDATE SKIP LOCKED
    )
    UPDATE orchestrator.jobs AS j SET state = 'failed', lease_until = NULL
    FROM exhausted AS e WHERE j.tenant_id = e.tenant_id AND j.job_id = e.job_id;

    RETURN QUERY
    WITH candidate AS (
        SELECT j.tenant_id, j.job_id FROM orchestrator.jobs AS j
        WHERE j.attempt < j.attempt_limit AND (j.state = 'queued' OR
            (j.state = 'running' AND j.lease_until <= clock_timestamp()))
        ORDER BY j.created_at, j.tenant_id, j.job_id
        LIMIT 1 FOR UPDATE SKIP LOCKED
    )
    UPDATE orchestrator.jobs AS j
    SET state = 'running', attempt = j.attempt + 1, lease_until = clock_timestamp() + p_lease
    FROM candidate AS c
    WHERE j.tenant_id = c.tenant_id AND j.job_id = c.job_id
    RETURNING j.*;
END;
$$;

CREATE FUNCTION orchestrator.cancel_pdf_job(p_tenant text, p_job uuid)
RETURNS boolean
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    UPDATE orchestrator.jobs SET state = 'cancelled', lease_until = NULL
    WHERE tenant_id = p_tenant AND job_id = p_job AND state IN ('queued', 'running');
    RETURN FOUND;
END;
$$;

CREATE FUNCTION orchestrator.retry_pdf_job(p_tenant text, p_job uuid)
RETURNS boolean
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    UPDATE orchestrator.jobs SET state = 'queued', attempt_limit = attempt + 3
    WHERE tenant_id = p_tenant AND job_id = p_job AND state = 'failed';
    RETURN FOUND;
END;
$$;

COMMIT;
