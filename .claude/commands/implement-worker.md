# /project:implement-worker

You are implementing `mudra` — the Worker binary for the distributed media pipeline.

Read these files NOW before writing anything:
1. `PROGRESS.md` — current build state + exact next step
2. `docs/STANDARDS.md` — coding rules (non-negotiable)
3. `docs/ARCHITECTURE.md` §6-§8 — data flow, crash recovery, heartbeat protocol

## What mudra Does
1. Parse `WORKER_TYPE` → determines which processor (`overlay`/`transcode`/`extract`)
2. Start heartbeat goroutine (Redis key `heartbeat:{workerID}`, TTL 60s, refresh every 30s)
3. Pull messages from NATS `JOBS.{TYPE}`, consumer group `mudra-{type}`
4. Per message: check Redis idempotency → update status → download from MinIO → run processor → upload → update Redis → ACK
5. Send in-progress ACK every 30s during ffmpeg execution (keeps AckWait alive)
6. On SIGTERM: finish current job, NACK unstarted, exit cleanly

## Key Packages
- `cmd/mudra/main.go` — wire + start + graceful shutdown
- `internal/queue/consumer.go` — NATS durable pull consumer
- `internal/processor/` — overlay, transcode, extract

## Before Marking Done
```bash
go build ./cmd/mudra && golangci-lint run ./... && go test -race ./internal/processor/
```
Update PROGRESS.md after completing any phase.
