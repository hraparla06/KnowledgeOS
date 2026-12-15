#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
server_pid=
cleanup() {
    if [ -n "$server_pid" ]; then
        kill "$server_pid" 2>/dev/null || true
        wait "$server_pid" 2>/dev/null || true
    fi
    rm -rf "$scratch"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

if [ -n "${KNOWLEDGEOS_TEST_S3_ENDPOINT:-}" ]; then
    : "${AWS_ACCESS_KEY_ID:?set local S3 access key}"
    : "${AWS_SECRET_ACCESS_KEY:?set local S3 secret key}"
    export AWS_EC2_METADATA_DISABLED=true
    python3 -m venv "$scratch/venv"
    "$scratch/venv/bin/python" -m pip install 'boto3==1.40.0' 'pypdfium2==5.15.2'
    cd services/worker
    "$scratch/venv/bin/python" -B -m unittest discover -s tests -p test_s3_artifacts.py -v
    exit
fi

export AWS_ACCESS_KEY_ID=knowledgeos-test
export AWS_SECRET_ACCESS_KEY=knowledgeos-emulator-only
unset AWS_SESSION_TOKEN
export AWS_EC2_METADATA_DISABLED=true
python3 -m venv "$scratch/venv"
"$scratch/venv/bin/python" -m pip install 'boto3==1.40.0' 'pypdfium2==5.15.2' 'moto[server]==5.1.22'
port=$("$scratch/venv/bin/python" -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')
export KNOWLEDGEOS_TEST_S3_ENDPOINT="http://127.0.0.1:$port"
"$scratch/venv/bin/moto_server" -H 127.0.0.1 -p "$port" >"$scratch/server.log" 2>&1 &
server_pid=$!
attempt=0
until curl -fsS --max-time 2 "$KNOWLEDGEOS_TEST_S3_ENDPOINT/" >/dev/null 2>&1; do
    attempt=$((attempt + 1))
    if ! kill -0 "$server_pid" 2>/dev/null || [ "$attempt" -ge 30 ]; then
        cat "$scratch/server.log" >&2
        exit 1
    fi
    sleep 1
done

cd services/worker
"$scratch/venv/bin/python" -B -m unittest discover -s tests -p test_s3_artifacts.py -v
