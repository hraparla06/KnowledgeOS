# Data model and persistence
Use UUIDs or stable opaque IDs, UTC timestamps, explicit tenant scope and immutable version IDs. PostgreSQL migrations per owner. Composite tenant foreign keys prevent accidental cross-tenant relationships. Row-level security defense in depth for tenant-owned tables; runtime role not superuser/table owner, test FORCE RLS where appropriate. Service roles restricted by schema. Do not trust tenant_id supplied by caller without identity validation.

| Owner | Table | Key fields / constraints |
|---|---|---|
| catalog | tenants, users, memberships | tenant_id, principal_id, role; unique membership |
| catalog | collections, collection_acl | tenant_id, collection_id, principal/role, permissions |
| catalog | sources | tenant_id, source_id, collection_id, state, current_version_id |
| catalog | source_versions | version_id, source_id, content_hash, object_ref, mime, parser_version, status; immutable bytes |
| catalog | artifacts | tenant_id, artifact_id, sha256, size, object_key, stage_fingerprint, retention_state |
| catalog | artifact_dependencies | artifact_id, input_artifact_id, stage/version; unique edge |
| catalog | evidence | tenant_id, evidence_id, version_id, modality, text, locator_json, artifact_id, extraction_version, parent_id |
| catalog | evidence_links | left_id, right_id, relation_type, confidence, provenance_id; typed edge |
| catalog | index_generations | tenant_id, collection_id, generation_id, parent_generation, manifest_ref, checksum, state |
| catalog | collection_visibility | tenant_id, collection_id, generation_id, epoch; CAS on epoch |
| orchestrator | jobs | job_id, tenant_id, source_version_id, status, requested_at, cancellation_epoch |
| orchestrator | tasks | task_id, job_id, stage, fingerprint, state, attempt, fence, lease_until, next_run_at, result_ref |
| orchestrator | task_dependencies | task_id, parent_task_id; DAG checked before insert |
| indexer | embedding_records | evidence_id, tenant_id, model_id, dimension, normalization, vector_ref, fingerprint |
| inference | answers, citations | answer_id, evidence_id, claim_index, quote_span, locator_version, support_status |
| research | papers, graph_edges | normalized DOI/title, typed edge, evidence_id, confidence |
| each owner | outbox, inbox | event_id unique, aggregate/version, payload, state, retry_at; inbox unique consumer+event_id |

Indexes: tasks(state,next_run_at,priority), tasks(lease_until), evidence(tenant_id,version_id), source_versions(source_id,status), ACL(principal_id,collection_id), outbox(state,retry_at). Bound text size, paginate keyset style and validate locator union. Use explicit schema versions for artifacts and serialized manifests.

## Evidence locator
PDF: page_index (zero-based), page_label, normalized bbox [x0,y0,x1,y1] in defined upright top-left coordinate system, original page rotation and transform. Video: start_ms inclusive, end_ms exclusive, timebase, optional bbox/frame artifact. Audio: interval. Image: bbox. Code: path within imported snapshot, line_start/line_end inclusive, symbol. Web: snapshot hash and DOM anchor/text span. Text: Unicode codepoint offsets in immutable extracted text plus source reference. Preserve extraction and OCR confidence; distinguish model-generated captions from original source text. Citation resolver returns original source version, signed/authorized stream or page crop, locator and exact quote where applicable.

## Artifact keys and reuse
Object key tenant_id/sha256/<digest>; no cross-tenant dedup in initial release. Stage fingerprint = SHA256(canonical serialization of ordered input hashes, stage name, implementation version, model digest, params, schema version). Separate source identity from shared object identity. Reuse only if dependencies and checksum validate. Source update creates new version, reuses matching stage outputs with fresh locator mapping. Changed embedding model invalidates only downstream vector index. Page reuse requires matching rendered/text/layout inputs; changed page order changes locator mapping. Write temp+fsync+atomic rename on local filesystem (same filesystem, fsync parent); object store PUT immutable key + verify size/hash before commit; reconciliation handles orphaned blobs.

## Index manifest
Manifest includes tenant/collection, generation/base, eligible source versions, vector model/dimension, lexical tokenizer version, shard/segment object keys, per-file SHA256, evidence ID mapping checksum, count, schema version. Build immutable staging, verify all files and expected evidence mappings, publish via catalog compare-and-swap of expected generation/visibility epoch, mark old generation retired. Reader leases or conservative grace plus active reference tracking for GC. On deletion immediately fence visibility, then asynchronously rebuild/compact and remove artifacts only when no authorized refs remain and retention expires. Backups retain deleted data until documented expiry; no claims of secure erasure from SSDs.
