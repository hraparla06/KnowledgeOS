# Verification strategy

Unit: Go table tests and race detector for scheduler/state/ACL, Python pytest + Hypothesis for locators/fingerprints/fusion/DAG invariants, Rust cargo test for tokenizer/index reader and Tauri integration. Contract: generated gRPC roundtrip across Go/Python/Rust, OpenAPI schemas, event version compatibility, object store adapter parity. Integration: Compose with real PostgreSQL/NATS, actual parsers on tiny licensed fixtures; fake deterministic model for CI, optional real-model smoke suite. E2E: import -> job -> evidence -> search -> citation -> replace -> delete, both CLI and browser. Avoid external services in default tests. Use deterministic clocks, explicit barriers and fixture seeds rather than sleeps.

| Test ID | Scenario | Required assertion |
|---|---|---|
| T01 | duplicate registration / import | one logical source operation for same idempotency key; no duplicate evidence |
| T02 | crash after outbox commit before publish | relay eventually emits; duplicate publication harmless |
| T03 | crash after worker effect before ack | replay no duplicate committed result |
| T04 | expired worker lease then late completion | stale fence rejected, newest attempt wins |
| T05 | dependency failure, cancel, retry | no child starts before parent success; no new claims after cancel; terminal states consistent |
| T06 | crash before/after index CAS, disk full | old or new complete generation only, never partial; reconcile orphaned artifacts |
| T07 | concurrent readers / compaction | pinned generation remains usable until release; no stale version leakage |
| T08 | delete/revoke during query or SSE | no newly returned unauthorized evidence after revalidation; cache epoch invalidated |
| T09 | tenant A requests B ID/search/crop | denied including artifact paths, logs, cache and graph edges |
| T10 | PDF scans/rotation, malformed files, media offsets | correct locators on labeled fixtures; clean bounded errors |
| T11 | keyframe-only and transcript-only questions | expected evidence recall compared against baselines |
| T12 | missing evidence / adversarial document text | abstention, no tool use/network, invalid citation rejected |
| T13 | broker restart, redelivery, out-of-order events | eventual reconciliation, no loss of acknowledged committed work |
| T14 | memory pressure, queue flood, slow client | bounded admission, cancellation and observable errors |
| T15 | offline runtime with egress blocked | import/search/local answer works after setup; no outgoing data |
| T16 | backup restore | metadata/artifacts consistent, rebuild derived indexes; deleted data policy enforced |
| T17 | Kafka vs NATS adapter parity | same idempotency and failure invariants |
| T18 | cross-language contract changes | breaking schema changes blocked by CI |

Test matrix: unit on every change; integration and migration up/down or forward compatibility on PR; recovery and offline nightly/manual; real-model and benchmark suite on tagged hardware. Add fuzz tests for untrusted input and property tests for rank fusion monotonicity, DAG acyclicity, artifact reuse and normalized coordinates. Record test command, exit code, environment, elapsed time, failures. Example future commands after scaffolding: go test ./... -race; uv run pytest; cargo test --workspace; docker compose config; make integration; make recovery; make offline-test. Do not report them as executed until actual results exist.

Release gate: no known high-severity security/correctness defects; all mandatory tests green; limitations documented; reproducible demo and backup/restore exercise. This is production-oriented engineering, not certification or uptime guarantee.
