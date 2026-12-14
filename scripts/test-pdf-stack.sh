#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-$(openssl rand -hex 24)}"
export KNOWLEDGEOS_SESSION_TOKEN="${KNOWLEDGEOS_SESSION_TOKEN:-$(openssl rand -hex 24)}"
export KNOWLEDGEOS_PORT="${KNOWLEDGEOS_PORT:-18081}"

scratch=$(mktemp -d)
project="knowledgeos-pdf-smoke-$(date +%s)-$$"
compose() {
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

PYTHONPATH=services/worker/tests python3 -B - "$scratch" <<'PY'
import sys
from pathlib import Path
from test_pdf import pdf_fixture

directory = Path(sys.argv[1])
for text in ("FirstNeedle", "SecondNeedle", "JOURNAL"):
    (directory / (text + ".pdf")).write_bytes(pdf_fixture(text.encode("ascii")))
PY

compose up -d --build --wait --wait-timeout 120
compose exec -T orchestrator /opt/worker-python/bin/python -c "$(cat services/worker/tests/raster_pdf.py)" \
    < "$scratch/JOURNAL.pdf" > "$scratch/scan.pdf"
mv "$scratch/scan.pdf" "$scratch/JOURNAL.pdf"

endpoint="http://127.0.0.1:$KNOWLEDGEOS_PORT"
api() {
    curl -fsS --max-time 10 -H "Authorization: Bearer $KNOWLEDGEOS_SESSION_TOKEN" "$@"
}

for text in FirstNeedle SecondNeedle JOURNAL; do
    api -H "Idempotency-Key: $text" -F collection_id=default -F "source_key=$text" \
        -F "file=@$scratch/$text.pdf" "$endpoint/v1/sources/import" > "$scratch/$text.json"
    python3 -c 'import json,sys; assert json.load(sys.stdin)["job_id"]' < "$scratch/$text.json"
done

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
        printf '%s\n' 'PDF stack smoke passed: native PDFs and the scanned PDF returned searchable page evidence.'
        exit 0
    fi
    sleep 1
done
printf '%s\n' 'Timed out waiting for all PDFs to become searchable.' >&2
exit 1
