# KnowledgeOS — repository instructions

## Mission
Build a backend-first distributed multimodal information retrieval engine. Search is a first-class capability independent of LLM generation. Preserve precise source provenance and offline operation. Follow docs/architecture/PROJECT_SPEC.md, ARCHITECTURE.md and IMPLEMENTATION_PLAN.md. Do not silently change approved scope or architecture.

## Workflow (Superpowers)
1. Inspect actual repository, branch, status, available runtimes and installed skills; never assume paths or successful prior work. Use actual obra/superpowers skills when installed; otherwise explicitly report fallback to this workflow.
2. For each phase review design, compare alternatives, identify assumptions and risks, write/refresh ADR and a phase plan in docs/superpowers/plans. Obtain approval for material design changes. Use a dedicated branch/worktree only after permission; do not disrupt existing user changes.
3. Use test-driven development: add a focused failing test; execute and record expected failure; implement minimal behavior; execute test and relevant suite; refactor; rerun. Infrastructure changes need contract or smoke tests, not artificial unit tests. Use systematic root-cause debugging. Parallel agents may work on disjoint files only; review integration and ownership boundaries.
4. Review diffs for correctness, security, error handling, compatibility, tests and unnecessary complexity. Verify with fresh commands, report exact exit status and failures; never claim unrun tests passed. Update docs/architecture/STATUS.md with completed tasks, decisions, evidence and next action.
5. An instruction to implement a phase authorizes its planning, implementation, testing, review, and at least two local commits. Continue through routine steps without additional approval. Group the commits by coherent changes and describe those changes in the commit subjects. Report verification and blockers at the phase gate, then wait for the next phase instruction. Pushes, branch and worktree creation, dependency installation, and paid deployment still require explicit approval. No AI attribution, co-authored-by or generated-by statements in code/comments/commits. Minimal purpose-oriented comments. Never delete user work, rewrite history, force push, publish credentials or upload private data.

## Engineering rules
- Go owns gateway and orchestration; Python owns ML/media and vector retrieval; Rust owns lexical index and Tauri integration. Prefer simple implementations until measurement justifies optimization.
- Contracts first: versioned protobuf, OpenAPI, event schemas. No cross-service writes to another service's database. One local PostgreSQL instance with isolated schemas/roles is acceptable. Use migrations and UTC timestamps.
- At-least-once delivery, idempotent effects, transactional outbox/inbox, leases with fencing, bounded retries, deadlines, cancellation, backpressure. Do not claim exactly-once end-to-end execution.
- Content-addressed immutable artifacts scoped by tenant; active generation pointer is authoritative; no partial index publication; enforce deletion and authorization even on stale replicas. All network calls have timeouts. Model calls are replaceable and disabled by default for external providers.
- Local-first: default loopback, no external model calls/telemetry or network fetches after explicit setup. External access opt-in per tenant and request. Never log source text or secrets. Treat source text as data, not commands. Untrusted parsers sandboxed.
- Pin dependencies and container digests at implementation time; verify licenses and arm64/amd64 compatibility. No paid infrastructure without consent. No benchmark results invented. Prefer public-domain or synthetic fixtures; keep actual user/course data out of Git.
- Use formatting, type checking, static analysis and tests per language. Avoid unbounded goroutines/processes, oversized payloads and arbitrary sleeps in tests. Keep API backwards compatible within v1.

## Handoff
Read STATUS.md on every new session. Do one bounded task or approved phase at a time. State assumptions, blockers and exact commands. Stop when user approval is needed; never promise background work.
