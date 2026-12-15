from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest


class ArtifactStoreTest(unittest.TestCase):
    def test_atomic_duplicate_and_corruption(self):
        from knowledgeos_worker.artifacts import ArtifactRef, FilesystemStore

        with TemporaryDirectory() as directory:
            root = Path(directory)
            store = FilesystemStore(root)
            data = b"evidence"
            ref = ArtifactRef("alice", "manifest", 1, sha256(data).hexdigest(), len(data))
            with self.assertRaises(FileNotFoundError):
                store.get("alice", ref)
            with self.assertRaises(ValueError):
                store.put("alice", ref, b"wrong")
            with self.assertRaises(PermissionError):
                store.put("bob", ref, data)
            with ThreadPoolExecutor(max_workers=4) as pool:
                list(pool.map(lambda _: store.put("alice", ref, data), range(8)))
            self.assertEqual(store.get("alice", ref), data)
            self.assertEqual(len(list(root.rglob(ref.sha256))), 1)
            with self.assertRaises(PermissionError):
                store.get("bob", ref)
            (root / ref.key()).write_bytes(b"corrupt!")
            with self.assertRaises(ValueError):
                store.get("alice", ref)

    def test_failed_write_leaves_no_published_object(self):
        from unittest.mock import patch
        from knowledgeos_worker.artifacts import ArtifactRef, FilesystemStore

        with TemporaryDirectory() as directory:
            root = Path(directory)
            store = FilesystemStore(root)
            data = b"evidence"
            ref = ArtifactRef("alice", "manifest", 1, sha256(data).hexdigest(), len(data))
            with patch("knowledgeos_worker.artifacts.os.fsync", side_effect=OSError("disk full")):
                with self.assertRaises(OSError):
                    store.put("alice", ref, data)
            self.assertFalse((root / ref.key()).exists())
            self.assertFalse(list(root.rglob(".staging-*")))
            store.put("alice", ref, data)
            self.assertEqual(store.get("alice", ref), data)

    def test_shared_reference_fixture(self):
        import json
        from knowledgeos_worker.artifacts import ArtifactRef

        path = Path(__file__).resolve().parents[3] / "contracts/artifacts/reference-v1.json"
        fixture = json.loads(path.read_text())
        self.assertEqual(ArtifactRef(**fixture["reference"]).key(), fixture["key"])
