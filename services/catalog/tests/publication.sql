\set ON_ERROR_STOP on
BEGIN;
INSERT INTO catalog.collections (tenant_id, collection_id)
VALUES ('publish-a', 'papers'), ('publish-b', 'papers');

DO $$
DECLARE
    first_version uuid;
    second_version uuid;
    first_generation uuid;
    second_generation uuid;
BEGIN
    SELECT source_version_id INTO first_version
    FROM catalog.register_source('publish-a', 'papers', 'page', 'a', repeat('a', 64));
    SELECT source_version_id INTO second_version
    FROM catalog.register_source('publish-a', 'papers', 'page', 'b', repeat('b', 64));

    first_generation := catalog.publish_pdf_generation(
        'publish-a', 'papers', first_version, repeat('c', 64), NULL);
    IF first_generation IS NULL THEN
        RAISE EXCEPTION 'initial publication failed';
    END IF;
    IF catalog.publish_pdf_generation(
        'publish-a', 'papers', second_version, repeat('d', 64), NULL) IS NOT NULL THEN
        RAISE EXCEPTION 'stale publisher changed the active generation';
    END IF;
    IF catalog.publish_pdf_generation(
        'publish-b', 'papers', second_version, repeat('d', 64), NULL) IS NOT NULL THEN
        RAISE EXCEPTION 'cross-tenant publication succeeded';
    END IF;
    second_generation := catalog.publish_pdf_generation(
        'publish-a', 'papers', second_version, repeat('d', 64), first_generation);
    IF second_generation IS NULL OR
        catalog.publish_pdf_generation(
            'publish-a', 'papers', second_version, repeat('d', 64), first_generation
        ) IS DISTINCT FROM second_generation THEN
        RAISE EXCEPTION 'publication or repeat result failed';
    END IF;
END $$;
ROLLBACK;
