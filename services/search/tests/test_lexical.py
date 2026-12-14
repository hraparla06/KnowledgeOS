import unittest


class SearchTest(unittest.TestCase):
    def test_scope_generation_and_ranking(self):
        from knowledgeos_search.lexical import Evidence, search

        rows = [
            Evidence("a", "tenant", "c", "published", "v1", 1, "alpha alpha"),
            Evidence("b", "tenant", "c", "published", "v1", 2, "alpha beta"),
            Evidence("private", "other", "c", "published", "v2", 1, "alpha alpha alpha"),
            Evidence("staged", "tenant", "c", "building", "v3", 1, "alpha alpha alpha"),
            Evidence("unselected", "tenant", "private", "published", "v4", 1, "alpha alpha alpha"),
        ]
        hits = search(rows, tenant_id="tenant", generations={"c": "published"}, query="ALPHA", limit=2)
        self.assertEqual([hit.evidence_id for hit in hits], ["a", "b"])

    def test_no_publication_returns_no_evidence(self):
        from knowledgeos_search.lexical import Evidence, search

        rows = [Evidence("a", "tenant", "c", "staged", "v1", 1, "alpha")]
        self.assertEqual(search(rows, tenant_id="tenant", generations={}, query="alpha", limit=10), [])
