# KnowledgeOS

Search your documents and recordings and jump straight to the passage, page, or timestamp that matched. KnowledgeOS runs locally and can search without a language model.

[Quick start](#quick-start) · [Architecture](#architecture) · [PDF ingestion](#pdf-ingestion) · [Search and answers](#search-and-answers) · [Repository map](#repository-map)

## Quick start

With Docker running, try the PDF smoke test. It imports two sample PDFs and checks that both return page references.

```bash
./scripts/test-pdf-stack.sh
```

<details>
<summary>Start and stop the stack manually</summary>

```bash
export POSTGRES_PASSWORD="$(openssl rand -hex 24)"
export KNOWLEDGEOS_SESSION_TOKEN="$(openssl rand -hex 24)"
docker compose -f compose.yaml -f compose.pdf.yaml up -d --build --wait
curl -fsS http://127.0.0.1:8080/healthz
docker compose -f compose.yaml -f compose.pdf.yaml down
```

The gateway listens on loopback. Set `KNOWLEDGEOS_PORT` if port 8080 is in use. Reuse the PostgreSQL password if you keep the database volume.

</details>

Run `make test` with Go, Python, Rust, Cargo, and `protoc` installed. Run `./scripts/test-catalog-postgres.sh` for the database checks.

## Architecture

The gateway handles client requests. The catalog owns document versions, access rules, and which index generation is live. The orchestrator sends background work to workers through JetStream. Workers store originals and derived artifacts by checksum, and search reads verified index snapshots.

```mermaid
flowchart TD
    subgraph Clients["Clients"]
        U["React web · Tauri desktop"]
        K["CLI · Python SDK"]
    end
    G["Go gateway · REST and SSE"]
    U --> G
    K --> G

    subgraph Control["Control plane"]
        C["Go catalog · sources, access, visibility"]
        O["Go orchestrator · jobs, leases, retries"]
        B["JetStream · Kafka benchmark adapter"]
        R["Resource manager · admission and worker capacity"]
        O <-->|"Task refs and events"| B
        R -->|"Capacity and limits"| O
    end

    subgraph Processing["Processing and retrieval"]
        W["Python workers · document, media, embeddings"]
        I["Index manager · build and verify manifests"]
        S["Search planner · filter, fuse and rerank"]
        A["Inference · local models and opt-in providers"]
        W -->|"Evidence and feature artifacts"| I
        A -->|"Retrieve permitted evidence"| S
    end

    G -->|"Import, evidence, permissions"| C
    G -->|"Job status and control"| O
    G -->|"Search"| S
    G -->|"Ask"| A
    C -->|"Registration outbox"| B
    B -->|"Lease-bound tasks"| W
    W -->|"Attempt result"| O
    I -->|"Publish verified generation"| C
    S -->|"Scope, active generation and visibility"| C

    subgraph Storage["Data and index storage"]
        P[("PostgreSQL · per-service schemas")]
        F[("Immutable artifacts · filesystem or S3")]
        X["Rust Tantivy · lexical segments"]
        V["FAISS · dense and visual segments"]
    end

    C --> P
    O --> P
    W --> F
    I --> F
    I --> X
    I --> V
    S --> X
    S --> V
```

Docker Compose is the local setup. The server design adds Kubernetes, tenant permissions, and S3-compatible storage. See the [architecture decisions](docs/architecture/ARCHITECTURE.md) and [benchmark plan](docs/architecture/BENCHMARKS.md) for the trade-offs, including how JetStream and Kafka will be compared.

## PDF ingestion

An import returns a job ID. The worker extracts text and page coordinates and uses OCR for scanned pages. The orchestrator accepts results only from the current task attempt. Once the new index is verified, the catalog switches search to it in one transaction.

```mermaid
sequenceDiagram
    participant C as Gateway and catalog
    participant Q as Broker
    participant O as Orchestrator
    participant W as Worker
    participant I as Index manager

    C->>C: Stage source bytes and commit version plus outbox
    Note over C: Return accepted operation and job IDs
    C->>Q: Publish stable registration event
    Q->>O: Deliver registration
    O->>O: Commit inbox and job DAG
    O-->>Q: Acknowledge durable acceptance
    O->>Q: Dispatch task with attempt and fencing token
    Q->>W: Deliver task references
    W->>W: Write checksummed staging artifacts
    W->>O: Submit result with attempt and token
    alt Current lease
        O-->>W: Accept result and unlock dependent stages
        I->>I: Build and verify immutable generation
        I->>C: Publish against expected active generation
        C->>C: Atomically change active pointer and version visibility
    else Expired or superseded lease
        O-->>W: Reject stale result
    end
```

## Search and answers

The search design combines keyword matches from Tantivy with semantic and visual matches from FAISS. Each hit points back to the original source version. Optional model-generated answers use the retrieved evidence and flag unsupported claims.

```mermaid
flowchart TD
    Q["Query · collection and modality filters"] --> P["Catalog authorizes scope and pins generation"]
    P --> L["Tantivy · BM25 candidates"]
    P --> D["FAISS · dense text candidates"]
    P --> V["Visual embedding candidates"]
    L --> F["Reciprocal rank fusion"]
    D --> F
    V --> F
    F --> R["Rerank, diversify and expand nearby evidence"]
    R --> A["Recheck visibility and resolve source locators"]
    A --> E["Return ranked evidence"]
    A --> M["Optional evidence-bounded model"]
    M --> C["Validate claim references and report support"]
    C --> Z["Return cited answer or abstain"]
```

## Repository map

| Path | What's there |
| --- | --- |
| [services/](services/) | Gateway, catalog, orchestrator, worker, search, and Rust lexical indexing |
| [contracts/](contracts/) | Protobuf and OpenAPI definitions |
| [scripts/](scripts/) and [tests/](tests/) | Local checks, smoke tests, and contract tests |
| [experiments/compatibility/](experiments/compatibility/) | PDFium, FAISS, and Tantivy probes |
| [docs/architecture/](docs/architecture/) | [Product specification](docs/architecture/PROJECT_SPEC.md), [roadmap](docs/architecture/IMPLEMENTATION_PLAN.md), and [verification plan](docs/architecture/VERIFICATION.md) |
