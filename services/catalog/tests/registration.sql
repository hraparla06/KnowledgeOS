\set ON_ERROR_STOP on
BEGIN;
INSERT INTO catalog.collections (tenant_id, collection_id)
VALUES ('tenant-a', 'library'), ('tenant-b', 'library');

DO $$
DECLARE
    first_import record;
    replay record;
    same_content record;
    changed record;
    other_tenant record;
BEGIN
    SELECT * INTO first_import FROM catalog.register_source(
        'tenant-a', 'library', 'paper', 'request-1', repeat('a', 64));
    SELECT * INTO replay FROM catalog.register_source(
        'tenant-a', 'library', 'paper', 'request-1', repeat('a', 64));
    SELECT * INTO same_content FROM catalog.register_source(
        'tenant-a', 'library', 'paper', 'request-2', repeat('a', 64));
    SELECT * INTO changed FROM catalog.register_source(
        'tenant-a', 'library', 'paper', 'request-3', repeat('b', 64));
    SELECT * INTO other_tenant FROM catalog.register_source(
        'tenant-b', 'library', 'paper', 'request-1', repeat('a', 64));

    IF first_import IS DISTINCT FROM replay OR first_import IS DISTINCT FROM same_content THEN
        RAISE EXCEPTION 'duplicate content or replay changed the registration';
    END IF;
    IF first_import.source_id <> changed.source_id
        OR first_import.source_version_id = changed.source_version_id
        OR first_import.source_id = other_tenant.source_id THEN
        RAISE EXCEPTION 'source versioning or tenant isolation failed';
    END IF;
    IF (SELECT count(*) FROM catalog.outbox WHERE tenant_id IN ('tenant-a', 'tenant-b')) <> 3 THEN
        RAISE EXCEPTION 'expected one outbox event per version';
    END IF;

    BEGIN
        PERFORM catalog.register_source(
            'tenant-a', 'library', 'paper', 'request-1', repeat('c', 64));
        RAISE EXCEPTION 'expected idempotency conflict';
    EXCEPTION WHEN unique_violation THEN
        NULL;
    END;
END $$;
ROLLBACK;
