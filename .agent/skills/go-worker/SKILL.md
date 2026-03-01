---
name: go-worker
description: Writing mudra (Worker) code — NATS consumer, heartbeat loop, processor dispatch, job lifecycle, graceful shutdown
---

# Skill: Worker (mudra)

You are implementing `mudra` — the Worker binary at `cmd/mudra/` and `internal/queue/consumer.go`.

## Context Files to Read First
1. `docs/STANDARDS.md` — Go coding rules (errors, context, slog, goroutines, graceful shutdown)
2. `docs/ARCHITECTURE.md` §6-§8 — Data flow, elastic orchestration, crash recovery, heartbeat
3. `PROGRESS.md` — Current build state, exact next step

## What mudra Does (Full Lifecycle)
```
1. Parse WORKER_TYPE env var → determines which processor to use
2. Connect to NATS, Redis, MinIO
3. Start heartbeat goroutine (Redis key heartbeat:{workerID}, TTL 60s, refresh every 30s)
4. Pull messages from NATS subject JOBS.{WORKER_TYPE}, consumer group mudra-{type}
5. For each message:
   a. Check Redis: if status=completed → ACK immediately, skip (idempotency)
   b. Update Redis: status=processing, worker_id, started_at
   c. Start in-progress ACK ticker (every 30s → msg.InProgress())
   d. Download input file(s) from MinIO to tmpDir
   e. Run processor (overlay/transcode/extract)
   f. Upload output to MinIO, store output_key
   g. Update Redis: status=completed, completed_at, output_key
   h. Publish to Redis pub/sub job:{id}:events for SSE fan-out
   i. Send final NATS ACK
   j. On error: update Redis status=failed, NACK with delay
6. On SIGTERM: finish current job, NACK unstarted messages, exit cleanly
```

## NATS Consumer Pattern
```go
// Create durable pull consumer with queue group
sub, err := js.PullSubscribe(
    fmt.Sprintf("JOBS.%s", strings.ToUpper(workerType)),
    fmt.Sprintf("mudra-%s", workerType),
    nats.AckWait(cfg.AckWait),
    nats.MaxDeliver(5),
)

// Pull loop (with context cancellation)
for {
    select {
    case <-ctx.Done():
        return
    default:
        msgs, err := sub.Fetch(1, nats.Context(ctx))
        if err != nil { continue }
        for _, msg := range msgs {
            go w.process(ctx, msg) // one message at a time (worker is single-threaded)
        }
    }
}
```

## Heartbeat Goroutine
```go
func (w *Worker) startHeartbeat(ctx context.Context) {
    go func() {
        ticker := time.NewTicker(30 * time.Second)
        defer ticker.Stop()
        for {
            select {
            case <-ticker.C:
                // SET heartbeat:{workerID} "1" EX 60
                _ = w.state.SetHeartbeat(ctx, w.id)
            case <-ctx.Done():
                slog.Info("heartbeat stopped", "worker_id", w.id)
                return
            }
        }
    }()
}
```

## In-Progress ACK Pattern (Keeps AckWait Alive)
```go
// While ffmpeg is running, send in-progress ACK every 30s
progressTicker := time.NewTicker(30 * time.Second)
defer progressTicker.Stop()
done := make(chan struct{})
go func() {
    defer close(done)
    for {
        select {
        case <-progressTicker.C:
            _ = msg.InProgress()
        case <-processingDone:
            return
        }
    }
}()
```

## Processor Interface (in internal/processor/processor.go)
```go
type Processor interface {
    Process(ctx context.Context, job *job.Job) error
}
// Selector in mudra main:
var proc processor.Processor
switch workerType {
case "overlay":   proc = processor.NewOverlay(storage)
case "transcode": proc = processor.NewTranscode(storage)
case "extract":   proc = processor.NewExtract(storage)
default:          slog.Error("unknown WORKER_TYPE", "type", workerType); os.Exit(1)
}
```

## Done Criteria
```bash
go build ./cmd/mudra          # compiles
golangci-lint run ./...       # zero issues
go test -race ./internal/processor/  # all pass
# docker compose up → submit a job → mudra picks it up and completes it
```
