#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
image=$(awk '$1 == "image:" && $2 ~ /^postgres:/ {print $2; exit}' compose.yaml)
test -n "$image"
container=$(docker run --detach --rm --network none \
    --tmpfs /var/lib/postgresql/data \
    -e POSTGRES_HOST_AUTH_METHOD=trust "$image")
trap 'docker stop "$container" >/dev/null' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

attempt=0
until docker exec "$container" pg_isready -h 127.0.0.1 -U postgres >/dev/null; do
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 30 ]; then
        docker logs "$container" >&2
        exit 1
    fi
    sleep 1
done

docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/catalog/migrations/0001_sources.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/catalog/tests/registration.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/migrations/0001_pdf_jobs.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/tests/jobs.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/catalog/migrations/0002_pdf_publication.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/catalog/tests/publication.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/migrations/0002_pdf_publication_checkpoint.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/catalog/migrations/0003_pdf_generation_members.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/catalog/tests/generation_members.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/migrations/0003_pdf_retry_budget.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/tests/retry_budget.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/migrations/0004_pdf_job_events.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/tests/job_events.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/migrations/0005_pdf_stage_dependencies.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/tests/stage_dependencies.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/migrations/0006_workflow_scheduler.sql
docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U postgres \
    < services/orchestrator/tests/workflow_scheduler.sql
if [ "${KNOWLEDGEOS_TEST_GO_WORKFLOW:-0}" = 1 ]; then
    image_id=$(docker build -q --target build -f services/orchestrator/Dockerfile .)
    docker run --rm --network "container:$container" \
        -e "KNOWLEDGEOS_TEST_WORKFLOW_DSN=host=127.0.0.1 user=postgres dbname=postgres sslmode=disable" \
        "$image_id" go test -count=1 -v ./internal/scheduler -run '^TestPostgresWorkflowExecution$'
fi
