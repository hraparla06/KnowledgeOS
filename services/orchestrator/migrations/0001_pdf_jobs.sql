BEGIN;
CREATE SCHEMA orchestrator;

CREATE TABLE orchestrator.jobs (
    tenant_id text NOT NULL,
    job_id uuid NOT NULL,
    source_version_id uuid NOT NULL,
    state text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'running', 'succeeded')),
    attempt bigint NOT NULL DEFAULT 0,
    lease_until timestamptz,
    manifest_sha256 text CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (tenant_id, job_id),
    CHECK ((state = 'running') = (lease_until IS NOT NULL)),
    CHECK ((state = 'succeeded') = (manifest_sha256 IS NOT NULL))
);

CREATE TABLE orchestrator.inbox (
    tenant_id text NOT NULL,
    event_id uuid NOT NULL,
    job_id uuid NOT NULL,
    PRIMARY KEY (tenant_id, event_id)
);

CREATE FUNCTION orchestrator.accept_registration(
    p_tenant text, p_event uuid, p_job uuid, p_version uuid
) RETURNS boolean
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    INSERT INTO orchestrator.inbox (tenant_id, event_id, job_id)
    VALUES (p_tenant, p_event, p_job)
    ON CONFLICT DO NOTHING;
    IF NOT FOUND THEN
        RETURN FALSE;
    END IF;

    INSERT INTO orchestrator.jobs (tenant_id, job_id, source_version_id)
    VALUES (p_tenant, p_job, p_version)
    ON CONFLICT DO NOTHING;
    IF NOT FOUND AND NOT EXISTS (
        SELECT 1 FROM orchestrator.jobs AS j
        WHERE j.tenant_id = p_tenant AND j.job_id = p_job
            AND j.source_version_id = p_version
    ) THEN
        RAISE EXCEPTION 'conflicting job registration' USING ERRCODE = '23505';
    END IF;
    RETURN TRUE;
END;
$$;

CREATE FUNCTION orchestrator.claim_pdf_job(p_lease interval)
RETURNS SETOF orchestrator.jobs
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    IF p_lease IS NULL OR p_lease <= interval '0' OR p_lease > interval '5 minutes' THEN
        RAISE EXCEPTION 'invalid lease duration' USING ERRCODE = '22023';
    END IF;
    RETURN QUERY
    WITH candidate AS (
        SELECT j.tenant_id, j.job_id FROM orchestrator.jobs AS j
        WHERE j.state = 'queued' OR (j.state = 'running' AND j.lease_until <= clock_timestamp())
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

CREATE FUNCTION orchestrator.complete_pdf_job(
    p_tenant text, p_job uuid, p_attempt bigint, p_digest text
) RETURNS boolean
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    UPDATE orchestrator.jobs AS j
    SET state = 'succeeded', lease_until = NULL, manifest_sha256 = p_digest
    WHERE j.tenant_id = p_tenant AND j.job_id = p_job
        AND j.state = 'running' AND j.attempt = p_attempt
        AND j.lease_until > clock_timestamp();
    RETURN FOUND;
END;
$$;
COMMIT;
