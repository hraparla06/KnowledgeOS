# Architecture

[ADR 0012](adr/0012-python-data-plane.md) governs the remaining implementation. The diagrams below describe the target topology. See [STATUS.md](STATUS.md) for the running PDF slice and recorded verification.

## Context and containers
```mermaid
flowchart TD
  UI[React / Tauri / CLI / SDK] --> GW[Go gateway]
  GW --> CAT[Go catalog and evidence]
  GW --> ORC[Go orchestrator]
  GW --> Q[Python search]
  GW --> L[Python inference]
  CAT --> DB[(PostgreSQL)]
  ORC --> DB
  ORC <--> BUS[NATS JetStream or Kafka]
  BUS <--> W[Python document / media / embedding workers]
  W --> OBJ[(Tenant-scoped object store)]
  W --> CAT
  W --> IDX[Python index manager]
  IDX --> OBJ
  IDX --> CAT
  Q --> CAT
  Q --> V[FAISS vector readers]
  Q --> T[Rust Tantivy lexical reader]
  L --> Q
  L --> MODEL[Local native model or opt-in external adapter]
  CAT --> G[Research graph module]
  ORC --> R[Resource manager / host agent]
```
Start with five independently running application units: gateway, catalog, orchestrator, processing worker and search/index service, plus PostgreSQL and JetStream. Add Rust lexical reader and independent inference/embedding/media workers once the vertical slice is working. Resource manager begins inside orchestrator; graph begins inside catalog/research module. Split on demonstrated need, not directory count. No synchronous chains for ingestion. Public requests go through gateway; internal gRPC carries deadlines and service identity. Artifact bytes use object storage/streaming, not broker messages.

## Data ownership
One PostgreSQL cluster in local deployment, isolated schemas and restricted service roles. Catalog owns tenants, ACLs, source versions, evidence, index generation metadata and visibility pointer. Orchestrator owns jobs/tasks/leases/outbox. Search/index owns build manifests and retrieval caches; catalog is sole publisher of active pointer. Inference owns answer records. Graph owns derived edges. Each writes its own state only; cross-service requests or events update other domains. Redis is optional disposable cache/rate limiter, never truth for leases/ACLs/job status. Object storage is immutable, tenant-scoped, checksummed; local filesystem adapter and S3 adapter share contract. Indexes are derived, reproducible data.

## Import and publication
```mermaid
sequenceDiagram
 participant U as Client
 participant C as Catalog
 participant O as Orchestrator
 participant B as Broker
 participant W as Worker
 participant I as Index manager
 U->>C: Register source + hash + idempotency key
 C->>C: Commit version and outbox
 C-->>U: 202 accepted + job reference
 C->>B: Publish source.registered
 B->>O: Create DAG idempotently
 O->>B: Dispatch ready task + attempt + fence
 B->>W: Deliver task
 W->>C: Register immutable artifact/evidence using fence validation
 W->>O: Complete task with attempt/fence
 O->>B: Publish next ready tasks
 I->>C: Request CAS publication of validated manifest
 C->>C: Atomically activate generation and eligible source versions
```
The gateway returns stable operation/job identifier allocated with registration; job creation may be eventual. Workers write attempt-scoped staging objects; orchestrator accepts a result only if the current fencing token matches. Catalog admits evidence only via a validated committed result reference; stale staged blobs cannot activate a version. Define cross-service reconciliation for accepted results not yet reflected in catalog. Outbox relays publish with stable event IDs and retry. Consumers ack only after durable inbox+effect commit (or durable task acceptance). No global distributed transaction; use monotonic state/version checks and reconciliation.

## Query consistency
Catalog returns authorized tenant/collection scope, visibility epoch and current manifest. Search pins immutable generation, performs lexical/dense/visual candidate retrieval inside scope, fuses ranks, checks active versions and permissions again before responding. Delete/revoke immediately increments visibility epoch, invalidates cached results and filters candidate IDs; in-flight responses revalidate before output, streams terminate on revocation as detectable. Do not promise retracting bytes already delivered. Index reader does not serve a generation until all required segments verified and loaded; route only to ready replicas; otherwise return retryable unavailable rather than mix versions. Source replacement switches pointer and version visibility in the same catalog transaction. GC after reader leases expire and retention rules allow. Missing/corrupt manifest triggers fail closed and rebuild/recovery, not silent fallback to deleted data.

## Resource profiles
CPU-only Compose is portable. On macOS use explicitly configured native llama.cpp/whisper.cpp host runtime if acceleration available; Docker Linux containers do not automatically access Metal. Host service loopback/authenticated bridge only; no public binding. Resource scheduler accounts for CPU slots, memory estimates, GPU slots, model residency and per-tenant limits. Kubernetes uses resource requests/limits and queue-depth scaling only after measured capacity; no requirement for public cloud. If memory constrained disable optional workers and model modes.

## Decisions (ADRs to ratify in phase 0)
| ADR | Decision | Rejected / trade-off |
|---|---|---|
| 001 | Modular microservices with progressive splits | Monolith simpler but user explicitly chose distributed; avoid gratuitous splits |
| 002 | Go control plane, Python ML/search, Rust lexical/native | Single-language simpler; three languages cost build/contract complexity |
| 003 | NATS first, Kafka adapter benchmark | No dual production broker; choose after measurement |
| 004 | PostgreSQL truth + immutable artifacts | SQLite-only cannot easily share distributed writes; local SQLite later optional |
| 005 | At-least-once effects + outbox/inbox + fencing | Exactly-once across external systems not guaranteed |
| 006 | Immutable generation snapshots + CAS | In-place vector mutations expose partial updates |
| 007 | FAISS Flat then ANN; Tantivy BM25 | Managed search obscures custom retrieval; Python baseline permitted |
| 008 | Local-first with explicit provider consent | Cloud-first contradicts privacy requirement |
| 009 | Tenant-scoped indexes, ACL revalidation | Global index post-filter alone risks leakage and poor recall |
| 010 | Compose first, Helm later | Kubernetes-first slows development; validate on local cluster |

No benchmark or actual compatibility result exists yet. Record each ADR with status, alternatives, rationale, consequences, reversal trigger and date.
