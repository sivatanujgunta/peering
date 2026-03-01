---
name: api-gateway
description: Writing chitra (API Gateway) code — HTTP handlers, SSE, Chi router, job submission, Redis state, NATS publishing
---

# Skill: API Gateway (chitra)

You are implementing `chitra` — the API Gateway binary at `cmd/chitra/` and `internal/api/`.

## Context Files to Read First
1. `docs/STANDARDS.md` — Go coding rules (errors, context, slog, shutdown, DI)
2. `docs/API.md` — Full API reference: all endpoints, request/response shapes, validation rules, SSE protocol
3. `PROGRESS.md` — Current build state, exact next step

## Packages You Own
```
internal/api/router.go    — Chi setup, CORS, /healthz, /metrics, middleware
internal/api/handlers.go  — 5 HTTP handlers below
internal/api/sse.go       — SSE fan-out via Redis pub/sub
internal/metrics/prometheus.go — metric definitions
cmd/chitra/main.go        — wire + start + graceful shutdown
```

## The 5 Handlers You Must Implement
```
POST /api/jobs          → validate multipart, upload to MinIO, write Redis, publish NATS, return 202
GET  /api/jobs          → read Redis ZSET, return all jobs newest-first
GET  /api/jobs/:id      → read Redis hash job:{id}, return job JSON
GET  /api/jobs/:id/stream → SSE: subscribe Redis pub/sub job:{id}:events, push events to client
GET  /api/jobs/:id/download → read output_key from Redis, generate MinIO presigned URL, 302 redirect
```

## Validation Rules for POST /api/jobs
```
job_type missing or unknown  → 400
video field missing          → 400
job_type=overlay + no srt    → 400
job_type!=overlay + srt sent → 400
options JSON malformed       → 400
```

## SSE Implementation Contract
- Subscribe to Redis pub/sub `job:{id}:events` in a goroutine
- Write `event: job_update\ndata: {json}\n\n` for each update
- Write `event: done\ndata: {}\n\n` then return when status=completed|failed
- Set headers: `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`
- Cancel the subscription goroutine when `r.Context().Done()` fires (client disconnect)

## Interface Definitions (Define in handlers.go, implemented by other packages)
```go
type JobStateStore interface {
    SetJob(ctx context.Context, j *job.Job) error
    GetJob(ctx context.Context, id string) (*job.Job, error)
    ListJobs(ctx context.Context) ([]*job.Job, error)
    Subscribe(ctx context.Context, jobID string) (<-chan string, func(), error)
}

type JobPublisher interface {
    Publish(ctx context.Context, jobType job.Type, payload []byte) error
}

type ObjectStorage interface {
    Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
    PresignURL(ctx context.Context, key string, expiry time.Duration) (string, error)
}
```

## Done Criteria
```bash
go build ./cmd/chitra          # compiles
golangci-lint run ./...        # zero issues
go test -race ./internal/api/  # all pass
curl http://localhost:8080/healthz  # {"status":"ok"}
```
