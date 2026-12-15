# Phase 0 status

## 0.1 Repository and environment inventory complete

- `git status --short --branch` and `git remote -v` confirmed the original clean main checkout and expected origin. A temporary write probe succeeded and was removed.
- `system_profiler SPHardwareDataType`, `uname -m`, `df -h .` and language version probes established the host baseline. `docker info` returned socket permission denied. See [environment](adr/0000-environment.md).
- Original Superpowers v7.1.0 files are readable. Architecture documents were reconstructed from the attached master plan because the standalone archive transfer failed DNS resolution. Filenames follow the master plan's section boundaries.
- Next package: compatibility checks and test-first environment validation.

## 0.2 Environment checker complete, dependency spikes pending

- `python3 -B -m unittest discover -s tests/foundation` failed before the checker existed and passed three cases after implementation.
- `./scripts/check-env.sh` exited 1 on this host and reported missing `rustc` and `cargo`. It checks host tools and the Compose CLI. Engine access is verified separately.
- Dependency imports, native media runtimes, platform compatibility, and license review are tracked in [compatibility checks](../../experiments/compatibility/README.md).

## 0.3 Foundation scaffold added, runtime gates pending

- `cd services/gateway && go test ./...` failed before implementation with `undefined: NewHandler`. `make test-go` passed both gateway health tests after implementation.
- `cd services/worker && python3 -m unittest discover -s tests` initially failed to import the worker. `make test-python` passed the three environment tests and one worker test.
- `python3 -m unittest discover -s tests/contracts` initially failed because the schema did not exist. `make test-contracts` passed Python binding generation and syntax validation. This checks generated source, not a live RPC. Go stub generation and Buf lint remain pending.
- `make test-rust` reached the recipe and failed because `cargo` was missing (shell exit 127). The Rust smoke test has neither a verified red run nor a verified green run.
- `POSTGRES_PASSWORD=phase0-config-only make compose-config` exited 0. `docker info --format '{{.ServerVersion}}'` returned socket permission denied. No images were pulled and no services were started.

## 0.4 Architecture decisions and CI scaffolding

- Added ADRs 0001–0011. Stack compatibility uses 0011 to avoid the architecture ADR collision. Component choices pending probes remain proposed.
- Added GitHub Actions checks and a Phase 1 plan for review. Hosted CI and Rust verification remain pending. The three local language packages introduce no third-party application dependencies and image tags are provisional.
- Phase 0 remains open for Rust and Go contract tooling, candidate dependency and license checks, and Docker engine verification. Phase 1 implementation has not started.

### Review and final verification

- Independent review found two issues. The health RPC messages now follow the configured Buf naming convention (`CheckRequest`, `CheckResponse`). Buf lint is pending. The PostgreSQL health check now uses TCP so it targets the final listener. The focused Compose configuration regression failed before the change and passed afterward.
- The aggregate command `POSTGRES_PASSWORD=phase0-config-only make -k test test-compose compose-config` exited 2 because Cargo is unavailable. Go, Python, contract generation, Compose configuration, and the Compose regression passed independently within that run. `go vet ./...` in the gateway module exited 0.

### Docker Desktop runtime smoke

- From the Mac terminal, `docker info` reported Docker Desktop server 29.10.1 on Linux aarch64. The Codex session still received socket permission denied.
- With a temporary PostgreSQL password and `KNOWLEDGEOS_PORT=18080`, `docker compose -p knowledgeos-phase0-smoke up -d --build --wait --wait-timeout 120` succeeded. PostgreSQL 17 Alpine and NATS 2.11 Alpine pulled successfully, and the Go gateway image built.
- `docker compose -p knowledgeos-phase0-smoke ps` reported all three services healthy. `curl -fsS http://127.0.0.1:18080/healthz` returned `{"status":"ok"}`. This closes the local Compose startup check on Linux arm64. Image digest pinning and amd64 verification are still open.

### Approved toolchain setup

The user approved installing Phase 0 dependencies. HTTPS reachability checks from Codex to `static.rust-lang.org`, `proxy.golang.org`, and `pypi.org` each failed DNS resolution (curl exit 6). Docker Desktop is reachable in the user's terminal, but the Codex session still gets socket permission denied. No host dependencies were installed in this attempt. Rust tests, Go bindings, and the remaining compatibility checks are pending.

### Host toolchain verification after installation

- User terminal output confirmed Homebrew installation and removal of the smoke containers and network. The volumes were retained.
- Rust 1.100.1, Buf 1.76.0, FFmpeg 9.1, and protoc 3.20.3 were observed from Codex. `POSTGRES_PASSWORD=phase0-config-only make -k test test-compose compose-config` exited 0, including the Rust health test. Cargo created the lexical component lockfile.
- `buf lint` and `buf build` both passed from `contracts/` with `BUF_CACHE_DIR` directed to a writable temporary directory. The default cache was denied by this session.
- `ffmpeg -hide_banner -loglevel error -f lavfi -i 'sine=duration=0.1' -f null -` exited 0.
- `protoc-gen-go` and `protoc-gen-go-grpc` remain absent. A fresh request to the Go module proxy failed DNS resolution (curl exit 6). Go stub generation, a live gRPC probe, candidate library spikes, and image digest verification remain open.

### Go protobuf generation

- Verified `protoc-gen-go v1.36.11` and `protoc-gen-go-grpc 1.5.1` using the Go bin directory on PATH.
- `protoc -I contracts/proto --go_out="$out" --go_opt=paths=source_relative --go-grpc_out="$out" --go-grpc_opt=paths=source_relative knowledgeos/v1/health.proto` exited 0 and generated both `health.pb.go` and `health_grpc.pb.go` in a temporary directory.
- The generated gRPC stub requires `grpc.SupportPackageIsVersion9`. The generator installation cached gRPC v1.5.1, which is too old to compile those stubs. A compatible runtime and live RPC are still required. Python FAISS and PDFium bindings remain absent.

### Live Go gRPC probe

- Generated Go bindings were built with gRPC v1.75.1 and protobuf v1.36.11 using the user's cached modules. `GOPROXY=off go test -count=1 -v ./...` exited 0 in the temporary module. `TestHealthRPC` round-tripped through the generated client and server over a gRPC in-memory transport with a three-second deadline and returned `STATUS_SERVING`.
- Added a standalone FAISS and PDFium compatibility probe using an exact nearest-neighbor fixture and a synthetic single-page PDF. Dependency installation and runtime verification of that probe are pending.

### Python candidates and image pins

- The user's macOS arm64 terminal installed FAISS 1.16.1 and pypdfium2 5.15.2 as binary wheels in a temporary virtual environment. `python_probe.py` passed both the expected nearest-neighbor ranking and synthetic PDF text extraction.
- The supplied `docker buildx imagetools inspect` output lists Linux amd64 and arm64 for PostgreSQL, NATS, Go and Alpine. Compose and the gateway Dockerfile now pin the four verified image index digests. The pinned configuration and the foundation suite pass. The earlier live startup was run before adding digest pins. No amd64 runtime test has been run.
- Remaining compatibility work includes the Tantivy ranking and reopen probe and exact binary/container selection and license notices for future distribution.

### Tantivy compatibility probe

- Added an isolated probe pinned to Tantivy 0.22.1. It creates and commits a synthetic index, reopens it, and checks an exact two-hit BM25 order. The lexical service dependency list is unchanged while the candidate is under evaluation.
- `cargo fmt --manifest-path experiments/compatibility/tantivy/Cargo.toml` succeeded. The offline run failed because the crate is not cached. Docker engine access from this session also remains denied. The probe and pinned Compose startup still need terminal runtime evidence.

### Phase 0 gate verification

- The user's terminal ran `cargo run --manifest-path experiments/compatibility/tantivy/Cargo.toml -- "$index_directory"` successfully. Tantivy 0.22.1 reopened the persisted index and returned the expected BM25 ordering. The experiment pins its transitive dependencies in Cargo.lock.
- The pinned Compose stack built and started on Docker Desktop Linux arm64. All three services reported healthy and the gateway returned `{"status":"ok"}`. The smoke containers and network were removed afterward. Docker volume data was retained.
- Phase 0 foundation verification is complete. The CPU path is the baseline. Native model acceleration, redistribution review for future artifacts, Linux amd64 runtime verification, and hosted CI remain open for their respective implementation or release work. Both container architectures were verified at manifest level.
- The final local foundation suite and Compose config checks passed. The initial staging command failed because the sandbox denied creation of `.git/index.lock`. Neither of the two local commits was made by this session.

## Phase 1 — PDF vertical slice in progress

- Added versioned catalog, job-status and search protobuf contracts. The descriptor test first failed because the contracts were absent. The contract tests, Buf lint/build, and Go message/stub generation passed after implementation.
- Added a PDFium worker extraction component with page and byte budgets, normalized page-level bounding boxes, deterministic checksummed manifests, and an explicit list of pages requiring OCR. The three focused tests initially failed on the missing module. All four worker tests passed in the existing PDFium virtual environment. The system-Python run skips the three PDFium-dependent tests.
- Added a lexical reference ranker. Two tests initially failed on the missing module, then passed. They cover tenant scope, selected collections, staged generations and result ordering. This ranker takes a catalog-authorized generation map and does not publish generations itself.
- Added the catalog registration migration and SQL assertions for replay, tenant separation, new versions, and transactional outbox cardinality. Shell syntax validation passed. `./scripts/test-catalog-postgres.sh` could not reach the Docker socket in Codex and the SQL remains unverified.
- `POSTGRES_PASSWORD=phase1-config-only make test test-compose compose-config` and `git diff --check` passed. Pending work includes gateway/OpenAPI/CLI wiring, durable orchestration and publication, OCR execution, and the end-to-end Compose import/search test. The two phase commits remain pending.

### Catalog verified and job persistence added

- The user's `./scripts/test-catalog-postgres.sh` run applied the catalog migration and completed the registration assertions through `DO` and `ROLLBACK`. This verifies duplicate imports, source revision IDs, tenant separation, idempotency conflicts, and outbox event count on PostgreSQL.
- Added orchestrator-owned inbox and job tables with transactional registration, duplicate-event suppression, expiring claims, and attempt-checked result acceptance. Extended the disposable PostgreSQL harness with job assertions. `sh -n scripts/test-catalog-postgres.sh` and `git diff --check` passed. The newly added SQL has not run because Codex lacks Docker socket access.
- The event publisher/consumer, worker dispatch and publication wiring, and end-to-end gateway and CLI checks remain pending. Two local commits are planned after Phase 1 verification.

### Job persistence verified and PDF task entry point added

- The user's second PostgreSQL smoke run applied both migrations and completed both assertion blocks through `DO` and `ROLLBACK`. The newly added suite verifies duplicate event suppression, lease exclusivity, stale-attempt rejection, and completion replay rejection.
- Added a local staged-PDF task entry point. It bounds the input read, verifies the input digest, extracts the evidence manifest, and publishes its bytes atomically at a content-addressed filename. A repeated task verifies the existing manifest before reusing it.
- The two focused task tests were red on the missing module and green after implementation. All six worker tests passed in the existing PDFium environment. The task stores evidence artifacts only. Publication to a searchable generation, broker delivery, OCR execution, and the gateway/CLI wiring remain open.

### Publication scaffold

- Added a catalog-owned active generation pointer with compare-and-swap publication, tenant/collection checks, and replay handling. The current schema models a single PDF manifest per generation. Multi-source generation membership and worker-to-publication wiring remain open.
- Added SQL assertions for initial publication, a stale publisher, cross-tenant publication, and replay. Shell syntax and whitespace checks passed. The PostgreSQL harness stopped before running SQL because Codex was denied access to the Docker socket.
- Updated repository instructions to require at least two local commits per stage and continuous work within an authorized stage.

### Registration relay and HTTP contract

- Added a bounded Go outbox relay. It acknowledges the catalog event only after delivery succeeds and surfaces failures so a replay can use the durable inbox. Catalog and orchestrator SQL adapters accept separate database handles. A runnable broker publisher/consumer is still pending.
- Three focused relay tests initially failed on the missing implementation. `make test-go`, orchestrator `go vet ./...`, and `git diff --check` passed after implementation.
- Added the PDF slice OpenAPI contract for import, job status and scoped search. Ruby YAML parsing and the three-path check passed. HTTP handlers and end-to-end runtime wiring remain pending.

### PDF gateway handlers

- Added bearer-authenticated import, job and search handlers with bounded inputs, request deadlines, and stable error mappings. The application binary remains on the health-only handler until a backend is wired.
- The import and authenticated search tests initially failed to compile because the handler package was missing. `make test-go` passed both gateway and orchestrator suites after implementation. `git diff --check` passed.
- The normal service entry points still need a PostgreSQL driver and runnable broker/worker wiring. Cargo, Go and Python foundation tooling is present, but local Docker access remains denied.

### Runnable gateway and broker/worker wiring

- With dependency approval, added pgx v5.7.6 and nats.go v1.45.0 with module checksums. Moving both Go caches and GOPATH into writable locations resolved sandbox write errors during module installation without changing checksum verification.
- A configured gateway now opens separate catalog and job SQL connections, stages checksum-addressed PDFs, exposes job status, and reads verified manifests for the current collection generation. The existing health-only startup is retained when no catalog DSN is supplied. The artifact test verifies repeat staging and rejects corrupted existing content.
- The orchestrator executable creates a persistent JetStream registration stream and durable consumer. It acknowledges a catalog outbox record after broker confirmation and acknowledges the broker message after the durable inbox call. The optional local worker poller claims a job, runs the Python PDF task with a deadline, and accepts the resulting digest only under the current lease.
- `POSTGRES_PASSWORD=phase1-config-only make test test-compose compose-config`, `go vet ./...` in both Go modules, and `git diff --check` passed. The base Python run skipped five PDFium-dependent tests, which previously passed in the dedicated environment. The new gateway and orchestrator processes have compiled but have not run together against PostgreSQL and NATS.
- Pending: automatic publication/reconciliation, multi-source generation membership, isolated OCR execution and its runtime dependency, Compose wiring, and the end-to-end smoke test. The two commits remain pending.

### Automatic publication checkpoint

- The first Phase 1 commit (`eef47dc`) was pushed to `origin/main` from the user terminal.
- The worker poller now reconciles accepted jobs into the catalog. It checks manifest size and SHA-256 before publication, then checkpoints a successful catalog response in the orchestrator database. A retry against the same active generation can reuse the catalog publication.
- `make test-go` and `git diff --check` passed. The checkpoint migration and live reconciler still require PostgreSQL runtime verification. Multi-source publication, OCR, and the end-to-end smoke test remain open.

### Multi-source PDF generations

- Catalog publication now snapshots all members of the prior active generation and replaces only the updated source. Search reads the active snapshot's members. A replay of an already published source version and manifest returns its original generation without moving the active pointer.
- Added PostgreSQL assertions for multiple sources, source replacement, immutable prior snapshots, and replay after a newer publication. The Go suite, shell syntax check, and `git diff --check` passed. Docker denied socket access before the SQL ran, so the migration remains pending live verification.

### PDF stack runtime wiring

- Added the opt-in `compose.pdf.yaml` overlay, an idempotent transactional migration runner, and a shared artifact volume. The API remains loopback-bound. The local stack uses one PostgreSQL account for both schema connections.
- Added bounded grayscale rendering and Tesseract OCR for pages without native text. The OCR parser test verifies normalized coordinates. All seven worker tests passed in the PDFium environment. The Tesseract executable is provisioned by the worker image, and live OCR has not been exercised here.
- Added `scripts/test-pdf-stack.sh`. It imports two synthetic PDFs through the authenticated gateway, polls until both have searchable page locators, and stops its uniquely named stack. Shell syntax, Compose config, and whitespace checks passed. Docker denied socket access before the runtime check could start. SQL and complete pipeline verification remain pending.

### Live PostgreSQL and native PDF search verified

- The supplied Mac terminal run passed the catalog and orchestrator SQL assertions, including multi-source generation membership. The Compose migration, gateway and orchestrator started successfully. Both imported native-text PDFs returned searchable page evidence, and stack teardown completed.
- Expanded the smoke test with an image-only PDF. The fixture was independently verified with PDFium to contain no extractable text and route to OCR. Shell syntax and whitespace checks passed. The expanded end-to-end run needs Docker socket access from the Mac terminal to verify actual Tesseract output and search.

### Live OCR and Phase 1 verification

- The expanded Mac terminal smoke test passed. Two native PDFs and one image-only PDF returned searchable page evidence through the authenticated gateway. The image-only fixture exercises Tesseract. The Compose stack shut down successfully.
- Added `scripts/knowledgeos` for the same import, job status, and search routes exercised by the PDF stack. Shell syntax and CLI help passed. The wrapper commands themselves were not exercised against the live stack.

## Phase 2 — durable orchestration

- Added a persisted retry budget and terminal failure when the final lease expires. Database cancellation fences late completion. Explicit retry preserves the monotonic attempt counter and allocates a fresh budget only for failed jobs.
- Added PostgreSQL assertions for lease exhaustion, cross-tenant cancellation, late completion, and fencing-token monotonicity. The Docker-backed assertions are pending because this session cannot open the Docker socket.
- Remaining: expose job controls, dependency-aware stages, reusable artifacts, durable progress delivery, and crash/restart verification. Keep implementation and verification in at least two local commits.
- Added authenticated cancel and retry routes and CLI commands. The focused gateway test reproduced the missing routes before implementation. `make test-go test-contracts`, CLI syntax/help, and `git diff --check` passed. Live PostgreSQL-backed route verification remains pending.
- Added optional tenant-scoped extraction reuse keyed by source checksum and an explicit extractor profile. References are written atomically and reused only when the manifest hash is valid. Bump the Compose profile when extraction behavior or OCR package inputs change. The focused test failed on missing code, then the Go and contract suites passed. The recovery SQL also asserts that a stale attempt cannot complete after reassignment.
- Added a transactional job event log and an authenticated SSE route that resumes from `Last-Event-ID`. Streams use the gateway's bounded request window, allowing clients to reconnect. Added SQL lifecycle assertions and a gateway test for invalid cursors.
- The PDF stack smoke test now has a restart mode that stops the orchestrator before import, restarts NATS, and verifies that the pending imports become searchable when the orchestrator returns. Go, contract, shell syntax, and whitespace checks passed. Docker rejected socket access before SQL execution in this session.

### Phase 2 live verification

- The supplied Mac terminal run passed the PostgreSQL migration and assertion harness, including retries, cancellation, fencing and durable job history. The restart smoke passed for two native PDFs and one scanned PDF imported while the orchestrator was stopped, then picked up after NATS restarted. This verifies unpublished outbox recovery. It does not exercise a crash after a worker writes its manifest.
- The smoke script now also checks replay of published job events using the HTTP cursor. That additional assertion has not run against Docker yet.

- Added opt-in worker crash coverage to the PDF smoke harness. A test-only worker wrapper pauses after writing its first manifest. The harness kills the orchestrator, expires the abandoned claim in the disposable database, restarts the process, and checks that attempt two publishes successfully. Shell syntax and whitespace checks passed. This drill and SSE replay still need a live Docker run.
- The combined Mac terminal restart and worker-crash drill passed. It recovered the abandoned extraction on attempt two, published all three PDFs, and replayed job events from an HTTP cursor. General DAG scheduling and the full Phase 2 gate remain open.
- Added durable extract and publish stages for PDF jobs. The publication poller queries the dependency readiness view, so it can only publish after extraction succeeds. Added SQL assertions for readiness before, during and after extraction and publication. Go and contract suites passed. Live SQL and Compose verification remain blocked in Codex by Docker permissions. The executable pipeline currently supports a fixed PDF dependency graph.
- The Mac terminal run passed the PDF stage-dependency assertions and the combined NATS restart, worker crash, OCR, search, and event replay smoke test with the new migration. The fixed PDF dependency path is verified. Arbitrary production DAG submission remains outside what this run verified.

- Added a PostgreSQL-backed DAG scheduler callable from Go. Registration validates the graph and persists it transactionally. Claims wait for every parent, and completion is fenced by a monotonic attempt counter and a live lease. Cancellation prevents new claims and invalidates running ones. The existing PDF runtime still uses its verified fixed pipeline. The general scheduler has no public submission route.
- Added a PostgreSQL regression for parent ordering, lease recovery, stale completion, and cancellation. Go and contract tests passed. The SQL harness remains unverified here because Docker denied socket access.
- The Mac terminal PostgreSQL run applied the general workflow scheduler migration and passed assertions for parent ordering, lease reclaim, stale completion, and cancellation. The generic scheduler is verified at the database boundary. The PDF crash drill previously verified the fixed pipeline; production submission and execution of arbitrary workflows were not exercised by that drill.
- The Mac terminal run with `KNOWLEDGEOS_TEST_GO_WORKFLOW=1` passed the PostgreSQL harness and `TestPostgresWorkflowExecution`. The Go scheduler registered a graph, issued distinct concurrent claims, retried a failed stage with a new fence, and executed publication only after both parents succeeded.
- Extraction reuse and fresh worker results now check that the verified manifest names the expected source checksum. A regression test covers a valid manifest referenced by the wrong cache key. Go and contract tests passed. Future phases use exactly two commits per phase.
- Publication now also checks the manifest's source digest against the catalog version before opening a search generation. The foundation suite, Compose config, and the seven PDF worker tests with PDFium passed. Updated code still needs the live crash/restart run. Docker socket access remains denied to Codex.
- The Mac terminal run with restart and worker-crash modes passed after source checksum binding was added. Native PDFs and OCR evidence were searchable after recovery, and job events replayed successfully. This verifies the local PDF path and PostgreSQL scheduler coverage. S3-backed artifacts and operator dead-letter replay remain open.

### Python data-plane migration

- ADR 0012 and the revised remaining roadmap establish the service boundaries, cutover order, and local acceptance gates. The original product scope and phase numbering are retained.
- Defined the initial artifact v1 contract. The new Go regression reproduced acceptance of a versionless manifest before the fix. Worker acceptance, cache reuse and publication now reject missing or unsupported manifest versions. Existing Python output already emits version 1, so no on-disk format migration is required.
- `make test-go test-contracts` and `git diff --check` passed. Docker denied socket access, so the live PDF regression has not run on this checkout. Portable artifact references and filesystem/S3 adapter parity remain the next implementation slice.
- Added portable artifact v1 reference types in Go and Python and Python filesystem and conditional-write S3 adapters. The filesystem tests initially failed on the missing module and now cover tenant rejection, missing objects, checksum corruption, concurrent duplicate puts, and a simulated disk-write failure followed by retry. All nine Python worker tests passed with PDFium, and the Go and contract suites passed.
- The new adapters are separate from the live PDF path to preserve existing artifact locations and manifest bytes during migration. S3 service integration, Go/Python shared fixture parity, and live crash verification of the new storage path remain open. Docker socket access is still denied from Codex.
- The supplied Mac run passed the existing PDF restart and worker-crash smoke after manifest version validation. Native and scanned PDF evidence remained searchable. This run exercised the existing volume path.
- Go and Python now consume the same portable reference fixture and assert the same scoped object key. `make test-go test-contracts`, the three focused Python artifact tests, and `git diff --check` passed. Live S3 and portable adapter cutover remain open.
- Added an opt-in live S3 contract test and disposable MinIO runner, `./scripts/test-artifact-s3.sh`. It exercises missing objects, rejected partial input, tenant boundaries, concurrent duplicate publication, and corruption. Shell syntax and local filesystem artifact tests passed. Docker socket access is still denied, so the new live S3 test was skipped in Codex and the image build/runtime has not been verified here.
- The Mac S3 run stopped before assertions: Quay returned HTTP 401 resolving the MinIO image. The runner now defaults to the Docker Hub repository for the same release tag and accepts a local image override via `KNOWLEDGEOS_TEST_S3_IMAGE`. Shell syntax and whitespace checks passed. The replacement image pull and live S3 assertions remain unverified.
- Docker Hub also rejected the MinIO pull. The S3 contract runner now starts pinned Moto and boto3 on loopback in a temporary virtual environment. The emulator run exited 0 and passed missing-object, tenant, concurrent duplicate-write, and corruption checks. This verifies the adapter against emulated S3 over HTTP. A real S3-compatible server run and portable-path cutover remain open.
- Added an opt-in portable filesystem write for PDF manifests. It runs before legacy publication and retains the existing manifest bytes and result filename. The new test failed before the worker accepted the adapter, then passed. The PDFium worker suite passed 11 tests and skipped the separately configured S3 test. Compose overlay validation and smoke script syntax passed.
- The crash smoke optionally checks that all three manifests have matching portable copies. Run with `KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT=/artifacts/portable KNOWLEDGEOS_PDF_CACHE_PROFILE= KNOWLEDGEOS_TEST_RESTART=1 KNOWLEDGEOS_TEST_CRASH=1 ./scripts/test-pdf-stack.sh`. The empty cache profile forces worker execution for the drill. Live evidence for this opt-in route is pending.
- The Mac Compose run with portable filesystem writes enabled, extraction caching disabled, and both restart and crash modes enabled passed. The smoke script verified searchable page evidence for two native PDFs and one scanned PDF after recovery, and matching checksum-verified portable copies of all three manifests. The existing volume-backed reader remained in use. Real S3-compatible server validation and portable read cutover remain open.
- The gateway now reads the portable filesystem path when opted in. Missing or corrupt portable manifests fail the query instead of being masked by a legacy copy. The default legacy path remains available. The regression first failed on the missing read interface, then passed. Go, contract, Compose config, and whitespace checks passed. Live Docker remains blocked in Codex. The next portable crash smoke exercises gateway reads as well as worker writes.
- The supplied Mac smoke passed with gateway portable reads enabled. The orchestrator now also verifies the portable manifest before accepting a worker result and again before publishing it. Cache hits are rechecked against portable storage when enabled. Go and contract tests passed. This latest orchestrator change was made after the supplied Docker run.
- The Mac Compose run passed after the orchestrator began verifying portable filesystem manifests before acceptance and publication. The crash and NATS restart drill returned searchable native and scanned PDF evidence, and the smoke assertions confirmed matching portable manifests.
- The S3 runner now accepts an existing loopback endpoint and local credentials, reusing the same contract assertions without starting Moto. Shell syntax and whitespace checks passed. The real-server branch has not been run.
- The Mac terminal run passed `test_verified_publication` against real RustFS 1.0.0-beta.9 using image digest `sha256:f75d0bca6ca322c4e59f7125f73dd9ab709b22f71396a42c95bce7f74c99e53b`. The test exercised missing objects, tenant checks, rejection of mismatched bytes, concurrent duplicate writes, and corruption detection. The reported 0.209 seconds is test runtime, not a benchmark. The PDF runtime has been smoke-tested on portable filesystem storage. S3 adapter contract behavior is verified separately; an S3-backed PDF runtime path has not been integrated or verified.
- Added the Python PDF task's opt-in S3 write configuration with an explicit endpoint and bucket, bounded client deadlines, and an optional boto3 dependency. The existing local manifest is exposed only after the configured portable write succeeds. Twelve worker tests passed with PDFium, with the live S3 test skipped in this run. Go publication and gateway reads still use filesystem manifests. The S3-backed Compose runtime and crash verification remain open.
- Extended the S3 runner to install the PDF worker's pinned PDFium dependency and test a synthetic PDF through the configured S3 write adapter. The test compares the downloaded bytes to the local v1 manifest and repeats extraction to exercise idempotency. The local Moto HTTP run exited 0 with both S3 tests passing in 2.613s. The earlier RustFS run covered the adapter contract alone. The expanded RustFS run and S3-backed reads in the Go runtime remain open.
- The expanded Mac RustFS 1.0.0-beta.9 run passed both S3 tests in 0.812 seconds. The PDF worker uploaded the same v1 manifest bytes it wrote locally and repeated the write idempotently. This verifies the worker write path against a real server. The orchestrator and gateway still read filesystem manifests, so full S3-backed PDF execution and crash recovery remain open.
- When S3 is configured for the worker process, the orchestrator now requires verified S3 read-back before accepting or publishing a manifest. It still verifies the local manifest against its catalog source and uses the local size for the portable reference. Go and contract tests passed. Both S3 tests passed against Moto, including verification of a valid result and rejection after corruption. Compose deployment of S3 mode, gateway S3 reads and live restart verification remain open.
- Added an opt-in Compose S3 overlay that installs the pinned Python S3 client in the orchestrator image and configures an explicit endpoint and bucket. The PDF crash harness selects it with `KNOWLEDGEOS_TEST_S3_RUNTIME=1`. Shell syntax, Compose config and whitespace passed, but Codex still cannot access Docker. This overlay covers worker writes and orchestrator read-back. The gateway still serves filesystem manifests.
- Wired opt-in gateway S3 reads through the shared Python artifact client. The gateway verifies returned bytes again before decoding, and the existing local manifest currently supplies the expected byte length. The S3 Compose overlay builds an opt-in gateway image and the smoke harness provisions its disposable test bucket. Go, contract, Compose configuration, shell syntax and whitespace checks passed. Docker socket access is denied here. Gateway S3 image execution and the combined crash smoke are pending Mac verification.
- The Mac RustFS Compose smoke passed with S3 runtime, NATS restart, and worker crash modes enabled. The gateway and orchestrator S3 images built, the worker recovered after SIGKILL, all three PDFs returned searchable page evidence, and job events replayed. The initial empty reply occurred during readiness polling and the run subsequently completed. This verifies S3 manifest writes, orchestrator verification and gateway reads through recovery. Source PDFs and local manifest size metadata still use the shared volume.
- Gateway S3 search now obtains the bounded manifest size from the object store and verifies the returned content against the catalog digest. It no longer stats a local manifest. The smoke harness now moves local manifests aside in its disposable volume and checks S3 search again. Go and contract tests, both Moto tests, and shell syntax passed. The extended RustFS Compose assertion has not run yet. The orchestrator still retains a local copy for its acceptance check.
- The Mac RustFS crash/restart smoke passed with the updated gateway. It moved the local manifest directory aside and verified that search still returned page evidence directly from S3. The worker and orchestrator still use shared local source PDFs and the orchestrator's local manifest copy for acceptance. The test did not migrate those paths.
