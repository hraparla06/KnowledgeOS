import hashlib
import importlib.util
from pathlib import Path
import tempfile
import unittest

from test_pdf import pdf_fixture


@unittest.skipUnless(importlib.util.find_spec("pypdfium2"), "install the PDF worker extra")
class PDFTaskTest(unittest.TestCase):
    def test_verified_artifact_produces_content_addressed_manifest(self):
        from knowledgeos_worker.pdf_task import process_pdf

        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            source = root / "source.pdf"
            payload = pdf_fixture()
            source.write_bytes(payload)
            digest = hashlib.sha256(payload).hexdigest()
            manifest = process_pdf(source, digest, root)
            self.assertEqual(manifest.parent, root)
            self.assertEqual(manifest.name, hashlib.sha256(manifest.read_bytes()).hexdigest() + ".json")
            self.assertEqual(manifest, process_pdf(source, digest, root))

    def test_checksum_mismatch_publishes_nothing(self):
        from knowledgeos_worker.pdf_task import process_pdf

        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            source = root / "source.pdf"
            source.write_bytes(pdf_fixture())
            with self.assertRaisesRegex(ValueError, "checksum"):
                process_pdf(source, "0" * 64, root)
            self.assertEqual(list(root.iterdir()), [source])

    def test_portable_store_preserves_legacy_manifest_bytes(self):
        from knowledgeos_worker.artifacts import ArtifactRef, FilesystemStore
        from knowledgeos_worker.pdf_task import process_pdf

        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            source = root / "source.pdf"
            payload = pdf_fixture()
            source.write_bytes(payload)
            digest = hashlib.sha256(payload).hexdigest()
            store = FilesystemStore(root / "objects")
            manifest = process_pdf(source, digest, root, portable_store=store)
            data = manifest.read_bytes()
            ref = ArtifactRef("local", "manifest", 1, manifest.stem, len(data))
            self.assertEqual(store.get("local", ref), data)
            self.assertEqual(process_pdf(source, digest, root, portable_store=store), manifest)

    def test_failed_portable_write_does_not_publish_local_result(self):
        from unittest.mock import Mock
        from knowledgeos_worker.artifacts import S3Store
        from knowledgeos_worker.pdf_task import process_pdf

        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            source = root / "source.pdf"
            data = pdf_fixture()
            source.write_bytes(data)
            client = Mock()
            client.put_object.side_effect = OSError("storage unavailable")
            with self.assertRaises(OSError):
                process_pdf(source, hashlib.sha256(data).hexdigest(), root,
                            portable_store=S3Store(client, "test"))
            self.assertEqual(list(root.iterdir()), [source])
