"""Opt-in contract tests against a disposable local S3 bucket."""

from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
import os
from urllib.parse import urlsplit
from uuid import uuid4
import unittest

from knowledgeos_worker.artifacts import ArtifactRef, S3Store


@unittest.skipUnless(os.getenv("KNOWLEDGEOS_TEST_S3_ENDPOINT"), "local S3 endpoint not configured")
class S3ArtifactTest(unittest.TestCase):
    def test_verified_publication(self):
        import boto3
        from botocore.config import Config

        endpoint = os.environ["KNOWLEDGEOS_TEST_S3_ENDPOINT"]
        if urlsplit(endpoint).hostname not in ("localhost", "127.0.0.1", "::1"):
            self.fail("the artifact test requires a loopback S3 endpoint")
        client = boto3.client(
            "s3", endpoint_url=endpoint, region_name="us-east-1",
            config=Config(connect_timeout=3, read_timeout=5, retries={"total_max_attempts": 1}),
        )
        bucket = "knowledgeos-test-" + uuid4().hex
        client.create_bucket(Bucket=bucket)
        self.addCleanup(client.delete_bucket, Bucket=bucket)
        data = b"verified artifact"
        ref = ArtifactRef("alice", "manifest", 1, sha256(data).hexdigest(), len(data))
        self.addCleanup(client.delete_object, Bucket=bucket, Key=ref.key())
        store = S3Store(client, bucket)

        with self.assertRaises(FileNotFoundError):
            store.get("alice", ref)
        with self.assertRaises(PermissionError):
            store.put("bob", ref, data)
        with self.assertRaises(ValueError):
            store.put("alice", ref, b"partial")
        with self.assertRaises(FileNotFoundError):
            store.get("alice", ref)

        with ThreadPoolExecutor(max_workers=3) as pool:
            list(pool.map(lambda _: store.put("alice", ref, data), range(6)))
        self.assertEqual(store.get("alice", ref), data)
        with self.assertRaises(PermissionError):
            store.get("bob", ref)

        client.put_object(Bucket=bucket, Key=ref.key(), Body=b"corrupted bytes!")
        with self.assertRaises(ValueError):
            store.get("alice", ref)
        with self.assertRaises(ValueError):
            store.put("alice", ref, data)

    def test_pdf_worker_writes_verified_manifest(self):
        from pathlib import Path
        from tempfile import TemporaryDirectory
        from unittest.mock import patch

        from knowledgeos_worker.pdf_task import configured_store, process_pdf
        from knowledgeos_worker.verify_artifact import main as verify
        from test_pdf import pdf_fixture

        endpoint = os.environ["KNOWLEDGEOS_TEST_S3_ENDPOINT"]
        if urlsplit(endpoint).hostname not in ("localhost", "127.0.0.1", "::1"):
            self.fail("the artifact test requires a loopback S3 endpoint")
        bucket = "knowledgeos-test-" + uuid4().hex
        with patch.dict(os.environ, {
            "KNOWLEDGEOS_ARTIFACT_S3_ENDPOINT": endpoint,
            "KNOWLEDGEOS_ARTIFACT_S3_BUCKET": bucket,
            "KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT": "",
        }):
            store = configured_store()
        store.client.create_bucket(Bucket=bucket)
        self.addCleanup(store.client.delete_bucket, Bucket=bucket)
        self.addCleanup(self._delete_objects, store, bucket)

        with TemporaryDirectory() as temporary:
            directory = Path(temporary)
            pdf = pdf_fixture()
            source = directory / "source.pdf"
            source.write_bytes(pdf)
            digest = sha256(pdf).hexdigest()
            manifest = process_pdf(source, digest, directory, portable_store=store)
            payload = manifest.read_bytes()
            ref = ArtifactRef("local", "manifest", 1, manifest.stem, len(payload))
            self.assertEqual(store.get("local", ref), payload)
            self.assertEqual(process_pdf(source, digest, directory, portable_store=store), manifest)
            with patch.dict(os.environ, {
                "KNOWLEDGEOS_ARTIFACT_S3_ENDPOINT": endpoint,
                "KNOWLEDGEOS_ARTIFACT_S3_BUCKET": bucket,
                "KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT": "",
            }), patch("sys.argv", ["verify_artifact", "local", ref.sha256, "--emit"]):
                from io import BytesIO
                from types import SimpleNamespace

                output = BytesIO()
                with patch("sys.stdout", SimpleNamespace(buffer=output)):
                    verify()
                self.assertEqual(output.getvalue(), payload)
                store.client.put_object(Bucket=bucket, Key=ref.key(), Body=b"corrupt")
                with self.assertRaises(ValueError):
                    verify()


    @staticmethod
    def _delete_objects(store, bucket):
        for item in store.client.list_objects_v2(Bucket=bucket).get("Contents", []):
            store.client.delete_object(Bucket=bucket, Key=item["Key"])
