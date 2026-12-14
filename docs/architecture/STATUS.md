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
