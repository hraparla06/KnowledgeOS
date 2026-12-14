BEGIN;
CREATE SCHEMA catalog;

CREATE TABLE catalog.collections (
    tenant_id text NOT NULL,
    collection_id text NOT NULL,
    PRIMARY KEY (tenant_id, collection_id)
);

CREATE TABLE catalog.sources (
    tenant_id text NOT NULL,
    collection_id text NOT NULL,
    source_key text NOT NULL,
    source_id uuid NOT NULL DEFAULT gen_random_uuid(),
    PRIMARY KEY (tenant_id, source_id),
    CONSTRAINT sources_key UNIQUE (tenant_id, collection_id, source_key),
    FOREIGN KEY (tenant_id, collection_id)
        REFERENCES catalog.collections (tenant_id, collection_id)
);

CREATE TABLE catalog.source_versions (
    tenant_id text NOT NULL,
    source_id uuid NOT NULL,
    source_version_id uuid NOT NULL DEFAULT gen_random_uuid(),
    artifact_sha256 text NOT NULL CHECK (artifact_sha256 ~ '^[0-9a-f]{64}$'),
    operation_id uuid NOT NULL DEFAULT gen_random_uuid(),
    job_id uuid NOT NULL DEFAULT gen_random_uuid(),
    PRIMARY KEY (tenant_id, source_version_id),
    CONSTRAINT versions_content UNIQUE (tenant_id, source_id, artifact_sha256),
    FOREIGN KEY (tenant_id, source_id) REFERENCES catalog.sources (tenant_id, source_id)
);

CREATE TABLE catalog.import_requests (
    tenant_id text NOT NULL,
    request_key text NOT NULL,
    collection_id text NOT NULL,
    source_key text NOT NULL,
    artifact_sha256 text NOT NULL,
    source_version_id uuid NOT NULL,
    PRIMARY KEY (tenant_id, request_key),
    FOREIGN KEY (tenant_id, source_version_id)
        REFERENCES catalog.source_versions (tenant_id, source_version_id)
);

CREATE TABLE catalog.outbox (
    event_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id text NOT NULL,
    source_version_id uuid NOT NULL,
    event_type text NOT NULL DEFAULT 'source.registered.v1',
    occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    published_at timestamptz,
    UNIQUE (tenant_id, source_version_id, event_type),
    FOREIGN KEY (tenant_id, source_version_id)
        REFERENCES catalog.source_versions (tenant_id, source_version_id)
);

CREATE FUNCTION catalog.register_source(
    p_tenant text, p_collection text, p_source text, p_request text, p_digest text
)
RETURNS TABLE (source_id uuid, source_version_id uuid, operation_id uuid, job_id uuid)
LANGUAGE plpgsql
SET search_path = pg_catalog
AS $$
DECLARE
    previous catalog.import_requests%ROWTYPE;
    registered catalog.source_versions%ROWTYPE;
    selected_source uuid;
BEGIN
    IF p_tenant IS NULL OR length(p_tenant) NOT BETWEEN 1 AND 128
        OR p_collection IS NULL OR length(p_collection) NOT BETWEEN 1 AND 128
        OR p_source IS NULL OR length(p_source) NOT BETWEEN 1 AND 256
        OR p_request IS NULL OR length(p_request) NOT BETWEEN 1 AND 128
        OR p_digest IS NULL OR p_digest !~ '^[0-9a-f]{64}$' THEN
        RAISE EXCEPTION 'invalid import registration' USING ERRCODE = '22023';
    END IF;

    PERFORM pg_advisory_xact_lock(1, hashtext(p_tenant || ':' || p_request));
    SELECT r.* INTO previous FROM catalog.import_requests AS r
    WHERE r.tenant_id = p_tenant AND r.request_key = p_request;
    IF FOUND THEN
        IF (previous.collection_id, previous.source_key, previous.artifact_sha256)
            IS DISTINCT FROM (p_collection, p_source, p_digest) THEN
            RAISE EXCEPTION 'idempotency key reused with different input' USING ERRCODE = '23505';
        END IF;
        SELECT v.* INTO STRICT registered FROM catalog.source_versions AS v
        WHERE v.tenant_id = p_tenant AND v.source_version_id = previous.source_version_id;
    ELSE
        PERFORM pg_advisory_xact_lock(2, hashtext(p_tenant || ':' || p_collection || ':' || p_source));
        INSERT INTO catalog.sources (tenant_id, collection_id, source_key)
        VALUES (p_tenant, p_collection, p_source)
        ON CONFLICT ON CONSTRAINT sources_key DO NOTHING;

        SELECT s.source_id INTO STRICT selected_source FROM catalog.sources AS s
        WHERE s.tenant_id = p_tenant AND s.collection_id = p_collection AND s.source_key = p_source;

        INSERT INTO catalog.source_versions AS v (tenant_id, source_id, artifact_sha256)
        VALUES (p_tenant, selected_source, p_digest)
        ON CONFLICT ON CONSTRAINT versions_content DO NOTHING
        RETURNING v.* INTO registered;

        IF FOUND THEN
            INSERT INTO catalog.outbox (tenant_id, source_version_id)
            VALUES (p_tenant, registered.source_version_id);
        ELSE
            SELECT v.* INTO STRICT registered FROM catalog.source_versions AS v
            WHERE v.tenant_id = p_tenant AND v.source_id = selected_source AND v.artifact_sha256 = p_digest;
        END IF;

        INSERT INTO catalog.import_requests
            (tenant_id, request_key, collection_id, source_key, artifact_sha256, source_version_id)
        VALUES (p_tenant, p_request, p_collection, p_source, p_digest, registered.source_version_id);
    END IF;

    RETURN QUERY SELECT registered.source_id, registered.source_version_id,
        registered.operation_id, registered.job_id;
END;
$$;
COMMIT;
