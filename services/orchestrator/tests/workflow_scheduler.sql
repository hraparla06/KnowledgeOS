\set ON_ERROR_STOP on
BEGIN;
DO $$
DECLARE
    workflow constant uuid := '00000000-0000-0000-0000-000000000061';
    task orchestrator.workflow_tasks%ROWTYPE;
BEGIN
    INSERT INTO orchestrator.workflows VALUES ('dag-test', workflow, false);
    INSERT INTO orchestrator.workflow_tasks (tenant_id, workflow_id, stage, parents)
    VALUES ('dag-test', workflow, 'extract', ARRAY[]::text[]),
           ('dag-test', workflow, 'metadata', ARRAY[]::text[]),
           ('dag-test', workflow, 'publish', ARRAY['extract', 'metadata']);

    SELECT * INTO STRICT task FROM orchestrator.claim_workflow_task('dag-test', workflow, interval '1 minute');
    IF task.stage <> 'extract' OR task.fence <> 1 THEN RAISE EXCEPTION 'wrong initial claim'; END IF;
    UPDATE orchestrator.workflow_tasks SET lease_until = clock_timestamp() - interval '1 second'
    WHERE tenant_id = 'dag-test' AND workflow_id = workflow AND stage = 'extract';
    SELECT * INTO STRICT task FROM orchestrator.claim_workflow_task('dag-test', workflow, interval '1 minute');
    IF task.stage <> 'extract' OR task.fence <> 2 THEN RAISE EXCEPTION 'wrong reclaimed fence'; END IF;
    IF orchestrator.finish_workflow_task('dag-test', workflow, 'extract', 1, repeat('a',64)) THEN
        RAISE EXCEPTION 'stale completion accepted';
    END IF;
    IF NOT orchestrator.finish_workflow_task('dag-test', workflow, 'extract', 2, repeat('a',64)) THEN
        RAISE EXCEPTION 'current completion rejected';
    END IF;

    SELECT * INTO STRICT task FROM orchestrator.claim_workflow_task('dag-test', workflow, interval '1 minute');
    IF task.stage <> 'metadata' THEN RAISE EXCEPTION 'publish ran before all parents'; END IF;
    IF EXISTS (SELECT 1 FROM orchestrator.claim_workflow_task('dag-test', workflow, interval '1 minute')) THEN
        RAISE EXCEPTION 'blocked stage was claimed';
    END IF;
    IF NOT orchestrator.finish_workflow_task('dag-test', workflow, 'metadata', task.fence, repeat('b',64)) THEN
        RAISE EXCEPTION 'metadata completion rejected';
    END IF;
    SELECT * INTO STRICT task FROM orchestrator.claim_workflow_task('dag-test', workflow, interval '1 minute');
    IF task.stage <> 'publish' THEN RAISE EXCEPTION 'publish did not become ready'; END IF;
    IF NOT orchestrator.cancel_workflow('dag-test', workflow) THEN RAISE EXCEPTION 'cancel rejected'; END IF;
    IF orchestrator.finish_workflow_task('dag-test', workflow, 'publish', task.fence, repeat('c',64))
       OR EXISTS (SELECT 1 FROM orchestrator.claim_workflow_task('dag-test', workflow, interval '1 minute')) THEN
        RAISE EXCEPTION 'cancel did not fence work';
    END IF;
END $$;
ROLLBACK;
