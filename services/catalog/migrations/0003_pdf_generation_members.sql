BEGIN;

CREATE TABLE catalog.pdf_generation_members (
    tenant_id text NOT NULL,
    collection_id text NOT NULL,
    generation_id uuid NOT NULL,
    source_id uuid NOT NULL,
    source_version_id uuid NOT NULL,
    manifest_sha256 text NOT NULL CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'),
    PRIMARY KEY (tenant_id, collection_id, generation_id, source_id),
    FOREIGN KEY (tenant_id, collection_id, generation_id)
        REFERENCES catalog.pdf_generations (tenant_id, collection_id, generation_id),
    FOREIGN KEY (tenant_id, source_version_id)
        REFERENCES catalog.source_versions (tenant_id, source_version_id)
);

INSERT INTO catalog.pdf_generation_members
    (tenant_id, collection_id, generation_id, source_id, source_version_id, manifest_sha256)
SELECT g.tenant_id, g.collection_id, g.generation_id, v.source_id, g.source_version_id, g.manifest_sha256
FROM catalog.pdf_generations AS g
JOIN catalog.source_versions AS v USING (tenant_id, source_version_id);

CREATE FUNCTION catalog.populate_pdf_generation() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
DECLARE
    selected_source uuid;
BEGIN
    SELECT v.source_id INTO STRICT selected_source FROM catalog.source_versions AS v
    WHERE v.tenant_id = NEW.tenant_id AND v.source_version_id = NEW.source_version_id;

    INSERT INTO catalog.pdf_generation_members
        (tenant_id, collection_id, generation_id, source_id, source_version_id, manifest_sha256)
    SELECT m.tenant_id, m.collection_id, NEW.generation_id, m.source_id, m.source_version_id, m.manifest_sha256
    FROM catalog.collections AS c
    JOIN catalog.pdf_generation_members AS m
      ON m.tenant_id = c.tenant_id AND m.collection_id = c.collection_id
      AND m.generation_id = c.active_generation_id
    WHERE c.tenant_id = NEW.tenant_id AND c.collection_id = NEW.collection_id
        AND m.source_id <> selected_source;

    INSERT INTO catalog.pdf_generation_members
        (tenant_id, collection_id, generation_id, source_id, source_version_id, manifest_sha256)
    VALUES (NEW.tenant_id, NEW.collection_id, NEW.generation_id, selected_source,
        NEW.source_version_id, NEW.manifest_sha256);
    RETURN NEW;
END;
$$;

CREATE TRIGGER populate_pdf_generation AFTER INSERT ON catalog.pdf_generations
FOR EACH ROW EXECUTE FUNCTION catalog.populate_pdf_generation();

CREATE OR REPLACE FUNCTION catalog.publish_pdf_generation(
    p_tenant text, p_collection text, p_version uuid, p_manifest text, p_expected uuid
) RETURNS uuid
LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
DECLARE
    current_generation uuid;
    next_generation uuid;
    previous_publication uuid;
BEGIN
    SELECT c.active_generation_id INTO current_generation FROM catalog.collections AS c
    WHERE c.tenant_id = p_tenant AND c.collection_id = p_collection FOR UPDATE;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;

    SELECT g.generation_id INTO previous_publication
    FROM catalog.pdf_generations AS g
    WHERE g.tenant_id = p_tenant AND g.collection_id = p_collection
        AND g.source_version_id = p_version AND g.manifest_sha256 = p_manifest
    ORDER BY g.generation_id LIMIT 1;
    IF FOUND THEN
        RETURN previous_publication;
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
