# KnowledgeOS

KnowledgeOS is a backend-first platform for multimodal retrieval with precise links back to source evidence. See the [architecture](docs/architecture/ARCHITECTURE.md) and [Phase 0 status](docs/architecture/STATUS.md).

## Foundation checks

With Go, Python, Rust, Cargo and protoc available, run `make test`. Individual checks are available as `make test-go`, `make test-python`, `make test-rust` and `make test-contracts`.

For the local Compose profile, copy `.env.example` to `.env` and set `POSTGRES_PASSWORD`. Run `make compose-config` to validate the setup. With an accessible Docker engine and the required images available, start the project with `docker compose up -d --build --wait` and check `http://127.0.0.1:8080/healthz` (use the configured port if changed). Stop it with `docker compose down`.
