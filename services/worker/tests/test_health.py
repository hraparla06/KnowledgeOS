import unittest


class HealthTest(unittest.TestCase):
    def test_worker_reports_health(self):
        from knowledgeos_worker.health import health

        self.assertEqual(health(), {"status": "ok"})
