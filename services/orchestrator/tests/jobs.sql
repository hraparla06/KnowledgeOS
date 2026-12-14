\set ON_ERROR_STOP on
BEGIN;
DO $$
DECLARE
    tenant constant text := 'tenant-a';
    event_id constant uuid := '00000000-0000-0000-0000-000000000001';
    job_id constant uuid := '00000000-0000-0000-0000-000000000002';
    version_id constant uuid := '00000000-0000-0000-0000-000000000003';
    claimed record;
BEGIN
    IF NOT orchestrator.accept_registration(tenant, event_id, job_id, version_id) THEN
        RAISE EXCEPTION 'new event was rejected';
    END IF;
    IF orchestrator.accept_registration(tenant, event_id, job_id, version_id) THEN
        RAISE EXCEPTION 'duplicate event was accepted';
    END IF;
    SELECT * INTO STRICT claimed FROM orchestrator.claim_pdf_job(interval '1 minute');
    IF claimed.job_id <> job_id THEN
        RAISE EXCEPTION 'claimed wrong job';
    END IF;
    IF EXISTS (SELECT 1 FROM orchestrator.claim_pdf_job(interval '1 minute')) THEN
        RAISE EXCEPTION 'job claimed twice while leased';
    END IF;
    IF orchestrator.complete_pdf_job(tenant, job_id, claimed.attempt + 1, repeat('a',64)) THEN
        RAISE EXCEPTION 'incorrect attempt completed a job';
    END IF;
    IF NOT orchestrator.complete_pdf_job(tenant, job_id, claimed.attempt, repeat('a',64)) THEN
        RAISE EXCEPTION 'valid job completion was rejected';
    END IF;
    IF orchestrator.complete_pdf_job(tenant, job_id, claimed.attempt, repeat('a',64)) THEN
        RAISE EXCEPTION 'job completion was accepted twice';
    END IF;
END $$;
ROLLBACK;
