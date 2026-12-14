\set ON_ERROR_STOP on
BEGIN;
DO $$
DECLARE
    job constant uuid := '00000000-0000-0000-0000-000000000041';
    states text[];
BEGIN
    INSERT INTO orchestrator.jobs (tenant_id, job_id, source_version_id)
    VALUES ('event-test', job, gen_random_uuid());
    PERFORM orchestrator.claim_pdf_job(interval '1 minute');
    PERFORM orchestrator.complete_pdf_job('event-test', job, 1, repeat('a', 64));
    UPDATE orchestrator.jobs SET published_at = clock_timestamp()
    WHERE tenant_id = 'event-test' AND job_id = job;

    SELECT array_agg(state ORDER BY event_id) INTO states
    FROM orchestrator.job_events WHERE tenant_id = 'event-test' AND job_id = job;
    IF states IS DISTINCT FROM ARRAY['queued', 'running', 'succeeded', 'succeeded'] THEN
        RAISE EXCEPTION 'unexpected durable event history: %', states;
    END IF;
    IF (SELECT count(*) FROM orchestrator.job_events
        WHERE tenant_id = 'event-test' AND job_id = job AND published) <> 1 THEN
        RAISE EXCEPTION 'publication checkpoint did not emit one event';
    END IF;
END $$;
ROLLBACK;
