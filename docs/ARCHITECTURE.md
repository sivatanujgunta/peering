# Architecture — Distributed Media Pipeline
> **Source of truth for system design.** Read this before any architecture decision or before writing DESIGN.md / README.md.

---

## 1. Context: Why This Challenge Exists

**Trupeer.ai** is an AI video company ($3M seed, 30K+ teams, clients: Amazon, Accenture). Their core product converts screen recordings into polished video tutorials with AI voiceovers, avatars, and auto-generated documentation. Their backend uses **Go + Python**, and they are SOC2/ISO27001 certified — meaning they care deeply about reliability, observability, and correctness.

This challenge is **not hypothetical** — it is a model of Trupeer's actual media processing infrastructure. They want to see if you can engineer the backbone of a video processing platform: distributed, resilient, observable.

---

## 2. System Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        BROWSER (Vasu UI)                                │
│   Upload file → Submit job → Watch SSE stream → Download output          │
│   All jobs history table                                                 │
└──────────────────────────┬──────────────────────────────────────────────┘
                           │ HTTP (REST + SSE)
┌──────────────────────────▼──────────────────────────────────────────────┐
│                    CHITRA — API Gateway (Go/Chi)                        │
│  POST /jobs              — submit job (multipart upload)                │
│  GET  /jobs/:id          — poll job status                              │
│  GET  /jobs/:id/stream   — SSE real-time status stream                  │
│  GET  /jobs/:id/download — redirect to presigned MinIO download URL     │
│  GET  /jobs              — list all jobs                                │
│  GET  /healthz           — health check                                 │
│  GET  /metrics           — Prometheus scrape endpoint                   │
└──────────────┬────────────────────────────────┬────────────────────────┘
               │ Publish to NATS JetStream       │ Read/Write job state
               │ (subject: JOBS.{type})          │
┌──────────────▼──────────────┐      ┌───────────▼──────────────────────┐
│     NATS JetStream          │      │            Redis                  │
│  Stream: MEDIA_JOBS         │      │  Hash: job:{id}                  │
│  3 subjects:                │      │  Fields: status, worker_id,      │
│    JOBS.OVERLAY             │      │    created_at, started_at,       │
│    JOBS.TRANSCODE           │      │    completed_at, output_key,     │
│    JOBS.EXTRACT             │      │    error, job_type               │
│  Durable pull consumers     │      │  Key: heartbeat:{worker_id}      │
│  AckWait: 5 minutes         │      │    (TTL: 60s, refreshed by worker│
└──────────────┬──────────────┘      └──────────────────────────────────┘
               │ Pull consume (queue group)
     ┌─────────┼───────────┐
     ▼         ▼           ▼
┌─────────┐ ┌─────────┐ ┌─────────┐
│  mudra  │ │  mudra  │ │  mudra  │
│OVERLAY  │ │TRANSCODE│ │EXTRACT  │
│(env var)│ │(env var)│ │(env var)│
└────┬────┘ └────┬────┘ └────┬────┘
     └───────────┼───────────┘
                 │ S3 API
┌────────────────▼──────────────────────────────────────────────────────┐
│                          MinIO                                        │
│  Bucket: media-pipeline                                               │
│  input/{jobID}/original.{ext}    — uploaded by chitra on job submit  │
│  input/{jobID}/subtitles.srt     — uploaded by chitra if overlay job │
│  output/{jobID}/result.{ext}     — written by mudra after processing │
└───────────────────────────────────────────────────────────────────────┘
```

---

## 3. Naming Convention

| Name | Role | Meaning |
|------|------|---------| 
| **peering** | Monorepo name | The whole project |
| **chitra** | API Gateway binary | चित्र (Hindi: picture/image) |
| **mudra** | Worker binary | मुद्रा (Hindi: gesture/seal/stamp) — stamps media |
| **Vasu** | Frontend UI | वासु (from Vasudeva) — the enabler |

> `mudra` workers are identical binaries. Their role (overlay / transcode / extract) is determined entirely by the `WORKER_TYPE` environment variable. One Docker image, multiple roles.

---

## 4. Technology Stack (100% Free, Zero Budget)

| Component | Technology | Why |
|-----------|-----------|-----|
| Language | **Go 1.22** | Your expertise, Trupeer's stack, best concurrency model |
| HTTP Router | **Chi v5** | You already use it at Tectonic; idiomatic, lightweight |
| Message Queue | **NATS JetStream** | At-least-once delivery, pull consumers, zero config clustering, single binary |
| Job State | **Redis 7** | Fast K/V, per-job hash, heartbeat TTL keys, pub/sub for SSE fan-out |
| Object Storage | **MinIO** | S3-compatible, runs locally in docker, presigned URLs, zero cost |
| FFmpeg | **os/exec + context** | Direct subprocess control, no hidden magic, proper signal handling |
| Observability | **Prometheus** | Scrapes `/metrics` from chitra and each mudra instance |
| Containerization | **Docker Compose v3.8** | Full stack: chitra + 3×mudra + nats + redis + minio + prometheus + nginx |
| Frontend | **Vite + React + TypeScript** | Minimal, modern; served by Nginx in docker-compose |
| Go Module | **github.com/sivatanujgunta/peering** | Import path prefix for all internal packages |

---

## 5. File Upload Strategy: Direct Multipart

When a client submits a job, they send a **single HTTP POST** with `Content-Type: multipart/form-data`.

Chitra receives the file bytes, streams them directly into MinIO, generates a job ID (ULID), writes initial state to Redis, publishes the job to NATS, and returns 202.

**Why multipart (not presigned URL)?**
Presigned upload requires two roundtrips: (1) get URL, (2) upload to MinIO directly. For a demo this is unnecessary complexity. Direct multipart is one call, simpler for the UI, simpler to demonstrate via curl.

---

## 6. Data Flow (Step-by-Step)

```
1. Client POSTs video + job_type to chitra
2. Chitra generates jobID = ULID
3. Chitra streams video → MinIO at input/{jobID}/original.{ext}
4. Chitra writes Redis: job:{jobID} = { status: "queued", job_type, created_at }
5. Chitra publishes to NATS subject JOBS.{job_type}:
   payload = { job_id, input_key, output_key, job_type, srt_key?, options }
6. Chitra returns 202 with job_id

7. mudra (correct type) pulls message from NATS
8. mudra updates Redis: status = "processing", worker_id, started_at
9. mudra sends NATS "in-progress" ACK every 30s (keeps AckWait timer alive)
10. mudra downloads input file from MinIO
11. mudra runs ffmpeg subprocess (with context.Context for timeout/cancellation)
12. mudra uploads output to MinIO at output/{jobID}/result.{ext}
13. mudra updates Redis: status = "completed", completed_at, output_key
14. mudra sends final NATS ACK (message marked done, never redelivered)

15. Chitra SSE handler detects Redis state change → pushes event to waiting clients
16. Client receives SSE event: { status: "completed" }
17. Client calls GET /jobs/{id}/download
18. Chitra generates MinIO presigned URL (15-min TTL) and redirects client
```

---

## 7. Elastic Orchestration: How Workers Join/Leave Dynamically

The gateway (`chitra`) **has no worker registry**. It never needs to know how many workers exist or what they are doing.

```
NATS JetStream Pull Consumer — Queue Group Model:

  chitra publishes → JOBS.TRANSCODE
                         │
          ┌──────────────┴───────────────┐
          │                              │
    mudra-TRANSCODE-1           mudra-TRANSCODE-2
    (subscribed to queue         (subscribed to queue
     group "transcode")           group "transcode")
          │                              │
    Gets MESSAGE A              Gets MESSAGE B
    (NATS auto load-balances)
```

**When a worker starts:** It connects to NATS, subscribes to its queue group, starts pulling. Immediately starts receiving jobs. **Zero configuration change on the gateway.**

**When a worker dies mid-job:**
1. Worker stops sending in-progress ACKs
2. After `AckWait` (5 minutes), NATS sees the message unacknowledged
3. NATS automatically redelivers to another healthy worker in the same queue group
4. New worker checks Redis: if `status != "completed"`, it processes the job
5. If status IS "completed" (rare race), new worker sends ACK immediately and skips

**When a worker gracefully shuts down (SIGTERM):**
1. Worker finishes current job
2. NACKs any in-flight message it hasn't started (immediate requeue)
3. Closes NATS subscription
4. Exits cleanly

---

## 8. Resiliency & Recovery Details

### 8.1 Worker Crash Recovery

```
Timeline of a crash:

T=0    mudra receives message, starts processing, updates Redis: status=processing
T=30s  mudra sends in-progress ACK (AckWait reset to T+5min)
T=60s  mudra sends in-progress ACK (AckWait reset to T+5min again)
T=90s  mudra CRASHES (OOM, SIGKILL, docker kill, etc.)
T=390s NATS AckWait expires → redelivers message to mudra-2
T=391s mudra-2 checks Redis: status=processing (stale), job_id not in completed state
T=392s mudra-2 begins processing from scratch (idempotent — overwrites output path)
T=450s mudra-2 completes, ACKs, updates Redis: status=completed
```

### 8.2 Idempotency
- Output file path is deterministic: `output/{jobID}/result.{ext}`
- If a job re-runs, it overwrites the same MinIO key — safe
- Redis state update is atomic (SET with fields, not append)

### 8.3 Heartbeat / Zombie Worker Detection
Every mudra instance:
- Sets `heartbeat:{workerID}` in Redis with a **60-second TTL**
- Refreshes this key every **30 seconds** while alive
- If a worker dies, the key expires in ≤60s

Chitra watchdog goroutine:
- Monitors for jobs stuck in `processing` status for >10 minutes
- Cross-checks if `heartbeat:{workerID}` key still exists
- If heartbeat gone + job still processing = zombie → marks job as `failed`

---

## 9. Key Design Decisions & Trade-offs

| Question | Decision | Reason |
|----------|----------|--------|
| Worker type strategy | Single binary, `WORKER_TYPE` env var | Simpler Docker image, same build |
| Authentication | Skip (demo only) | Assignment scope |
| File upload strategy | Direct multipart POST to /api/jobs | Simple, one roundtrip, zero extra services |
| Go module name | `github.com/sivatanujgunta/peering` | Standard Go module naming |
| Job ID format | **ULID** (`github.com/oklog/ulid/v2`) | Sortable by time, URL-safe, no hyphen clutter |
| Config parsing | `github.com/caarlos0/env/v11` | Typed, validated, minimal dependency |
| Database | Redis only (no Postgres/Mongo) | Job state is ephemeral by nature; Redis is sufficient |
| Job list persistence | Redis ZSET scored by Unix timestamp | Ordered by creation time, no SQL scan needed |
| SSE fan-out mechanism | Redis Pub/Sub channels `job:{id}:events` | Decouples state writes from SSE subscribers |
| Prometheus | Yes, included | Required by assignment + career signal |
| Grafana | No | Not required; prometheus alone satisfies the ask |
| 3 queues vs 1 queue | **3 dedicated NATS subjects** | See trade-off below |

### Trade-off: 3 Queues vs 1 Queue

**Single queue alternative:** One `JOBS` NATS subject, any `mudra` worker picks up any job and routes internally.

| | 3 Queues (current) | 1 Queue (alternative) |
|--|--------------------|-----------------------|
| **Resource utilization** | ❌ Idle overlay workers can't help a backlogged transcode queue | ✅ All workers drain from one pool |
| **Independent scaling** | ✅ Scale only the overloaded worker type | ❌ Can only scale workers uniformly |
| **Job isolation** | ✅ Fast extract burst doesn't starve slow overlay jobs | ❌ Fast and slow jobs compete in the same FIFO |
| **Per-type config** | ✅ Different AckWait per type (overlay=10min, extract=2min) | ❌ One AckWait for all — must be the max |
| **Operational simplicity** | ❌ 3 subjects, 3 compose services | ✅ 1 subject, N generic workers |
| **New job type** | ❌ New queue + new worker deployment | ✅ Just add a processor case |

**Why 3 queues:** The assignment asks about elastic worker orchestration — typed queues enable independent scaling of overloaded types. Overlay is CPU-intensive/slow; extract is fast/light. Mixing them forces the worst-case AckWait on all jobs. Type-partitioned queues are the standard pattern in real video platforms (AWS Elemental, Google Cloud Transcoder).

---

## 10. Scale Strategy

### Current: 10 jobs/hour (docker-compose on laptop)
- Single NATS server (JetStream enabled), single Redis, MinIO single-node
- 1 worker per type — architecture exactly as designed

### 1,000 jobs/hour (small production)
- NATS cluster: 3 nodes (JetStream cluster replication=3)
- Redis Sentinel or Redis Cluster
- MinIO distributed mode (4+ nodes, erasure coding)
- Workers: 3-5 per type (docker-compose `scale` or Kubernetes replicas)
- Nginx → chitra load balancer; MinIO behind CDN

### 10,000 jobs/hour (large production)
- NATS cluster with stream sharding (partitioned by hash)
- Redis Cluster (3+ shards)
- MinIO + S3 migration (AWS S3 or GCS)
- **KEDA** autoscaling on Kubernetes: scale mudra workers from NATS pending message count metric
- ClickHouse for job analytics; Grafana dashboards; OpenTelemetry distributed tracing

---

## 11. Agentic Orchestration Evolution

### Current State
The system handles explicit job commands: `{ job_type: "transcode", video: file }`.

### Future: Natural Language → Job DAG

**New Endpoint:** `POST /api/agentic/jobs`
```json
{
  "instruction": "trim this video from 10-30s and then burn subtitles on top",
  "video": "<file>",
  "srt": "<file>"
}
```

**How it works:**
```
User instruction
      │
      ▼
LLM Intent Parser (Gemini / OpenAI)
  → Returns structured DAG with steps + dependencies
      │
      ▼
DAG Executor (in chitra)
  - Executes steps respecting dependencies
  - Parallel-safe steps run concurrently
  - Feeds output of step N → input of step N+1 via MinIO path chaining
  - Returns single "agentic job ID" + SSE stream showing per-step progress
```

**Key design features that make this possible from day one:**
1. Every job has a clean input/output contract (MinIO key in, MinIO key out)
2. Job types are discrete units — trivially describable as LLM tool schemas
3. Queue + workers don't need to change — only chitra gains an LLM layer on top
4. LLM call is only made once per agentic submission, not per step

**LLM choice for zero-budget:** Gemini API free tier (1500 requests/day)
