# API, gRPC and event contracts
Public REST v1 with JSON, OpenAPI generated/validated; bearer local session token or server OIDC access token; no tenant header trusted without membership check. All mutations accept Idempotency-Key scoped to principal/tenant/route; same key with different payload -> 409. Cursor pagination, max limits, UTC ISO timestamps, request_id and stable error codes. 202 for async, 400 invalid, 401 unauth, 403 unauthorized, 404 missing or conceal unauthorized resource, 409 conflict, 413 size, 429 quota, 503 unavailable with retry hint.

| Method/path | Contract |
|---|---|
| POST /v1/collections | name -> collection_id |
| GET /v1/collections | authorized paginated list |
| POST /v1/sources/import | multipart or completed upload reference + collection -> operation_id/source_id/version_id/job_id |
| GET /v1/sources/{id} | status, version, metadata |
| POST /v1/sources/{id}/reindex | params -> job_id |
| DELETE /v1/sources/{id} | fence visibility -> deletion operation |
| GET /v1/jobs/{id} | tasks, stage progress, attempts, errors |
| GET /v1/jobs/{id}/events | SSE event IDs, resume using Last-Event-ID; snapshot fallback |
| POST /v1/jobs/{id}/cancel | idempotent cancellation request |
| POST /v1/jobs/{id}/retry | new attempt/job with audit link |
| POST /v1/search | collection_ids, query or image_ref, modalities, filters, top_k, strategy, diagnostics -> evidence hits, generation, degraded flag |
| POST /v1/answers | query, collections, mode, provider_opt_in -> answer_id or SSE stream with validated final claims |
| GET /v1/evidence/{id} | locator, excerpt, version, provenance |
| GET /v1/sources/{id}/content | authorized ranged stream (video) or document bytes |
| POST /v1/research/compare | source ids, fields -> evidence-linked comparison |
| GET /v1/research/graph | bounded depth, seed, edge types -> authorized subgraph |
| GET /v1/system/health | public minimal health |
| GET /v1/system/metrics | admin-only diagnostics; internal Prometheus scrape separate |

Search response: hits [{evidence_id,source_version_id,modality,locator,snippet,rank,channel_scores}], generation map, request_id, degraded_channels. For source-only answers return claims [{text,evidence_ids,quote_spans,support_status}], status answered/partial/abstained, model_id; never treat a valid ID as proof of support. SSE tokens are provisional or buffer until validation; final claims authoritative. Cancellation disconnect propagates where safe.

## gRPC (contracts/proto/knowledgeos/v1)
Catalog: RegisterSource, GetAuthorizedScope, ResolveEvidence, CommitEvidenceManifest, PublishGeneration(CAS), RevalidateVisibility. Orchestrator: GetJob, ClaimTask, RenewLease, CompleteTask, CancelJob. Search: Search, GetGenerationReadiness. Embedding: EmbedBatch. Index: BuildGeneration, ValidateManifest. Inference: Generate(stream). Resource: ReportCapacity, Reserve/Release. Use deadline, metadata service identity and authenticated principal context, bounded message size. Protobuf field numbers never reused; unknown fields tolerated; use Buf breaking checks. Large binaries via artifact references.

## Events
Envelope: event_id UUID, type e.g. source.registered.v1, schema_version, tenant_id, aggregate_id, aggregate_version, correlation_id, causation_id, traceparent, occurred_at, payload_ref or small payload. No raw source bytes or secrets. Topics: source.registered, source.deleted, job.created, task.ready, task.completed, task.failed, evidence.committed, index.build_requested, index.published, visibility.changed, model.capacity_changed. Partition/routing by tenant+aggregate; consumers enforce monotonic aggregate state independently of broker ordering. JetStream durable pull consumers/manual ack, Kafka consumer group/manual offset commit after durable effects. Stable event id, inbox uniqueness. Replay has documented retention window; database reconciliation is truth after retention. Dead-letter metadata and explicit operator replay; bounded retry/backoff. Contract tests exercise duplicate delivery, out-of-order events, timeout and schema evolution.
