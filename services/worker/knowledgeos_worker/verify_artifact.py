"""Verify a configured portable manifest without returning artifact bytes."""

import argparse
import sys

from .artifacts import ArtifactRef, S3Store
from .pdf_task import configured_store


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tenant")
    parser.add_argument("digest")
    parser.add_argument("size", type=int, nargs="?")
    parser.add_argument("--emit", action="store_true")
    args = parser.parse_args()
    store = configured_store()
    if store is None:
        parser.error("portable artifact storage is not configured")
    if args.size is None:
        if not isinstance(store, S3Store):
            parser.error("size is required for filesystem storage")
        ref = store.manifest_reference(args.tenant, args.digest)
    else:
        ref = ArtifactRef(args.tenant, "manifest", 1, args.digest, args.size)
    payload = store.get(args.tenant, ref)
    if args.emit:
        sys.stdout.buffer.write(payload)


if __name__ == "__main__":
    main()
