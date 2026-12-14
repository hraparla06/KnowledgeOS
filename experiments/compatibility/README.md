# Phase 0 compatibility checks

Use synthetic fixtures and record the exact versions, architecture, exit status and elapsed time for each check. The current host is arm64 macOS. Linux arm64 and amd64 compatibility remains unverified.

| Component | Verification | Current evidence and fallback |
|---|---|---|
| Go gRPC and protobuf | Generate Go messages and service stubs with pinned generators, compile them and make a loopback deadline-bound RPC | Protoc 3.20.3 compiled the health schema and generated Python source. Go generators and gRPC runtime are pending. |
| FAISS | Import on the selected Python version and verify a tiny Flat nearest-neighbor query against a known ranking | FAISS 1.16.1 passed the exact ranking probe in a temporary macOS arm64 Python environment. Compare a supported Python minor or Linux wheel before adopting a different backend. Use an exact test oracle to verify ranking. |
| PDF | Extract text and a page locator from a synthetic one-page PDF | pypdfium2 5.15.2 extracted the expected text from the synthetic PDF on macOS arm64. Compare pypdfium2 and other parsers on locator fidelity and distribution terms. |
| Tantivy | Build a tiny index, issue a BM25 query, and verify ranking after reopening it | Tantivy 0.22.1 reopened its persisted synthetic index and returned the expected BM25 ranking on macOS arm64. A small lexical oracle can support future fixtures while the production reader remains Rust. |
| Media and inference | Check FFmpeg build options and test CPU and native host runtime paths with synthetic inputs | FFmpeg is absent. Ollama reported an unreachable server. Runtime selection and model weights remain open. |
| Compose | Render config, verify image manifests, start project, probe health, and stop while retaining volumes | Config rendering passed. The pinned stack started healthy on Linux arm64 from the user terminal. Docker socket access was denied in Codex. |

Before retaining a candidate, record its exact upstream version, license identifier and notices, transitive components or build options, and binary or model redistribution terms. Review PostgreSQL, NATS, Kafka, the object store, FAISS, Tantivy, PDF binaries, FFmpeg codecs and model weights. The Compose images are pinned to inspected multi-platform image index digests. Python candidate dependencies were installed in a temporary environment. Model downloads remain deferred.

## Upstream license inventory

| Candidate | Upstream evidence | Review still needed for adoption |
|---|---|---|
| PostgreSQL | [PostgreSQL License](https://www.postgresql.org/about/licence/) | Notices for the pinned container and included distribution packages |
| FAISS | [MIT](https://github.com/facebookresearch/faiss/blob/main/LICENSE) | Wheel availability, bundled libraries and notices for the chosen platform |
| Tantivy | [MIT](https://github.com/quickwit-oss/tantivy/blob/main/LICENSE) | Cargo dependency graph and notices after version selection |
| FFmpeg | [LGPL/GPL terms depend on the build](https://github.com/FFmpeg/FFmpeg/blob/master/LICENSE.md) | Exact executable configuration, bundled components and distribution obligations |

This inventory covers upstream source. Review the selected artifacts, NATS and Kafka images, PDF binaries, object-store candidate and model weights before distributing them.
