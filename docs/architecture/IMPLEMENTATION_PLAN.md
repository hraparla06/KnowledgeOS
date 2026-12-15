# Master implementation roadmap

[Revised execution sequence and acceptance gates](REMAINING_ROADMAP.md) govern Phases 2 onward. The original phase numbering, feature scope and verification requirements below remain in force. The week ranges are the original planning estimates.

Each phase is a gate, not a promise of completion by a fixed date. Execute in dependency order, parallelize only independent tasks. Target 16–24 weeks; protect core milestones and defer optional optimizations if needed. Every work package requires a phase-specific TDD plan with exact filenames/tests/commands before code, based on actual repository. User approval before each commit/push. Suggested commit messages are proposals only.

| Phase | Weeks | Deliverable | Gate |
|---|---|---|---|
| 0 | 1–2 | repo/bootstrap + compatibility spikes | documented working toolchain, contracts skeleton, ADRs |
| 1 | 3–4 | distributed PDF lexical vertical slice | real import -> job -> search -> page evidence |
| 2 | 5–6 | durable orchestration and incremental storage | T01–T05, T13 pass |
| 3 | 7–8 | hybrid retrieval and crash consistency | T06–T08, baselines recorded |
| 4 | 9–11 | audio/video/visual pipeline | T10–T11, temporal fidelity |
| 5 | 12–13 | local inference and citations | T12/T15, support evaluation |
| 6 | 14–16 | additional formats, research graph, tenancy | T09, F04/F09/F11 |
| 7 | 17–18 | resource control and broker comparison | T14/T17 and actual benchmark report |
| 8 | 19–20 | minimal UI/Tauri/SDK | end-to-end user flows and diagnostics |
| 9 | 21–24 | Kubernetes/scaling/release | T16/T18, CI, demo and measured results |

## Phase 0 — foundation
See docs/superpowers/plans/00-foundation.md. Check hardware, language tools, Docker, existing repository and licensing. Establish contracts and skeleton, no full implementation. Proposed commit: Initialize KnowledgeOS development foundation.

## Phase 1 — PDF vertical slice
- contracts/proto/knowledgeos/v1/catalog.proto, jobs.proto, search.proto; contracts/openapi/v1.yaml; contract tests first.
- services/catalog/migrations/0001_sources.sql, internal/sources/{repository,service}.go: tenant default, source/version registration, idempotent import, artifact checksum. Tests for duplicate/missing/invalid source.
- services/orchestrator/internal/jobs/{repository,service}.go: durable minimal queued tasks, outbox publisher, worker result acceptance. tests duplicate event and restart.
- services/worker/knowledgeos_worker/pdf.py, evidence.py: native text/layout extraction with precise normalized boxes, synthetic fixture tests; OCR fallback when text insufficient. Worker consumes task refs, returns manifest.
- services/search/knowledgeos_search/lexical.py: simple lexical baseline (Postgres text search or small in-process reference), scope/version filtering; Rust Tantivy adapter next phase. services/gateway/internal/http/{sources,search,jobs}.go; CLI import/status/search. Integration fixture test end-to-end. Gate: Compose start, import PDF, query returns valid page and excerpt with generation disabled; no external network after setup. Proposed commit: Implement distributed PDF ingestion and search.

## Phase 2 — durable jobs and artifact store
- orchestrator/internal/scheduler/{dag,claim,lease,reaper,retry,cancel}.go, migrations/0002_tasks.sql; fake clock tests cycle detection, ordering, fence, cancel, retry, parallel claims; transactional outbox/inbox tests.
- libs/storage or service-owned adapters for filesystem and S3 contract; tenant-scoped artifact keys, atomic writes, checksum verification, stage fingerprints and dependency invalidation. Tests disk full, stale output, duplicate content, changed parser/model version.
- Worker checkpoint per stage, job SSE from durable event sequence, reconciliation loop, dead-letter/replay operator commands. Kill/restart Compose worker between stage commit and ack, record effects. Gate T01–T05/T13. Proposed commit: Add durable orchestration and incremental artifact processing.

## Phase 3 — retrieval and index generations
- services/embedding/adapter.py, batch.py, model_registry.py; deterministic fake tests and explicit real model smoke. services/lexical/src/{index,query,reader}.rs with Tantivy, protobuf client; tokenizer fixture tests.
- services/indexer/{manifest,builder,publisher,reconcile,gc}.py: FAISS Flat, stable ID map, immutable files, checksum, CAS publication, reader leases/retention. Catalog visibility transaction and epoch tests. Fault injection at each publish boundary; replacement/deletion with concurrent query.
- services/search/{planner,dense,fusion,rerank,context,cache}.py: scope before retrieval, RRF, stable ties, model adapter, diagnostics, optional rerank. benchmarks/retrieval harness BM25 vs dense vs RRF. Gate T06–T08 and labeled baseline. Proposed commit: Implement hybrid retrieval and atomic index publication.

## Phase 4 — multimodal media
- worker/media/{probe,audio,transcribe,frames,ocr,align}.py: FFmpeg subprocess argv, timestamps, adaptive dedup, OCR confidence, interval joins; fixtures VFR, offsets, corrupted media, rotated frame. Segment checkpoints and cancellation.
- embedding/visual.py, search/visual.py, indexer visual manifest channel: text-image compatible model, visual-only query fixture. Link figures to transcript and document evidence; image query endpoint. Benchmark fixed vs scene/adaptive and transcript-only vs multimodal. Gate T10/T11, playable timestamp and crop. Proposed commit: Add multimodal media retrieval and evidence alignment.

## Phase 5 — inference and evidence answers
- services/inference/{runtime,local,external,context,claims,validate,stream}.py; llama.cpp adapter, cancellation, source-only/general mode, structured schema, exact spans, abstention; external adapter disabled by default, consent/egress tests. Gateway answer streaming, citation resolver revalidation. Human-label claim support held-out. Gate T12/T15. Proposed commit: Add evidence-grounded local inference.

## Phase 6 — scope expansion and tenancy
- worker/parsers/{slides,image,notes,html,code}.py: format registry, safe conversion, tree-sitter optional, URL fetch isolated and opt-in; exact locators and malicious input fixtures.
- research/{metadata,graph,compare}.py: DOI/title linking with provenance, typed edges, bounded traversal, comparison units/limitations. Tests ambiguous DOI/title and unsupported field.
- catalog/internal/authz, migrations/ACL/RLS; gateway/internal/auth OIDC adapter, roles, quotas, tenant-scoped artifacts/indexes/cache keys. Test tenant A vs B for every surface, revoke during streaming. Tenancy IDs present from Phase 1; never deploy server mode until isolation gate. Gate T09 and F04/F09/F11. Proposed commit: Extend source formats and tenant-isolated research workflows.

## Phase 7 — scheduling, broker and optimization
- orchestrator/internal/resources/{admission,fairness,estimator}.go and resource-agent capacity heartbeat; bounded worker pools, batch sizes, priority aging, memory test, OOM recovery.
- libs/broker/{nats,kafka} language adapters with identical semantics; Kafka Compose profile; T17 parity, durable offset policy, broker benchmark report + ADR. No dual-write production complexity.
- indexer/segments.py and compact.py: optional delta generations, compaction with pinned readers; FAISS ANN/PQ experiments and adaptive planner; Redis cache only if measured. Gate T14/T17, resource/broker/ANN results. Proposed commit: Benchmark distributed scheduling and retrieval optimizations.

## Phase 8 — frontend and clients
- apps/web/src/{library,search,evidence,answers,jobs,diagnostics}/; React TypeScript, accessible basic UI, PDF highlight and timestamp seek, generated REST client, SSE reconnect, error states. Playwright end-to-end on synthetic fixture.
- apps/desktop/src-tauri/: authenticated local connection, no public listener, minimal shell. CLI and Python SDK documented; test API compatibility and cancellation. Basic UI may be used earlier for vertical slices. Gate import/search/view/answer/delete and offline mode. Proposed commit: Add KnowledgeOS clients and evidence viewer.

## Phase 9 — deployment and public release
- deploy/helm/knowledgeos, compose profiles, observability/otel, prometheus, grafana; readiness, quotas, migration, network policies, local cluster smoke. .github/workflows/{ci,integration,release}.yaml, SBOM/license review.
- benchmarks/scaling: 1/2/4 workers, failure injection and backup restore; actual results and raw artifacts; test offline, security review, demo licensed corpus, README architecture and commands, limitations and roadmap.
- Gate T16/T18 and release definition in TESTING_PLAN. Optional features only when earlier tests green: advanced equation recognition, page-image late interaction, quantized vectors, standalone SQLite, connectors, custom native optimization. Proposed commit: Package and verify KnowledgeOS release.

## Phase handoff checklist
- [ ] Scope/ADR reviewed and phase plan approved.
- [ ] Tests added and expected failing behavior demonstrated where applicable.
- [ ] Implementation minimal, no unrelated changes.
- [ ] Unit, contract, integration and fault tests executed as relevant.
- [ ] Actual results and limitations recorded in STATUS.md.
- [ ] Review complete; user approves commit/push separately.
