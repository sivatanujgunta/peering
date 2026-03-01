# Design Document — Peering Media Pipeline

## What It Is

A distributed media processing system that accepts video files via HTTP, queues them through NATS JetStream, processes them with ffmpeg workers, stores results in MinIO, and streams real-time status updates to a React frontend via SSE.

## Architecture

The system has three main components:

**Chitra** (API Gateway) receives multipart uploads, streams files directly into MinIO, writes initial job state to Redis, and publishes job messages to NATS JetStream. It serves SSE connections by subscribing to Redis Pub/Sub channels. No worker registry exists — chitra is completely decoupled from worker count or health.

**Mudra** (Worker) is a single binary whose role is determined by `WORKER_TYPE` env var. Each instance subscribes to its typed NATS queue group (`JOBS.OVERLAY`, `JOBS.TRANSCODE`, `JOBS.EXTRACT`), pulls messages, runs ffmpeg, and uploads results. Workers are stateless and horizontally scalable — adding one is `docker compose scale mudra-transcode=3`.

**Vasu** (Frontend) is a single-page React app that submits jobs via multipart POST, watches progress via SSE EventSource, and polls the job list every 5 seconds. Served by Nginx which also proxies API calls.

## Key Trade-offs

**3 typed queues vs 1 generic queue.** Typed queues allow independent scaling (overlay is CPU-heavy, extract is fast) and per-type AckWait tuning. The cost is operational complexity (3 subjects, 3 consumer groups). For a media platform where job types have vastly different resource profiles, typed queues are the right call.

**Redis-only state (no Postgres).** Job state is ephemeral — it exists during processing and for history. Redis hashes give atomic field updates, ZSET gives time-ordered listing, and Pub/Sub gives SSE fan-out — all from one dependency. A SQL database would add schema migrations and connection pooling for no benefit at this scale.

**Direct multipart upload (no presigned upload).** Presigned uploads require two roundtrips and client-side S3 SDK integration. Direct multipart is one HTTP call, works with curl, and keeps the frontend simple. The tradeoff is that chitra buffers the file through — acceptable for demo volumes.

**NATS AckWait + in-progress ACK for crash recovery.** Workers send periodic in-progress ACKs to keep the NATS AckWait timer alive during long ffmpeg runs. If a worker crashes, the unacknowledged message is redelivered after 5 minutes. The new worker checks Redis to avoid re-processing completed jobs (idempotency via deterministic output paths).

**SSE over WebSockets.** SSE is unidirectional server-to-client, which is exactly what job status updates need. No handshake upgrade, works through HTTP proxies, and EventSource auto-reconnects. WebSockets would add bidirectional complexity for a read-only use case.

## What Would Change at Scale

At 1,000+ jobs/hour: NATS cluster (3 nodes), Redis Sentinel, MinIO distributed mode, KEDA autoscaling mudra pods from NATS pending message count. At 10,000+: stream sharding, Redis Cluster, S3 migration, OpenTelemetry tracing, ClickHouse for analytics. The architecture's message-queue-centric design means scaling is mostly operational (add nodes) rather than architectural (rewrite).
