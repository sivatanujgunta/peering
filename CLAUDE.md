# CLAUDE.md — Claude Code Session Bootstrap
> Automatically read by Claude Code at session start.

---

## What This Project Is

Distributed media pipeline. Go monorepo. Module: `github.com/sivatanujgunta/peering`

- **chitra** (`cmd/chitra/`) — API Gateway (HTTP REST + SSE)
- **mudra** (`cmd/mudra/`) — Worker (ffmpeg, role set via `WORKER_TYPE` env)
- **web/** — Frontend UI (Vite + React + TypeScript, served by Nginx)

---

## MANDATORY: Do This First in Every Session

```
1. Run: cat PROGRESS.md
2. Say: "Current state: [summary]. Next step: [exact step]. Continue or different task?"
3. Wait for user confirmation before writing any code.
```

---

## Task → Context Map

| Task | Read These |
|------|-----------|
| Any coding task | `docs/STANDARDS.md` (coding rules) |
| Working on chitra (handlers, SSE, router) | `docs/API.md` |
| Working on mudra (consumer, worker loop) | `docs/ARCHITECTURE.md` §6-§8 |
| Working on ffmpeg processors | `docs/API.md` §2 |
| Working on Vasu UI | `docs/API.md` §1 |
| Writing DESIGN.md or README.md | `docs/ARCHITECTURE.md` + `docs/OPERATIONS.md` |

## Project Slash Commands
```
/project:implement-gateway   — chitra work with full context
/project:implement-worker    — mudra work with full context
/project:write-processor     — ffmpeg processor work with full context
```

---

## Non-Negotiable Coding Rules

```go
// Errors: always wrap with context
return fmt.Errorf("functionName param=%v: %w", param, err)
// Never: bare return err, log.Println(err) + return, panic(err)

// Logging: slog ONLY
slog.Info("msg", "key", value)
// Never: fmt.Println, log.Printf, log.Println

// Context: first param always, never in struct
func DoThing(ctx context.Context, ...) error
// Never: type Foo struct { ctx context.Context }

// Config: env vars via github.com/caarlos0/env/v11
// Never: hardcode "localhost:4222" anywhere

// Goroutines: always exit via ctx.Done()
select { case <-ticker.C: ...; case <-ctx.Done(): return }
```

---

## Commands That Must Pass Before Task Is Done

```bash
go build ./...             # must compile
golangci-lint run ./...    # zero lint issues
go test -race ./...        # all tests pass
```

If any fail — fix before marking done.

---

## After Every Session — Update PROGRESS.md

```markdown
## Completed ✅
- [DATE] FunctionName in file.go

## In Progress 🔄
- filename.go — specific part pending

## Next Up
1. Exact next function/file (not vague)

## Session Log
| DATE | Claude Code | What was done | Files modified |
```

---

## Key Dependencies (Do Not Substitute)

```
github.com/go-chi/chi/v5           HTTP router
github.com/nats-io/nats.go         NATS client
github.com/redis/go-redis/v9       Redis client
github.com/minio/minio-go/v7       MinIO client
github.com/oklog/ulid/v2           Job ID (ULID)
github.com/caarlos0/env/v11        Env config parsing
github.com/prometheus/client_golang Prometheus
```

## Ports
| Service | Port |
|---------|------|
| Nginx (UI + API) | 3000 |
| chitra | 8080 |
| NATS | 4222 |
| Redis | 6379 |
| MinIO | 9000 |
| Prometheus | 9090 |
