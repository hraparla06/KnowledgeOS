# Service contracts and responsibilities

| Unit / proposed path | Language | Owns / input -> output | Scaling and failure behavior |
|---|---|---|---|
| services/gateway | Go | REST/SSE, auth, request IDs, quotas -> gRPC | Stateless replicas, bounded streams, timeouts, 429/503 |
| services/catalog | Go | tenants, sources, evidence, permissions, visibility -> authorized metadata, locator | DB transactions, optimistic versions, outbox, no direct index mutation |
| services/orchestrator | Go | DAG, jobs, leases, attempts -> ready tasks/events | Multiple schedulers claim with row locks/conditional update, fencing, stale lease reaper |
| services/worker | Python | document/media task references -> staged artifacts, evidence manifest | Separate CPU/media worker pools, process isolation, checkpoint by stage/segment |
| services/embedding | Python | evidence batches + model ID -> normalized vectors | Bounded batching, cache by fingerprint, memory admission; no mixed model dimensions |
| services/search | Python | scope + query -> ranked evidence and diagnostics | Stateless query layer, generation-pinned readers, deadlines and partial channel failure flags |
| services/indexer | Python | eligible evidence + generation base -> validated manifest | Single writer lease per shard, immutable segments, CAS retry on stale base |
| services/lexical | Rust | generation + scope + text -> ranked IDs | Tantivy readers pinned by generation; tokenizer versioned; exact corpus baseline |
| services/inference | Python | query + evidence -> claims, citations, stream | Runtime adapter, cancellation, quota; no external adapter unless explicit authorization |
| services/resource-agent | Go | node capacity and measured reservations -> offers/heartbeats | Local process limit and server resource requests; stale offers expire |
| services/research | Python | evidence/metadata -> comparisons and typed graph edges | Start in catalog-facing module, derive idempotently, provenance retained |

Start grouping worker + embedding and search + indexer; split only after contract tests. Rust lexical service is not required to implement BM25 from scratch. Each service exposes health/live, health/ready, metrics on internal interface; structured log includes trace_id, service, operation_id, error code (never source text). Propagate cancellation and deadlines; retries only for idempotent operations with jitter and total budget. Use generated clients and schema compatibility checks.

## Orchestration detail
Task descriptor: tenant_id, job_id, task_id, stage, input_refs, dependency_ids, priority, resource_estimate, attempt, fencing_token, deadline, pipeline_version. DAG validated acyclic on registration. Ready means all required parents succeeded. Durable states queued, leased, running, retry_wait, succeeded, failed, cancel_requested, cancelled, blocked. Parent failure blocks descendants; cancel prevents new claims and signals active worker. Worker lease uses database time and monotonic fencing token. Heartbeat renews conditional on token. Reaper expires and requeues within max attempts. Completion transaction checks current fence/state; unique task result key; outbox same transaction. Retry transient errors only; invalid format/model missing is explicit terminal or operator-actionable. Long media checkpoint segments independently, verify artifact hash before reuse. Poison messages quarantined with reason and controlled replay. Queue limits reject or defer new jobs before resource exhaustion. Weighted fair per-tenant scheduling with aging after baseline FIFO; interactive inference separate priority and resource pool.

## File processing contracts
Document parser returns canonical evidence manifest with page/region coordinates, extraction method, confidence and parser version. Media worker uses original presentation timestamps, not frame number/fps assumptions; transcript and keyframes share media timebase and offset normalization. File format support via registry and capability metadata. No shell interpolation or arbitrary code execution. External URL import isolated, allowlist policy, explicit consent and SSRF checks. Code parser reads text/symbols only, never executes imported code.
