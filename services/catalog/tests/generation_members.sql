\set ON_ERROR_STOP on
BEGIN;
INSERT INTO catalog.collections (tenant_id, collection_id) VALUES ('snapshot-test', 'papers');

DO $$
DECLARE
    initial_version uuid;
    other_version uuid;
    replacement_version uuid;
    first_snapshot uuid;
    second_snapshot uuid;
    third_snapshot uuid;
BEGIN
    SELECT source_version_id INTO initial_version
    FROM catalog.register_source('snapshot-test', 'papers', 'first', '1', repeat('a', 64));
    SELECT source_version_id INTO other_version
    FROM catalog.register_source('snapshot-test', 'papers', 'second', '2', repeat('b', 64));
    SELECT source_version_id INTO replacement_version
    FROM catalog.register_source('snapshot-test', 'papers', 'first', '3', repeat('c', 64));

    first_snapshot := catalog.publish_pdf_generation(
        'snapshot-test', 'papers', initial_version, repeat('a', 64), NULL);
    second_snapshot := catalog.publish_pdf_generation(
        'snapshot-test', 'papers', other_version, repeat('b', 64), first_snapshot);
    third_snapshot := catalog.publish_pdf_generation(
        'snapshot-test', 'papers', replacement_version, repeat('c', 64), second_snapshot);

    IF (SELECT count(*) FROM catalog.pdf_generation_members
        WHERE tenant_id = 'snapshot-test' AND generation_id = first_snapshot) <> 1 OR
       (SELECT count(*) FROM catalog.pdf_generation_members
        WHERE tenant_id = 'snapshot-test' AND generation_id = second_snapshot) <> 2 OR
       (SELECT count(*) FROM catalog.pdf_generation_members
        WHERE tenant_id = 'snapshot-test' AND generation_id = third_snapshot
            AND source_version_id IN (other_version, replacement_version)) <> 2 OR
       EXISTS (SELECT 1 FROM catalog.pdf_generation_members
        WHERE tenant_id = 'snapshot-test' AND generation_id = third_snapshot
            AND source_version_id = initial_version) THEN
        RAISE EXCEPTION 'generation membership did not preserve or replace expected sources';
    END IF;

    IF catalog.publish_pdf_generation(
        'snapshot-test', 'papers', initial_version, repeat('a', 64), third_snapshot
    ) IS DISTINCT FROM first_snapshot OR
       (SELECT active_generation_id FROM catalog.collections
        WHERE tenant_id = 'snapshot-test' AND collection_id = 'papers')
        IS DISTINCT FROM third_snapshot THEN
        RAISE EXCEPTION 'replaying an older publication moved the active generation';
    END IF;
END $$;
ROLLBACK;
