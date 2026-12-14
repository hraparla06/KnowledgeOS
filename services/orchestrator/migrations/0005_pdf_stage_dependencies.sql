BEGIN;

CREATE TABLE orchestrator.job_stages (
    tenant_id text NOT NULL,
    job_id uuid NOT NULL,
    stage text NOT NULL,
    state text NOT NULL CHECK (state IN ('queued', 'running', 'succeeded', 'failed', 'cancelled')),
    PRIMARY KEY (tenant_id, job_id, stage),
    FOREIGN KEY (tenant_id, job_id) REFERENCES orchestrator.jobs (tenant_id, job_id) ON DELETE CASCADE
);

CREATE TABLE orchestrator.stage_dependencies (
    tenant_id text NOT NULL,
    job_id uuid NOT NULL,
    stage text NOT NULL,
    parent text NOT NULL,
    PRIMARY KEY (tenant_id, job_id, stage, parent),
    CHECK (stage <> parent),
    FOREIGN KEY (tenant_id, job_id, stage)
        REFERENCES orchestrator.job_stages (tenant_id, job_id, stage) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, job_id, parent)
        REFERENCES orchestrator.job_stages (tenant_id, job_id, stage) ON DELETE CASCADE
);

CREATE FUNCTION orchestrator.sync_pdf_stages() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
BEGIN
    INSERT INTO orchestrator.job_stages (tenant_id, job_id, stage, state)
    VALUES (NEW.tenant_id, NEW.job_id, 'extract', NEW.state),
           (NEW.tenant_id, NEW.job_id, 'publish',
            CASE WHEN NEW.published_at IS NOT NULL THEN 'succeeded'
                 WHEN NEW.state IN ('failed', 'cancelled') THEN NEW.state
                 ELSE 'queued' END)
    ON CONFLICT (tenant_id, job_id, stage) DO UPDATE SET state = EXCLUDED.state;

    INSERT INTO orchestrator.stage_dependencies (tenant_id, job_id, stage, parent)
    VALUES (NEW.tenant_id, NEW.job_id, 'publish', 'extract')
    ON CONFLICT DO NOTHING;
    RETURN NEW;
END;
$$;

CREATE TRIGGER sync_pdf_stages
AFTER INSERT OR UPDATE OF state, published_at ON orchestrator.jobs
FOR EACH ROW EXECUTE FUNCTION orchestrator.sync_pdf_stages();

UPDATE orchestrator.jobs SET state = state;

CREATE VIEW orchestrator.ready_job_stages AS
SELECT s.tenant_id, s.job_id, s.stage
FROM orchestrator.job_stages AS s
WHERE s.state = 'queued' AND NOT EXISTS (
    SELECT 1 FROM orchestrator.stage_dependencies AS d
    JOIN orchestrator.job_stages AS parent
      ON parent.tenant_id = d.tenant_id AND parent.job_id = d.job_id AND parent.stage = d.parent
    WHERE d.tenant_id = s.tenant_id AND d.job_id = s.job_id AND d.stage = s.stage
      AND parent.state <> 'succeeded'
);

COMMIT;
