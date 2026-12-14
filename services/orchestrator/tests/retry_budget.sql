\set ON_ERROR_STOP on
BEGIN;
INSERT INTO orchestrator.jobs (tenant_id, job_id, source_version_id, state, attempt, lease_until)
VALUES
    ('retry-test', '00000000-0000-0000-0000-000000000011', gen_random_uuid(),
        'running', 3, clock_timestamp() - interval '1 minute'),
    ('retry-test', '00000000-0000-0000-0000-000000000012', gen_random_uuid(),
        'running', 2, clock_timestamp() - interval '1 minute');
DO $$
DECLARE
    claimed orchestrator.jobs%ROWTYPE;
BEGIN
    SELECT * INTO STRICT claimed FROM orchestrator.claim_pdf_job(interval '1 minute');
    IF claimed.job_id <> '00000000-0000-0000-0000-000000000012' OR claimed.attempt <> 3 THEN
        RAISE EXCEPTION 'expected only the job with remaining attempts';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM orchestrator.jobs WHERE tenant_id = 'retry-test'
        AND job_id = '00000000-0000-0000-0000-000000000011'
        AND state = 'failed' AND lease_until IS NULL) THEN
        RAISE EXCEPTION 'exhausted job did not fail';
    END IF;
    IF orchestrator.cancel_pdf_job('wrong-tenant', claimed.job_id) THEN
        RAISE EXCEPTION 'cross-tenant cancellation succeeded';
    END IF;
    IF NOT orchestrator.cancel_pdf_job('retry-test', claimed.job_id)
       OR orchestrator.complete_pdf_job('retry-test', claimed.job_id, claimed.attempt, repeat('a', 64))
       OR orchestrator.retry_pdf_job('retry-test', claimed.job_id) THEN
        RAISE EXCEPTION 'cancellation did not fence completion or allowed retry';
    END IF;
    IF NOT orchestrator.retry_pdf_job('retry-test', '00000000-0000-0000-0000-000000000011') THEN
        RAISE EXCEPTION 'explicit retry was rejected';
    END IF;
    SELECT * INTO STRICT claimed FROM orchestrator.claim_pdf_job(interval '1 minute');
    IF claimed.job_id <> '00000000-0000-0000-0000-000000000011' OR claimed.attempt <> 4 THEN
        RAISE EXCEPTION 'retry reused a fencing token';
    END IF;
    IF orchestrator.complete_pdf_job('retry-test', claimed.job_id, 3, repeat('b', 64)) THEN
        RAISE EXCEPTION 'expired attempt completed after reclaim';
    END IF;
    IF NOT orchestrator.complete_pdf_job('retry-test', claimed.job_id, 4, repeat('c', 64)) THEN
        RAISE EXCEPTION 'replacement attempt did not complete';
    END IF;
END $$;
ROLLBACK;
