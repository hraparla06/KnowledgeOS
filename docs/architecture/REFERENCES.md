# References and verification status
Source: user-provided ContextLab_Engineering_Roadmap.pdf, December 2026, pp. 1–8. User-approved questionnaire supersedes original monolith and expands supported formats/tenancy/deployment. Primary architectural refinements are proposals rather than source claims.

Consulted public documentation during planning:
- Superpowers repository https://github.com/obra/superpowers and writing-plans instructions https://github.com/obra/superpowers/blob/main/skills/writing-plans/SKILL.md (native installation not verified).
- NATS JetStream https://docs.nats.io/concepts/jetstream (durability and redelivery; application idempotency still required).
- FAISS index guidance https://github.com/facebookresearch/faiss/wiki/Guidelines-to-choose-an-index and https://github.com/facebookresearch/faiss/wiki/Faiss-indexes (index choice and trade-offs).
- PostgreSQL row security https://www.postgresql.org/docs/18/ddl-rowsecurity.html (policy-based row access; role configuration matters).

Additional official references to verify in Phase 0 (not all independently checked in this planning turn): https://kafka.apache.org/documentation/ ; https://grpc.io/docs/ ; https://protobuf.dev/ ; https://github.com/quickwit-oss/tantivy ; https://ffmpeg.org/documentation.html ; https://github.com/ggml-org/whisper.cpp ; https://github.com/ggml-org/llama.cpp ; https://tauri.app/ ; https://docs.docker.com/compose/ ; https://kubernetes.io/docs/ ; https://opentelemetry.io/docs/ . Pin compatible versions and verify licenses before distribution. No external claims of product novelty or measured performance.
