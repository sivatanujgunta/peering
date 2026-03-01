# Operations Reference
> Docker Compose, Prometheus metrics, alert rules, project structure, implementation order.

---

## 1. Project Directory Structure

```
peering/
├── go.mod                      ← module: github.com/sivatanujgunta/peering
├── Makefile
├── .golangci.yml
├── .env.example
├── cmd/chitra/main.go          ← API Gateway entrypoint
├── cmd/mudra/main.go           ← Worker (WORKER_TYPE env controls role)
├── internal/
│   ├── job/model.go            ← Job struct, Status, JobType enums
│   ├── job/options.go          ← OverlayOptions, TranscodeOptions, ExtractOptions
│   ├── job/id.go               ← ULID generation
│   ├── queue/publisher.go      ← NATS JetStream publish
│   ├── queue/consumer.go       ← NATS JetStream pull consumer
│   ├── storage/minio.go        ← Upload, Download, PresignURL
│   ├── state/redis.go          ← Job CRUD, heartbeat, SSE pub/sub
│   ├── processor/processor.go  ← Processor interface
│   ├── processor/overlay.go    ← FFmpeg subtitle burn
│   ├── processor/transcode.go  ← FFmpeg 480p downscale
│   ├── processor/extract.go    ← FFmpeg audio extraction
│   ├── api/router.go           ← Chi router + middleware
│   ├── api/handlers.go         ← HTTP handlers
│   ├── api/sse.go              ← SSE + Redis pub/sub fan-out
│   └── metrics/prometheus.go   ← Metric definitions
├── web/                        ← Frontend (Vite + React + TS)
├── docker/chitra.Dockerfile
├── docker/mudra.Dockerfile
├── docker/nginx.conf
├── docker-compose.yml
├── prometheus.yml
├── docs/                       ← Reference docs (loaded on demand by AI agents)
├── .agent/skills/              ← Antigravity skill definitions
└── .claude/commands/           ← Claude Code slash commands
```

---

## 2. Docker Compose Services

```yaml
services:
  nats:            # NATS JetStream — message broker (port 4222)
  redis:           # Redis 7 (port 6379)
  minio:           # MinIO S3-compatible (ports 9000, 9001)
  chitra:          # API Gateway (port 8080)
  mudra-overlay:   # Worker WORKER_TYPE=overlay (metrics port 8081)
  mudra-transcode: # Worker WORKER_TYPE=transcode (metrics port 8081)
  mudra-extract:   # Worker WORKER_TYPE=extract (metrics port 8081)
  prometheus:      # Metrics collection (port 9090)
  nginx:           # Serves Vasu UI + proxies /api/* to chitra (port 3000)
```

### Dockerfile Pattern
```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/chitra ./cmd/chitra

FROM alpine:3.19
# Only mudra.Dockerfile: RUN apk add --no-cache ffmpeg
COPY --from=builder /bin/chitra /bin/chitra
EXPOSE 8080
ENTRYPOINT ["/bin/chitra"]
```

**Rules:** Multi-stage builds only. Final image = `alpine:3.19`. `CGO_ENABLED=0`. Only mudra installs ffmpeg.

---

## 3. Prometheus Metrics & Alerts

### Metrics

**chitra:**
```
chitra_jobs_submitted_total{job_type}       Counter   jobs submitted per type
chitra_jobs_queued_current                  Gauge     current queue depth
chitra_http_request_duration_seconds        Histogram API latency
```

**mudra:**
```
mudra_jobs_processed_total{job_type,status} Counter   completed/failed by type
mudra_job_processing_duration_seconds{type} Histogram ffmpeg execution time
mudra_worker_heartbeat_timestamp_seconds    Gauge     updated every 30s by each worker
mudra_jobs_in_flight                        Gauge     0 or 1
```

### Scrape Config (`prometheus.yml`)
```yaml
global:
  scrape_interval: 15s
scrape_configs:
  - job_name: chitra
    static_configs:
      - targets: ['chitra:8080']
  - job_name: mudra-overlay
    static_configs:
      - targets: ['mudra-overlay:8081']
  - job_name: mudra-transcode
    static_configs:
      - targets: ['mudra-transcode:8081']
  - job_name: mudra-extract
    static_configs:
      - targets: ['mudra-extract:8081']
```

### Alert Rules
```yaml
groups:
  - name: media_pipeline
    rules:
      - alert: WorkerHeartbeatMissing
        expr: time() - mudra_worker_heartbeat_timestamp_seconds > 90
        for: 1m
        labels: { severity: warning }
        annotations:
          summary: "Worker {{ $labels.worker_id }} may be dead"

      - alert: JobStuckInProcessing
        expr: time() - job_started_at_timestamp_seconds > 900
        for: 5m
        labels: { severity: critical }
        annotations:
          summary: "Job {{ $labels.job_id }} stuck in processing"

      - alert: HighJobFailureRate
        expr: rate(mudra_jobs_processed_total{status="failed"}[5m]) > 0.1
        for: 2m
        labels: { severity: critical }
```

---

## 4. Implementation Order

### Phase 1: Skeleton
```
□ go.mod, directory structure
□ docker-compose.yml (all 9 services)
□ docker/chitra.Dockerfile, docker/mudra.Dockerfile, docker/nginx.conf
□ .env.example, Makefile, .golangci.yml, .vscode/settings.json
```

### Phase 2: Core Packages
```
□ internal/job/model.go + options.go + id.go
□ internal/storage/minio.go
□ internal/state/redis.go
□ internal/queue/publisher.go + consumer.go
```

### Phase 3: Chitra (Gateway)
```
□ internal/metrics/prometheus.go
□ internal/api/sse.go
□ internal/api/handlers.go
□ internal/api/router.go
□ cmd/chitra/main.go
```

### Phase 4: Mudra (Worker)
```
□ internal/processor/processor.go (interface)
□ internal/processor/overlay.go
□ internal/processor/transcode.go
□ internal/processor/extract.go
□ cmd/mudra/main.go
```

### Phase 5: Frontend (Vasu)
```
□ web/ — Vite+React+TS scaffold
□ web/src/api/client.ts
□ JobSubmitForm.tsx, JobStatus.tsx, JobTable.tsx
□ web/src/App.tsx
```

### Phase 6: Documentation
```
□ DESIGN.md (~500 words, architecture + trade-offs)
□ README.md (quickstart, curl examples, scale, agentic)
```

---

## 5. Environment Variables

```bash
# chitra + mudra (shared)
PORT=8080
NATS_ADDR=nats://nats:4222
REDIS_ADDR=redis:6379
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=media-pipeline
MINIO_USE_SSL=false
LOG_LEVEL=info

# mudra only
WORKER_TYPE=overlay        # overlay | transcode | extract
NATS_ACK_WAIT=5m
METRICS_PORT=8081
```
