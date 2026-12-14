from pathlib import Path
import subprocess
import tempfile
import unittest

PROTO_ROOT = Path(__file__).resolve().parents[2] / "contracts/proto"


class PDFSliceContractTest(unittest.TestCase):
    def test_pdf_slice_services_compile_together(self):
        with tempfile.TemporaryDirectory() as directory:
            descriptor = Path(directory, "slice.pb")
            result = subprocess.run(
                ["protoc", f"-I{PROTO_ROOT}", f"--descriptor_set_out={descriptor}",
                 *[f"knowledgeos/v1/{name}.proto" for name in ("catalog", "jobs", "search")]],
                capture_output=True, text=True, check=False,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertGreater(descriptor.stat().st_size, 0)
