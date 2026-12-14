# Evaluation and benchmark protocol

Use fixed versioned authorized corpora, seeded synthetic fixtures, explicit licenses. Separate development/tuning and held-out queries; store judgments with source version, evidence IDs/locators, relevance grades, modality and answerability. Suggested starting corpus 50 PDFs, 10 hours of media, 100 labeled queries (at least 20 visual-only and 20 unanswerable; categories may overlap). Expand to 100k/1m synthetic evidence records for scaling; distinguish synthetic from real content. Record hardware (CPU/GPU/RAM/OS), model digests, quantization, library versions, worker counts, corpus hashes, cache state, repeat count and raw results. Baselines first; repeat cold/warm, report p50/p95/p99, dispersion and failures; no claims without actual data.

| Experiment | Configurations | Metrics |
|---|---|---|
| Retrieval | BM25; dense; RRF; rerank; visual; adaptive | Recall@5/10, MRR, nDCG@10, p95, per-modality slices |
| Index | Flat vs HNSW/IVF/PQ | recall vs exact, build time, RSS, disk, update/compaction cost |
| Keyframes | fixed interval vs scene vs adaptive | visual-only recall, frame count, OCR cost, media real-time factor |
| Incremental | full rebuild vs stage cache vs segment delta | reuse %, elapsed, bytes written, correctness equivalence |
| Scheduler | 1/2/4 workers, static vs adaptive | throughput, p95 query while ingesting, RSS, queue wait/fairness |
| Generation | model/runtime variants, source-only vs baseline | claim support, citation locator validity, abstention precision/recall, TTFT, tokens/s |
| Broker | JetStream vs Kafka (KRaft) | throughput, p50/p95/p99 end-to-end ack latency, RSS/CPU, disk, recovery, redeliveries |
| Distributed | 1/2/4 processing replicas | speedup, saturation, efficiency, bottlenecks, failure recovery |

## Broker decision gate
Same event size (e.g. 1 KiB), workload rates (100/1k/5k events/s), durable persistence, equivalent acknowledgment and replication settings (single node compared to single node; optional three nodes separately), client concurrency and hardware. Measure steady-state and burst, restart consumer/broker, replay, duplicate effect count and recovery time. Run each config 3+ times after warm-up; capture raw logs. Use adapter contract tests T17. Default NATS for local footprint until data supports change; choose Kafka for server only if justified by measured workload/operational constraints. Record ADR; no need to maintain both indefinitely beyond experiment.

## Provisional targets (not results)
Reference hardware selected Phase 0; 100k evidence corpus warm p95 retrieval <=500 ms without generation, 100% exact locator resolution on controlled fixtures, zero cross-tenant leakage and duplicate committed effects in test runs, measurable visual-only recall lift over transcript-only, incremental update faster than full rebuild, bounded memory under mixed workload, successful offline demo. Establish baseline before setting throughput/quality thresholds. Report misses openly. No percentage improvements invented.

## Paths and outputs
benchmarks/corpora/manifest.json; benchmarks/judgments/*.jsonl; benchmarks/retrieval, ingestion, broker, scheduling, scaling; benchmarks/results/<run-id>/{config.json,metrics.json,raw.csv,report.md}. Keep restricted source bytes outside Git; publish synthetic/authorized fixture scripts and aggregate results. Add reproducible commands to README only once verified.
