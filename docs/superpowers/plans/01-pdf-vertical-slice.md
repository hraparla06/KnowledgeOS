# Phase 1 plan for review

Start after Phase 0 passes its gate and Phase 1 is approved. Use authorized synthetic one-page PDFs with text, known page positions and a scanned-page fixture.

1. Write catalog tests for tenant-scoped duplicate imports, changed bytes creating a version, and retrying a registration after failure. Implement version registration and transactional outbox in a catalog-owned schema. Verify with PostgreSQL integration tests and stable operation IDs.
2. Write worker tests for native extraction with normalized page boxes, deterministic span order and the insufficient-text path. Implement extraction using the parser validated in Phase 0. Persist a checksummed evidence artifact and verify that locators round-trip to the original page.
3. Write integration tests for one import through search, duplicate task delivery and a cross-tenant access denial. Process the staged artifact once, publish its immutable generation, and return authorized ranked evidence with resolvable locators. Assert that incomplete generations are unavailable.
4. Run unit and integration tests, capture actual commands and output, review ownership and error handling, and record measured results in the architecture status. Revisit timeouts and fixture choices using the Phase 0 runtime decisions before execution.
