import json
import os
from pathlib import Path
import subprocess
import unittest

ROOT = Path(__file__).resolve().parents[2]


class ComposeConfigTest(unittest.TestCase):
    def test_postgres_readiness_uses_final_tcp_listener(self):
        result = subprocess.run(
            ["docker", "compose", "config", "--format", "json"],
            cwd=ROOT, env={**os.environ, "POSTGRES_PASSWORD": "test-config-only"},
            capture_output=True, text=True, check=True,
        )
        healthcheck = json.loads(result.stdout)["services"]["postgres"]["healthcheck"]
        self.assertIn("127.0.0.1", healthcheck["test"])
