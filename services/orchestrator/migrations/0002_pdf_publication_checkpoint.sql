BEGIN;
ALTER TABLE orchestrator.jobs ADD COLUMN published_at timestamptz;
CREATE INDEX jobs_pending_publication ON orchestrator.jobs (created_at, job_id)
WHERE state = 'succeeded' AND published_at IS NULL;
COMMIT;
