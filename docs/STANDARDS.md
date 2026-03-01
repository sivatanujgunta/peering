# Engineering Standards
> The law of the land. Every session (human or AI) must read this before writing a line of code.

---

## 1. Required Local Tools

| Tool | Version | Install |
|------|---------|---------|
| **Go** | 1.22+ | `brew install go` |
| **Docker Desktop** | Latest | docker.com/desktop |
| **ffmpeg** | 6.x+ | `brew install ffmpeg` |
| **Node.js** | 20 LTS | `brew install node` |
| **golangci-lint** | v1.64+ | `brew install golangci-lint` |
| **goimports** | latest | `go install golang.org/x/tools/cmd/goimports@latest` |
| **air** | latest | `go install github.com/air-verse/air@latest` |

Verify: `go version && docker compose version && ffmpeg -version && golangci-lint version`

---

## 2. Go Coding Rules (Hard Rules — No Exceptions)

### Errors
```go
// ✅ CORRECT: wrap with context at every boundary
return fmt.Errorf("state.UpdateJobStatus jobID=%s: %w", jobID, err)

// ❌ WRONG: bare return, swallowing, or panic
return err          // no context — caller blind
log.Println(err)    // logged and discarded = BUG
panic(err)          // kills the process
```
Every error must be either: (1) wrapped and returned, OR (2) fully handled. Never both logged and returned.

### Context
```go
// ✅ ctx is ALWAYS the first parameter in functions touching network/IO
func (p *Processor) Process(ctx context.Context, job *job.Job) error

// ❌ NEVER store context in a struct field
type Worker struct { ctx context.Context }

// ❌ NEVER use context.Background() deep in call stack — propagate from top
cmd := exec.CommandContext(context.Background(), "ffmpeg", ...) // kills timeout
```

### Logging — `log/slog` ONLY
```go
// ✅ structured slog with key-value pairs
slog.Info("job started", "job_id", job.ID, "job_type", job.Type, "worker_id", workerID)
slog.Error("ffmpeg failed", "job_id", job.ID, "err", err, "stderr", stderr.String())

// ❌ NEVER in business logic
fmt.Println("error:", err)
log.Printf("job %s done", jobID)
```

Setup once per binary in `main.go`:
```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
```

### Graceful Shutdown (Every Binary)
```go
func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()
    // ... start services ...
    <-ctx.Done()
    slog.Info("shutdown signal received")
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if err := server.Shutdown(shutdownCtx); err != nil {
        slog.Error("shutdown failed", "err", err)
    }
    slog.Info("shutdown complete")
}
```

### Interfaces — Define at Point of Use
```go
// ✅ Interface in the CONSUMING package, small and focused
// In internal/api/handlers.go:
type JobStateReader interface {
    GetJob(ctx context.Context, id string) (*job.Job, error)
    ListJobs(ctx context.Context) ([]*job.Job, error)
}
// ❌ Never massive god-interfaces with 10+ methods
```

### Naming
```
Files:      snake_case.go          redis.go, minio.go, overlay.go
Packages:   lowercase, one word    queue, state, storage, processor, api, job
Types:      PascalCase             JobStatus, WorkerConfig
Interfaces: noun or -er suffix     Processor, Publisher, StateReader
Variables:  camelCase              jobID, workerID (not jobId, workerId)
Exported:   URL not Url, ID not Id OutputURL, jobID
```

### Dependency Injection — Constructors, Not Globals
```go
// ✅ Wire deps explicitly in main, inject via constructors
func NewHandler(state StateReader, storage StorageClient, queue Publisher) *Handler

// ❌ Never package-level global vars
var globalRedis *redis.Client  // untestable, race-prone
```

### Config — Env Vars Always
```go
// ✅ Use github.com/caarlos0/env/v11 for typed, validated env parsing
type Config struct {
    NATSAddr   string        `env:"NATS_ADDR,required"`
    RedisAddr  string        `env:"REDIS_ADDR,required"`
    WorkerType string        `env:"WORKER_TYPE,required"`
    AckWait    time.Duration `env:"NATS_ACK_WAIT" envDefault:"5m"`
    Port       int           `env:"PORT" envDefault:"8080"`
}
// ❌ Never hardcode: nats.Connect("nats://localhost:4222")
```

### Goroutines — Always Have an Exit Condition
```go
// ✅ Goroutine exits cleanly via ctx.Done()
go func() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            w.refreshHeartbeat(ctx)
        case <-ctx.Done():
            return // exits on shutdown
        }
    }
}()

// ❌ Goroutine that leaks forever
go func() {
    for { time.Sleep(30 * time.Second); refresh() }
}()
```

---

## 3. Package Contracts — What Goes Where

| Package | ONLY Contains | Must NOT Contain |
|---------|--------------|-----------------|
| `internal/job` | Job struct, Status/Type enums, Options structs, ID generator | Any network calls |
| `internal/state` | Redis operations for job state + heartbeat | Business logic, ffmpeg |
| `internal/queue` | NATS publish + consume — pure messaging | State changes |
| `internal/storage` | MinIO upload, download, presign — pure IO | Business logic |
| `internal/processor` | ffmpeg execution, one file per job type | Network calls, state updates |
| `internal/api` | HTTP handlers, SSE, Chi router | Direct Redis/NATS/MinIO calls |
| `internal/metrics` | Prometheus metric definitions + registration | Business logic |
| `cmd/chitra` | Wire + start + graceful shutdown | Business logic |
| `cmd/mudra` | Wire + start + graceful shutdown | Business logic |

**Dependency direction:** `cmd → internal/api → internal/{state,queue,storage}` — always one-way. `internal/job` imported by all, imports nothing from this repo.

---

## 4. Makefile Commands

```makefile
dev:            # docker compose up --build (full stack)
infra:          # docker compose up nats redis minio (infra only)
build:          # go build -o bin/chitra ./cmd/chitra && go build -o bin/mudra ./cmd/mudra
lint:           # golangci-lint run ./... && cd web && npm run lint
test:           # go test -v -race -count=1 ./...
test-coverage:  # go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
clean:          # rm -rf bin/ && docker compose down -v
web-build:      # cd web && npm install && npm run build
```

---

## 5. `.golangci.yml` (Commit to Root)

```yaml
version: "2"
run:
  timeout: 5m
  tests: true
linters:
  enable:
    - govet
    - errcheck
    - staticcheck
    - revive
    - goimports
    - gocritic
    - gosec
    - contextcheck
    - containedctx
    - nakedret
    - nilerr
    - exhaustive
    - unparam
  settings:
    errcheck:
      check-type-assertions: true
    gosec:
      excludes: [G304]
  exclusions:
    rules:
      - path: _test\.go
        linters: [errcheck, gosec]
```

---

## 6. TypeScript / React Standards (Vasu UI)
> **Visual Design Spec**: See [docs/UI_SPEC.md](./UI_SPEC.md) for color tokens, component aesthetics, and animations.


### Strict TypeScript — No `any`, Ever
```json
{ "compilerOptions": { "strict": true, "noImplicitAny": true,
    "noUncheckedIndexedAccess": true, "exactOptionalPropertyTypes": true } }
```

### API Client — All Calls in `web/src/api/client.ts`
No `fetch()` calls scattered in components. All types defined there.

### Components
- One component per file, filename = component name
- Hooks only (no class components)
- All async operations in custom hooks, not component bodies
- No inline styles — CSS modules or CSS custom properties
- Return cleanup functions from `useEffect` (EventSource must be closed on unmount)

### `.eslintrc.json`
```json
{ "rules": { "@typescript-eslint/no-explicit-any": "error",
    "@typescript-eslint/no-floating-promises": "error",
    "react-hooks/exhaustive-deps": "error", "no-console": "warn" } }
```

### `.prettierrc`
```json
{ "semi": true, "singleQuote": true, "tabWidth": 2,
  "trailingComma": "es5", "printWidth": 100 }
```

---

## 7. Git Conventions

### Branch Names
```
feat/phase-1-skeleton
fix/nats-consumer-ack-leak
chore/update-golangci-lint
docs/readme-operational
```

### Commit Format (Conventional Commits)
```
feat(mudra): add heartbeat refresh loop with 30s ticker
fix(chitra): prevent SSE goroutine leak on client disconnect
refactor(queue): extract consumer config into typed struct
```
Types: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `perf`

### Pre-Commit Checklist
```bash
golangci-lint run ./...   # zero warnings
go test ./...             # all pass
cd web && npm run lint    # zero ESLint errors
cd web && npx tsc --noEmit  # TypeScript compiles clean
```

---

## 8. Testing Standard

Every non-trivial function gets a test file. Table-driven tests always.

```go
func TestTranscodeProcessor_Process(t *testing.T) {
    tests := []struct {
        name    string
        job     *job.Job
        wantErr bool
    }{
        {"valid mp4", &job.Job{Type: job.TypeTranscode, InputKey: "test.mp4"}, false},
        {"missing input", &job.Job{Type: job.TypeTranscode, InputKey: ""}, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := NewTranscodeProcessor(mockStorage).Process(context.Background(), tt.job)
            if (err != nil) != tt.wantErr {
                t.Errorf("Process() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

**What must be tested:**
- `internal/job/model.go` — status transitions, valid types
- `internal/processor/*.go` — mock exec.Cmd, verify ffmpeg flags
- `internal/api/handlers.go` — httptest.Recorder
- `internal/state/redis.go` — use `go-redis/redismock`

---

## 9. Key External Dependencies

```
github.com/go-chi/chi/v5              HTTP router
github.com/nats-io/nats.go            NATS client
github.com/redis/go-redis/v9          Redis client
github.com/minio/minio-go/v7          MinIO client
github.com/oklog/ulid/v2              Job ID generation (ULID — time-sortable, URL-safe)
github.com/caarlos0/env/v11           Typed env-var config
github.com/prometheus/client_golang   Prometheus metrics
```

Do NOT substitute alternatives without documenting the reason in PROGRESS.md.
