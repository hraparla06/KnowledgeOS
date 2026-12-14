"""Immutable evidence emitted by document extraction."""

from dataclasses import asdict, dataclass
import hashlib
import json


@dataclass(frozen=True)
class PDFSpan:
    page: int
    ordinal: int
    text: str
    box: tuple[float, float, float, float]


@dataclass(frozen=True)
class PDFManifest:
    source_sha256: str
    spans: tuple[PDFSpan, ...]
    ocr_pages: tuple[int, ...]

    def encode(self) -> bytes:
        return json.dumps(
            {"schema_version": 1, **asdict(self)},
            ensure_ascii=False,
            allow_nan=False,
            sort_keys=True,
            separators=(",", ":"),
        ).encode("utf-8")

    def checksum(self) -> str:
        return hashlib.sha256(self.encode()).hexdigest()
