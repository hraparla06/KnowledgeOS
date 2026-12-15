#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-$(openssl rand -hex 24)}"
export KNOWLEDGEOS_SESSION_TOKEN="${KNOWLEDGEOS_SESSION_TOKEN:-$(openssl rand -hex 24)}"
export KNOWLEDGEOS_PORT="${KNOWLEDGEOS_PORT:-18081}"

scratch=$(mktemp -d)
project="knowledgeos-pdf-smoke-$(date +%s)-$$"
compose() {
    if [ "${KNOWLEDGEOS_TEST_CRASH:-0}" = 1 ]; then
        set -- -f "$scratch/crash.yaml" "$@"
    fi
    if [ "${KNOWLEDGEOS_TEST_S3_RUNTIME:-0}" = 1 ]; then
        set -- -f compose.s3.yaml "$@"
    fi
    docker compose -p "$project" -f compose.yaml -f compose.pdf.yaml "$@"
}
cleanup() {
    result=$?
    trap - EXIT
    if [ "$result" -ne 0 ]; then compose logs --no-color >&2 || true; fi
    compose down || true
    rm -rf "$scratch"
    exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

if [ "${KNOWLEDGEOS_TEST_CRASH:-0}" = 1 ]; then
    cat > "$scratch/worker-pause" <<'SH'
#!/bin/sh
set -eu
result=$(/opt/worker-python/bin/python "$@")
if mkdir /artifacts/.crash-drill-ready 2>/dev/null; then
    sleep 90
fi
printf '%s\n' "$result"
SH
    chmod 755 "$scratch/worker-pause"
    cat > "$scratch/crash.yaml" <<YAML
services:
  orchestrator:
    environment:
      KNOWLEDGEOS_WORKER_PYTHON: /worker-pause
    volumes:
      - "$scratch/worker-pause:/worker-pause:ro"
YAML
fi

PYTHONPATH=services/worker/tests python3 -B - "$scratch" <<'PY'
import sys
from pathlib import Path
from test_pdf import pdf_fixture

directory = Path(sys.argv[1])
for text in ("FirstNeedle", "SecondNeedle", "JOURNAL"):
    (directory / (text + ".pdf")).write_bytes(pdf_fixture(text.encode("ascii")))
PY

compose up -d --build --wait --wait-timeout 120
if [ "${KNOWLEDGEOS_TEST_S3_RUNTIME:-0}" = 1 ]; then
    compose exec -T -w /opt/artifact-worker gateway /opt/artifact-python/bin/python - <<'PY_S3'
from knowledgeos_worker.pdf_task import configured_store

store = configured_store()
store.client.create_bucket(Bucket=store.bucket)
PY_S3
fi
compose exec -T orchestrator /opt/worker-python/bin/python -c "$(cat services/worker/tests/raster_pdf.py)" \
    < "$scratch/JOURNAL.pdf" > "$scratch/scan.pdf"
mv "$scratch/scan.pdf" "$scratch/JOURNAL.pdf"

endpoint="http://127.0.0.1:$KNOWLEDGEOS_PORT"
api() {
    curl -fsS --max-time 10 -H "Authorization: Bearer $KNOWLEDGEOS_SESSION_TOKEN" "$@"
}

if [ "${KNOWLEDGEOS_TEST_RESTART:-0}" = 1 ]; then
    compose stop orchestrator
fi

for text in FirstNeedle SecondNeedle JOURNAL; do
    api -H "Idempotency-Key: $text" -F collection_id=default -F "source_key=$text" \
        -F "file=@$scratch/$text.pdf" "$endpoint/v1/sources/import" > "$scratch/$text.json"
    python3 -c 'import json,sys; assert json.load(sys.stdin)["job_id"]' < "$scratch/$text.json"
done

if [ "${KNOWLEDGEOS_TEST_RESTART:-0}" = 1 ]; then
    compose restart nats
    compose start orchestrator
fi

if [ "${KNOWLEDGEOS_TEST_CRASH:-0}" = 1 ]; then
    elapsed=0
    until compose exec -T orchestrator test -d /artifacts/.crash-drill-ready; do
        elapsed=$((elapsed + 1))
        [ "$elapsed" -lt 30 ] || { echo 'Worker did not reach crash checkpoint.' >&2; exit 1; }
        sleep 1
    done
    compose kill -s SIGKILL orchestrator
    crashed=$(compose exec -T postgres psql -X -At -v ON_ERROR_STOP=1 -U knowledgeos -d knowledgeos         -c "UPDATE orchestrator.jobs SET lease_until = clock_timestamp() - interval '1 second'
            WHERE state = 'running' AND attempt = 1 AND manifest_sha256 IS NULL
            RETURNING job_id;" | head -1)
    test -n "$crashed"
    compose start orchestrator
fi

attempt=0
while [ "$attempt" -lt 45 ]; do
    attempt=$((attempt + 1))
    for text in FirstNeedle SecondNeedle JOURNAL; do
        api -H 'Content-Type: application/json' \
            --data "{\"collection_ids\":[\"default\"],\"query\":\"$text\"}" \
            "$endpoint/v1/search" > "$scratch/$text.search.json"
    done
    if python3 - "$scratch" <<'PY'
import json
import sys
from pathlib import Path

directory = Path(sys.argv[1])
for text in ("FirstNeedle", "SecondNeedle", "JOURNAL"):
    data = json.loads((directory / (text + ".search.json")).read_text())
    if not any(hit["snippet"].strip().casefold() == text.casefold() and hit["locator"]["page"] == 1 for hit in data["hits"]):
        sys.exit(1)
PY
    then
        if [ "${KNOWLEDGEOS_TEST_CRASH:-0}" = 1 ]; then
            recovered=$(compose exec -T postgres psql -X -At -v ON_ERROR_STOP=1 -U knowledgeos -d knowledgeos                 -v "job=$crashed" <<'SQL'
SELECT count(*) FROM orchestrator.jobs
WHERE job_id = :'job' AND attempt = 2 AND state = 'succeeded' AND published_at IS NOT NULL;
SQL
)
            if [ "$recovered" != 1 ]; then sleep 1; continue; fi
        fi
        job=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["job_id"])' < "$scratch/FirstNeedle.json")
        api "$endpoint/v1/jobs/$job/events" > "$scratch/events"
        cursor=$(awk '/^id: / { print $2; exit }' "$scratch/events")
        test -n "$cursor"
        api -H "Last-Event-ID: $cursor" "$endpoint/v1/jobs/$job/events" > "$scratch/resumed"
        python3 - "$scratch/resumed" "$cursor" <<'PY_CHECK'
import json
import sys
from pathlib import Path

lines = Path(sys.argv[1]).read_text().splitlines()
ids = [int(line[4:]) for line in lines if line.startswith("id: ")]
events = [json.loads(line[6:]) for line in lines if line.startswith("data: ")]
assert ids and all(event_id > int(sys.argv[2]) for event_id in ids), ids
assert any(event["published"] for event in events), events
PY_CHECK
        if [ -n "${KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT:-}" ]; then
            compose exec -T orchestrator /opt/worker-python/bin/python - <<'PY_PORTABLE'
import hashlib
import os
from pathlib import Path

manifests = list(Path("/artifacts/local/manifest").glob("*.json"))
assert len(manifests) == 3, manifests
root = Path(os.environ["KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT"])
for manifest in manifests:
    portable = root / "v1/local/manifest" / manifest.stem
    data = portable.read_bytes()
    assert hashlib.sha256(data).hexdigest() == manifest.stem
    assert data == manifest.read_bytes()
PY_PORTABLE
        fi
        if [ "${KNOWLEDGEOS_TEST_S3_RUNTIME:-0}" = 1 ]; then
            # Exercise the S3 search path with no local manifest metadata available.
            compose exec -T orchestrator mv /artifacts/local/manifest /artifacts/local/manifest-before-s3-check
            api -H 'Content-Type: application/json' \
                --data '{"collection_ids":["default"],"query":"FirstNeedle"}' \
                "$endpoint/v1/search" | python3 -c 'import json,sys; assert any(
                    hit["snippet"].strip() == "FirstNeedle" for hit in json.load(sys.stdin)["hits"])'
        fi
        printf '%s\n' 'PDF stack smoke passed: native PDFs and the scanned PDF returned searchable page evidence.'
        exit 0
    fi
    sleep 1
done
printf '%s\n' 'Timed out waiting for all PDFs to become searchable.' >&2
exit 1
