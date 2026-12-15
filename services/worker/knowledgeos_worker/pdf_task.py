"""Process an already staged local PDF into an immutable evidence artifact."""

import argparse
import hashlib
import os
from pathlib import Path
import tempfile

from .artifacts import ArtifactRef, FilesystemStore, S3Store
from .pdf import MAX_PDF_BYTES, extract_pdf


def process_pdf(
    source: Path, expected_sha256: str, output_dir: Path, *,
    portable_store: FilesystemStore | S3Store | None = None,
) -> Path:
    with source.open("rb") as handle:
        payload = handle.read(MAX_PDF_BYTES + 1)
    if len(payload) > MAX_PDF_BYTES:
        raise ValueError("PDF exceeds the byte limit")
    if hashlib.sha256(payload).hexdigest() != expected_sha256:
        raise ValueError("PDF checksum does not match staged artifact")

    encoded = extract_pdf(payload, ocr_executable=os.getenv("KNOWLEDGEOS_OCR_EXECUTABLE")).encode()
    digest = hashlib.sha256(encoded).hexdigest()
    if portable_store is not None:
        portable_store.put("local", ArtifactRef("local", "manifest", 1, digest, len(encoded)), encoded)
    destination = output_dir / (digest + ".json")
    with tempfile.NamedTemporaryFile(dir=output_dir, prefix=".pdf-manifest-") as staged:
        staged.write(encoded)
        staged.flush()
        os.fsync(staged.fileno())
        try:
            os.link(staged.name, destination)
        except FileExistsError:
            with destination.open("rb") as handle:
                if handle.read(len(encoded) + 1) != encoded:
                    raise ValueError("existing manifest failed content verification")
    return destination


def configured_store() -> FilesystemStore | S3Store | None:
    root = os.getenv("KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT")
    endpoint = os.getenv("KNOWLEDGEOS_ARTIFACT_S3_ENDPOINT")
    bucket = os.getenv("KNOWLEDGEOS_ARTIFACT_S3_BUCKET")
    if bool(endpoint) != bool(bucket) or (root and endpoint):
        raise ValueError("configure one portable filesystem root or an explicit S3 endpoint and bucket")
    if endpoint and bucket:
        import boto3
        from botocore.config import Config

        return S3Store(boto3.client(
            "s3", endpoint_url=endpoint, region_name="us-east-1",
            config=Config(connect_timeout=3, read_timeout=5,
                          retries={"total_max_attempts": 2},
                          s3={"addressing_style": "path"}),
        ), bucket)
    return FilesystemStore(Path(root)) if root else None


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("sha256")
    parser.add_argument("output_dir", type=Path)
    args = parser.parse_args()
    print(process_pdf(args.source, args.sha256, args.output_dir, portable_store=configured_store()).name)


if __name__ == "__main__":
    main()
