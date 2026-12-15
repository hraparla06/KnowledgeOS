"""Versioned references and bounded, immutable artifact storage."""

from dataclasses import dataclass
from hashlib import sha256
import os
from pathlib import Path
import re
import tempfile

MAX_BYTES = 32 << 20


@dataclass(frozen=True)
class ArtifactRef:
    tenant_id: str
    kind: str
    schema_version: int
    sha256: str
    size: int

    def __post_init__(self) -> None:
        if not re.fullmatch(r"[a-zA-Z0-9_-]{1,128}", self.tenant_id):
            raise ValueError("invalid artifact tenant")
        if not re.fullmatch(r"[a-z][a-z0-9_-]{0,31}", self.kind):
            raise ValueError("invalid artifact kind")
        if type(self.schema_version) is not int or self.schema_version != 1:
            raise ValueError("unsupported artifact reference version")
        if not re.fullmatch(r"[0-9a-f]{64}", self.sha256):
            raise ValueError("invalid artifact digest")
        if type(self.size) is not int or not 0 <= self.size <= MAX_BYTES:
            raise ValueError("invalid artifact size")

    def key(self) -> str:
        return f"v1/{self.tenant_id}/{self.kind}/{self.sha256}"

    def authorize(self, tenant: str) -> None:
        if tenant != self.tenant_id:
            raise PermissionError("artifact tenant mismatch")

    def verify(self, data: bytes) -> bytes:
        if len(data) != self.size or sha256(data).hexdigest() != self.sha256:
            raise ValueError("artifact failed integrity verification")
        return data


class FilesystemStore:
    def __init__(self, root: Path):
        self.root = root

    def get(self, tenant: str, ref: ArtifactRef) -> bytes:
        ref.authorize(tenant)
        with (self.root / ref.key()).open("rb") as source:
            return ref.verify(source.read(ref.size + 1))

    def put(self, tenant: str, ref: ArtifactRef, data: bytes) -> None:
        ref.authorize(tenant)
        ref.verify(data)
        destination = self.root / ref.key()
        destination.parent.mkdir(parents=True, exist_ok=True)
        with tempfile.NamedTemporaryFile(dir=destination.parent, prefix=".staging-") as staged:
            staged.write(data)
            staged.flush()
            os.fsync(staged.fileno())
            try:
                os.link(staged.name, destination)
            except FileExistsError:
                self.get(tenant, ref)


class S3Store:
    """Use an injected S3 client supporting conditional PutObject."""

    def __init__(self, client, bucket: str):
        self.client = client
        self.bucket = bucket

    def manifest_reference(self, tenant: str, digest: str) -> ArtifactRef:
        key = ArtifactRef(tenant, "manifest", 1, digest, 0).key()
        result = self.client.head_object(Bucket=self.bucket, Key=key)
        return ArtifactRef(tenant, "manifest", 1, digest, result["ContentLength"])

    def get(self, tenant: str, ref: ArtifactRef) -> bytes:
        ref.authorize(tenant)
        try:
            result = self.client.get_object(Bucket=self.bucket, Key=ref.key())
        except Exception as error:
            if _status(error) == 404:
                raise FileNotFoundError(ref.key()) from error
            raise
        body = result["Body"]
        try:
            chunks = bytearray()
            while len(chunks) <= ref.size:
                chunk = body.read(min(65536, ref.size + 1 - len(chunks)))
                if not chunk:
                    break
                chunks.extend(chunk)
            return ref.verify(bytes(chunks))
        finally:
            body.close()

    def put(self, tenant: str, ref: ArtifactRef, data: bytes) -> None:
        ref.authorize(tenant)
        ref.verify(data)
        try:
            self.client.put_object(
                Bucket=self.bucket, Key=ref.key(), Body=data, IfNoneMatch="*",
            )
        except Exception as error:
            if _status(error) != 412:
                raise
            self.get(tenant, ref)


def _status(error: Exception) -> int | None:
    return getattr(error, "response", {}).get("ResponseMetadata", {}).get("HTTPStatusCode")
