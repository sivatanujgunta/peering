# Peering — Distributed Media Pipeline

![Vasu UI Screenshot](docs/images/vasu_ui.png)

A production-grade distributed media processing system built with Go, NATS JetStream, Redis, MinIO, and React. Supports subtitle overlay, video transcoding, and audio extraction with real-time SSE status streaming.

## Quick Start

```bash
# Prerequisites: Docker Desktop, Go 1.22+, ffmpeg, Node.js 20+
git clone https://github.com/sivatanujgunta/peering.git
cd peering

# Build frontend
cd web && npm install && npm run build && cd ..

# Start everything
docker compose up --build
```

Open [http://localhost:3000](http://localhost:3000) — upload a video, pick a job type, watch it process in real-time.

## Architecture

```
Browser (Vasu UI) → Nginx:3000 → Chitra:8080 (API Gateway)
                                      │
                         ┌─────────────┼─────────────┐
                         ▼             ▼             ▼
                   NATS JetStream   Redis         MinIO
                         │
              ┌──────────┼──────────┐
              ▼          ▼          ▼
         mudra-overlay  mudra-transcode  mudra-extract
              └──────────┼──────────┘
                         ▼
                   MinIO (output)
```

| Component | Role |
|-----------|------|
| **chitra** | API Gateway — accepts uploads, queues jobs, serves SSE |
| **mudra** | Worker — single binary, role set by `WORKER_TYPE` env |
| **Vasu** | React SPA — submit jobs, watch live status, download results |

## API Examples

```bash
# Submit a transcode job
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=transcode" \
  -F "video=@input.mp4"

# Submit with custom options
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=transcode" \
  -F "video=@input.mp4" \
  -F 'options={"resolution":720,"preset":"medium"}'

# Overlay subtitles
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=overlay" \
  -F "video=@input.mp4" \
  -F "srt=@subtitles.srt"

# Extract audio as FLAC
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=extract" \
  -F "video=@input.mp4" \
  -F 'options={"format":"flac"}'

# Check status
curl http://localhost:3000/api/jobs/<job_id>

# Stream live updates (SSE)
curl -N http://localhost:3000/api/jobs/<job_id>/stream

# Download result
curl -L http://localhost:3000/api/jobs/<job_id>/download -o result.mp4

# List all jobs
curl http://localhost:3000/api/jobs

# Health check
curl http://localhost:3000/healthz
```

## Job Types

| Type | Input | Output | What It Does |
|------|-------|--------|-------------|
| `overlay` | video + SRT | .mp4 | Burns subtitles into video with configurable font, color, position |
| `transcode` | video | .mp4 | Downscales to target resolution (360p/480p/720p/1080p) |
| `extract` | video | .mp3/.aac/.flac/.wav | Extracts audio track with format/bitrate control |

## Observability

**Prometheus** scrapes metrics at `:9090`:
- `chitra_jobs_submitted_total{job_type}` — jobs submitted per type
- `mudra_jobs_processed_total{job_type,status}` — completed/failed by type
- `mudra_job_processing_duration_seconds{type}` — ffmpeg execution time
- `mudra_worker_heartbeat_timestamp_seconds{worker_id}` — worker liveness

Access: [http://localhost:9090](http://localhost:9090)

## Scaling

Workers scale independently per type:

```bash
# Scale transcode workers to 5
docker compose up --scale mudra-transcode=5 -d
```

No gateway changes needed — NATS queue groups auto-load-balance across workers. Crash recovery is automatic: unacknowledged messages are redelivered after AckWait (5 min).

### Production Path

| Scale | Changes |
|-------|---------|
| 10 jobs/hr | Current setup (docker-compose on laptop) |
| 1,000 jobs/hr | NATS cluster (3 nodes), Redis Sentinel, MinIO distributed |
| 10,000 jobs/hr | KEDA autoscaling, Redis Cluster, S3 migration, OpenTelemetry |

## Smoke Test

```bash
# Requires: running docker-compose stack, ffmpeg, curl, jq
./scripts/smoke-test.sh
```

Tests all 3 job types end-to-end, verifies downloads, and validates error handling (missing video, overlay without SRT, invalid job type, non-existent job).

## Agentic Evolution

The architecture is designed for a future natural-language interface:

```
POST /api/agentic/jobs
{
  "instruction": "trim this video from 10-30s and burn subtitles on top",
  "video": <file>,
  "srt": <file>
}
```

An LLM (Gemini free tier) parses the instruction into a job DAG, and chitra executes steps sequentially via the existing queue/worker infrastructure. Every job already has a clean input/output contract (MinIO key in, MinIO key out), making pipeline chaining trivial.

## Project Structure

```
peering/
├── cmd/chitra/          API Gateway
├── cmd/mudra/           Worker (role via WORKER_TYPE)
├── internal/
│   ├── api/             HTTP handlers, SSE, router
│   ├── job/             Job model, options, ID generation
│   ├── metrics/         Prometheus metric definitions
│   ├── processor/       ffmpeg processors (overlay, transcode, extract)
│   ├── queue/           NATS JetStream publish + consume
│   ├── state/           Redis job state + heartbeat
│   └── storage/         MinIO upload/download/presign
├── web/                 Vasu frontend (React + TypeScript + Tailwind)
├── docker/              Dockerfiles + nginx.conf
├── scripts/             Smoke test + test data
└── docs/                Architecture, API, operations reference
```

## Development

```bash
make build       # Build Go binaries
make test        # Run tests with race detector
make lint        # golangci-lint
make infra       # Start only NATS + Redis + MinIO
make dev         # Full stack docker compose up --build
make web-build   # Build frontend
make clean       # Tear down everything
```

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.22 |
| HTTP Router | Chi v5 |
| Message Queue | NATS JetStream |
| Job State | Redis 7 |
| Object Storage | MinIO |
| Media Processing | ffmpeg via os/exec |
| Observability | Prometheus |
| Frontend | React + TypeScript + Tailwind v4 + Framer Motion |
| Containerization | Docker Compose |
