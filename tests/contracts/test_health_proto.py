from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

PROTO_ROOT = Path(__file__).resolve().parents[2] / "contracts/proto"


class HealthContractTest(unittest.TestCase):
    def test_health_contract_compiles_and_generates_python_binding(self):
        protoc = shutil.which("protoc")
        self.assertIsNotNone(protoc, "protoc is required")
        with tempfile.TemporaryDirectory() as temporary:
            result = subprocess.run(
                [protoc, f"-I{PROTO_ROOT}", f"--python_out={temporary}",
                 "knowledgeos/v1/health.proto"],
                capture_output=True, text=True, check=False,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            binding = Path(temporary, "knowledgeos/v1/health_pb2.py")
            self.assertTrue(binding.is_file())
            compile(binding.read_bytes(), str(binding), "exec")
