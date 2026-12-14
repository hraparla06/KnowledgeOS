"""Process an already staged local PDF into an immutable evidence artifact."""

import argparse
import hashlib
import os
from pathlib import Path
import tempfile

from .pdf import MAX_PDF_BYTES, extract_pdf


def process_pdf(source: Path, expected_sha256: str, output_dir: Path) -> Path:
    with source.open("rb") as handle:
        payload = handle.read(MAX_PDF_BYTES + 1)
    if len(payload) > MAX_PDF_BYTES:
        raise ValueError("PDF exceeds the byte limit")
    if hashlib.sha256(payload).hexdigest() != expected_sha256:
        raise ValueError("PDF checksum does not match staged artifact")

    encoded = extract_pdf(payload, ocr_executable=os.getenv("KNOWLEDGEOS_OCR_EXECUTABLE")).encode()
    destination = output_dir / (hashlib.sha256(encoded).hexdigest() + ".json")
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


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("sha256")
    parser.add_argument("output_dir", type=Path)
    args = parser.parse_args()
    print(process_pdf(args.source, args.sha256, args.output_dir).name)


if __name__ == "__main__":
    main()
