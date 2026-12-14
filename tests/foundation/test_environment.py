import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]


class EnvironmentCheckTest(unittest.TestCase):
    def run_check(self, architecture, missing=None):
        with tempfile.TemporaryDirectory() as directory:
            for name in ("uname", "git", "go", "python3", "rustc", "cargo", "docker", "protoc"):
                if name == missing:
                    continue
                stub = Path(directory, name)
                stub.write_text(
                    f"#!/bin/sh\nprintf '%s\\n' '{architecture}'\n"
                    if name == "uname" else "#!/bin/sh\nexit 0\n"
                )
                stub.chmod(0o755)
            return subprocess.run(
                ["/bin/sh", str(ROOT / "scripts/check-env.sh")],
                env={**os.environ, "PATH": directory},
                capture_output=True, text=True, check=False,
            )

    def test_supported_environment(self):
        self.assertEqual(self.run_check("arm64").returncode, 0)

    def test_missing_tool_is_reported(self):
        result = self.run_check("x86_64", missing="cargo")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("cargo", result.stderr)

    def test_unsupported_host_architecture_is_reported(self):
        result = self.run_check("i686")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unsupported architecture: i686", result.stderr)
