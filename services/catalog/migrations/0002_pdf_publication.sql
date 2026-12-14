BEGIN;

CREATE TABLE catalog.pdf_generations (
    tenant_id text NOT NULL,
    collection_id text NOT NULL,
    generation_id uuid NOT NULL DEFAULT gen_random_uuid(),
    source_version_id uuid NOT NULL,
    manifest_sha256 text NOT NULL CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'),
    PRIMARY KEY (tenant_id, collection_id, generation_id),
    FOREIGN KEY (tenant_id, collection_id)
        REFERENCES catalog.collections (tenant_id, collection_id),
    FOREIGN KEY (tenant_id, source_version_id)
        REFERENCES catalog.source_versions (tenant_id, source_version_id)
);

ALTER TABLE catalog.collections ADD COLUMN active_generation_id uuid;
ALTER TABLE catalog.collections ADD FOREIGN KEY (tenant_id, collection_id, active_generation_id)
    REFERENCES catalog.pdf_generations (tenant_id, collection_id, generation_id);

CREATE FUNCTION catalog.publish_pdf_generation(
    p_tenant text, p_collection text, p_version uuid, p_manifest text, p_expected uuid
) RETURNS uuid
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
DECLARE
    current_generation uuid;
    next_generation uuid;
BEGIN
    SELECT c.active_generation_id INTO current_generation FROM catalog.collections AS c
    WHERE c.tenant_id = p_tenant AND c.collection_id = p_collection FOR UPDATE;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;

    IF EXISTS (
        SELECT 1 FROM catalog.pdf_generations AS g
        WHERE g.tenant_id = p_tenant AND g.collection_id = p_collection
            AND g.generation_id = current_generation AND g.source_version_id = p_version
            AND g.manifest_sha256 = p_manifest
    ) THEN
        RETURN current_generation;
    END IF;

    IF current_generation IS DISTINCT FROM p_expected OR NOT EXISTS (
        SELECT 1 FROM catalog.source_versions AS v
        JOIN catalog.sources AS s ON s.tenant_id = v.tenant_id AND s.source_id = v.source_id
        WHERE v.tenant_id = p_tenant AND v.source_version_id = p_version
            AND s.collection_id = p_collection
    ) THEN
        RETURN NULL;
    END IF;

    INSERT INTO catalog.pdf_generations (tenant_id, collection_id, source_version_id, manifest_sha256)
    VALUES (p_tenant, p_collection, p_version, p_manifest)
    RETURNING generation_id INTO next_generation;

    UPDATE catalog.collections AS c SET active_generation_id = next_generation
    WHERE c.tenant_id = p_tenant AND c.collection_id = p_collection;
    RETURN next_generation;
END;
$$;
COMMIT;
