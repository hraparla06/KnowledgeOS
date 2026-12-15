# Python data plane and staged migration

Status: Accepted

Go owns API routing, authentication and authorization, orchestration and generic DAG execution, leases and fencing, retries and recovery, broker delivery, and resource admission. PostgreSQL owns durable state, transactional transitions, provenance, metadata, and tenant isolation. Keep the verified Go infrastructure and existing public API.

Python owns document and media processing, independently scalable workers, query planning, index construction, FAISS and semantic retrieval, fusion and reranking, text and visual embeddings, spatial and temporal alignment, inference and citation validation, research analysis, graph construction, and evaluation. Rust owns Tantivy indexing and concurrent readers, profiled native hot paths, and the Tauri shell. React and TypeScript provide a minimal evidence client.

Move orchestration and retrieval in separate cutovers. First run new PDF jobs through the generic DAG, preserving external job IDs and the prior path for in-flight work. Keep each task under one scheduler. Then expose the Python retrieval service behind the Go gateway. Feed it an authorized generation and visibility epoch, and revalidate before returning evidence. Keep the Go scan selectable for replay and comparison until the new retrieval path meets its gates.

The shared artifact boundary exchanges typed references carrying tenant, kind, schema version, digest and size. Storage adapters own physical keys and verified publication. The orchestrator owns acceptance of leased results and the catalog owns active generations. Workers operate on artifact references without direct writes to control-plane tables.

The alternative of rewriting the working Go control plane would spend time reestablishing recovery behavior. Moving search entirely to Rust would put model orchestration and evaluation across more language boundaries. Start with Python orchestration of native libraries and profile before moving any additional hot path.

Use local Compose, a local S3-compatible service, public or synthetic fixtures and downloadable local models. Kubernetes verification runs on a local cluster. External providers are optional and disabled by default. There is no language-share target.
