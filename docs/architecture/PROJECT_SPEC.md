# Product specification
## Goal
KnowledgeOS transforms authorized documents, lecture recordings, images, notes, web snapshots and code into searchable, related evidence. Students, researchers, individuals and enterprises share the same collection/source abstraction. Build a production-oriented public portfolio release in 16–24 weeks; backend 85%, UI 15% (planning allocation). All requirements below are intended scope, not completed features.

## Deployment profiles
- Local default: single-user, loopback, Compose with PostgreSQL and NATS, filesystem objects, bounded workers, optional native host inference. No Internet needed after explicitly downloading dependencies/models. Tauri is a client, not a magic installer for all infrastructure. A standalone SQLite profile is a stretch compatibility target, not a second mandatory backend during MVP.
- Server: multi-user authenticated, tenant-isolated service deployment, S3-compatible objects, TLS, Kubernetes manifests and horizontal scaling experiments. Run local kind/k3d or equivalent before any paid cloud. Cloud-provider-neutral; external API adapters disabled by default.

## Functional requirements
| ID | Requirement | Acceptance |
|---|---|---|
| F01 | Collections, import, version, delete | Duplicate within tenant reuses content; changed source becomes new version; deletion fences search and removes derived data per policy |
| F02 | PDF extraction | Page, region and quoted span resolve to immutable original; OCR fallback for scans |
| F03 | Video/audio extraction | Local ASR, timestamps, adaptive keyframes, OCR, visual embeddings, transcript/frame links |
| F04 | Other sources | PPTX via safe conversion or parser, images/OCR, text/Markdown notes, saved HTML and authorized URL fetch opt-in, code with language/symbol/line spans |
| F05 | Hybrid search | Filtered lexical/dense/visual retrieval, RRF, reranking, context expansion, diversity; no generation required |
| F06 | Evidence answers | Structured claims and source locators, unsupported/abstain state, separate general knowledge mode, citations resolve |
| F07 | Incremental indexing | Stage fingerprints, reuse, immutable index manifests, atomic pointer publish, restart recovery |
| F08 | Durable jobs | DAG, retry, lease, fencing, cancellation, progress, bounded resources and fault recovery |
| F09 | Research | Paper metadata, methods/datasets/results/limitations with units, figure/table search, conservative DOI/title links, graph traversal |
| F10 | Clients | CLI, minimal React web app, Tauri shell, SDK for import/search/jobs/evidence |
| F11 | Tenancy | Tenant collections, membership, ACLs, admin/editor/viewer, authenticated server; no cross-tenant data exposure |
| F12 | Operations | Traces, metrics, logs, health/readiness, backups, fault tests, benchmark artifacts and release demo |

## Nonfunctional requirements
Offline verification; no invented citations; observable retries; immutable source versions; bounded queues and memory; validated uploads; safe parser isolation; schema versioning; reproducible experiments. Initial performance thresholds are hypotheses listed in BENCHMARKS.md. No foundational model training, arbitrary site crawling, universal handwriting/equation recognition, enterprise compliance claims or automatic remote upload. Advanced math recognition, arbitrary image queries and code semantic search are release-extension work after core reliability gates.

## User flows
Import source -> accepted job -> watch progress -> ready version -> search -> inspect PDF box/video range/code lines -> optionally ask -> verify cited claims. Replace source -> old ready version serves until atomic publication -> new version appears; explicit deletion immediately prevents new reads. Research: select papers -> compare fields -> inspect each evidence reference. Admin: invite tenant member, manage access, export/delete data.

## Release levels
R0 foundation; R1 PDF search + durable distributed processing; R2 multimodal and generation; R3 multi-user, research, additional formats and desktop; R4 scaling/benchmark/release. Full plan retains all requested features but advanced optimizations are contingent on core quality and calendar. A tested subset is preferable to claiming production readiness for unimplemented features.
