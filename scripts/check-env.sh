#!/bin/sh
set -u

failed=0
architecture=$(uname -m) || exit 1
case "$architecture" in
    arm64|aarch64|x86_64) ;;
    *) printf 'unsupported architecture: %s\n' "$architecture" >&2
       failed=1 ;;
esac

for tool in git go python3 rustc cargo docker protoc; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        printf 'missing required tool on PATH: %s\n' "$tool" >&2
        failed=1
    fi
done

if command -v docker >/dev/null 2>&1 && ! docker compose version >/dev/null 2>&1; then
    printf '%s\n' 'Docker Compose is unavailable' >&2
    failed=1
fi

exit "$failed"
