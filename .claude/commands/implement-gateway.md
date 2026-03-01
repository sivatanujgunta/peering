# /project:implement-gateway

You are implementing the `chitra` API Gateway for the distributed media pipeline.

Read these files NOW before writing anything:
1. `PROGRESS.md` — current build state + exact next step
2. `docs/STANDARDS.md` — coding rules (non-negotiable)
3. `docs/API.md` — full API reference, endpoint specs, validation rules

## Packages You Own
- `internal/api/router.go` — Chi router, CORS, /healthz, /metrics
- `internal/api/handlers.go` — 5 HTTP handlers
- `internal/api/sse.go` — SSE + Redis pub/sub fan-out
- `internal/metrics/prometheus.go` — metric definitions
- `cmd/chitra/main.go` — wire deps, start server, graceful shutdown

## Validation for POST /api/jobs
- job_type missing or unknown → 400
- video missing → 400
- job_type=overlay + no srt → 400
- job_type!=overlay + srt present → 400
- options JSON malformed → 400

## Before Marking Done
```bash
go build ./cmd/chitra && golangci-lint run ./... && go test -race ./internal/api/
```
Update PROGRESS.md after completing any phase.
