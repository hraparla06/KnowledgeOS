BEGIN;
CREATE TABLE orchestrator.job_events (
    event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id text NOT NULL,
    job_id uuid NOT NULL,
    state text NOT NULL,
    attempt bigint NOT NULL,
    published boolean NOT NULL,
    FOREIGN KEY (tenant_id, job_id) REFERENCES orchestrator.jobs (tenant_id, job_id) ON DELETE CASCADE
);
CREATE INDEX job_events_stream ON orchestrator.job_events (tenant_id, job_id, event_id);
INSERT INTO orchestrator.job_events (tenant_id, job_id, state, attempt, published)
SELECT tenant_id, job_id, state, attempt, published_at IS NOT NULL FROM orchestrator.jobs;

CREATE FUNCTION orchestrator.record_job_event() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    INSERT INTO orchestrator.job_events (tenant_id, job_id, state, attempt, published)
    VALUES (NEW.tenant_id, NEW.job_id, NEW.state, NEW.attempt, NEW.published_at IS NOT NULL);
    RETURN NEW;
END;
$$;

CREATE TRIGGER job_event_insert AFTER INSERT ON orchestrator.jobs
FOR EACH ROW EXECUTE FUNCTION orchestrator.record_job_event();
CREATE TRIGGER job_event_update AFTER UPDATE ON orchestrator.jobs
FOR EACH ROW WHEN ((OLD.state, OLD.attempt, OLD.published_at)
    IS DISTINCT FROM (NEW.state, NEW.attempt, NEW.published_at))
EXECUTE FUNCTION orchestrator.record_job_event();
COMMIT;
