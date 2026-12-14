#!/bin/sh
set -eu
cd /migrations
chown 65532:65532 /artifacts
sql=$(mktemp)
trap 'rm -f "$sql"' EXIT
cat > "$sql" <<'SQL'
SELECT pg_advisory_lock(754142);
CREATE TABLE IF NOT EXISTS public.knowledgeos_migrations (name text PRIMARY KEY);
SQL
for migration in catalog/*.sql orchestrator/*.sql; do
    printf "SELECT NOT EXISTS (SELECT 1 FROM public.knowledgeos_migrations WHERE name = '%s') AS pending \\\\gset\n" "$migration" >> "$sql"
    printf '\\if :pending\nBEGIN;\n' >> "$sql"
    sed '/^BEGIN;$/d; /^COMMIT;$/d' "$migration" >> "$sql"
    printf "INSERT INTO public.knowledgeos_migrations VALUES ('%s');\nCOMMIT;\n\\\\endif\n" "$migration" >> "$sql"
done
cat >> "$sql" <<'SQL'
INSERT INTO catalog.collections (tenant_id, collection_id)
VALUES ('local', 'default') ON CONFLICT DO NOTHING;
SELECT pg_advisory_unlock(754142);
SQL
psql -X -v ON_ERROR_STOP=1 -f "$sql"
