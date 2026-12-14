\set ON_ERROR_STOP on
BEGIN;
DO $$
DECLARE
    job constant uuid := '00000000-0000-0000-0000-000000000051';
    stages text[];
BEGIN
    INSERT INTO orchestrator.jobs (tenant_id, job_id, source_version_id)
    VALUES ('stage-test', job, gen_random_uuid());
    SELECT array_agg(stage ORDER BY stage) INTO stages
    FROM orchestrator.ready_job_stages WHERE tenant_id = 'stage-test' AND job_id = job;
    IF stages IS DISTINCT FROM ARRAY['extract'] THEN
        RAISE EXCEPTION 'unexpected initial readiness: %', stages;
    END IF;
    PERFORM orchestrator.claim_pdf_job(interval '1 minute');
    IF EXISTS (SELECT 1 FROM orchestrator.ready_job_stages
        WHERE tenant_id = 'stage-test' AND job_id = job) THEN
        RAISE EXCEPTION 'a stage remained ready during extraction';
    END IF;
    IF NOT orchestrator.complete_pdf_job('stage-test', job, 1, repeat('a', 64)) THEN
        RAISE EXCEPTION 'extraction result was rejected';
    END IF;
    SELECT array_agg(stage ORDER BY stage) INTO stages
    FROM orchestrator.ready_job_stages WHERE tenant_id = 'stage-test' AND job_id = job;
    IF stages IS DISTINCT FROM ARRAY['publish'] THEN
        RAISE EXCEPTION 'unexpected readiness after extraction: %', stages;
    END IF;
    UPDATE orchestrator.jobs SET published_at = clock_timestamp()
    WHERE tenant_id = 'stage-test' AND job_id = job;
    IF EXISTS (SELECT 1 FROM orchestrator.ready_job_stages
        WHERE tenant_id = 'stage-test' AND job_id = job) THEN
        RAISE EXCEPTION 'publication remained ready after completion';
    END IF;
END $$;
ROLLBACK;
