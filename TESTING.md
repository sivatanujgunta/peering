# Testing Checklists — Stage-by-Stage Verification
> **Gate rule:** Do NOT move to the next phase until every check in the current phase passes.
> This document is the verification contract. If it's not checked here, it's not verified.

Last updated: 2026-03-01

---

## Mock Strategy (Read This First)

| Dependency | Mock Approach | Package |
|------------|--------------|---------|
| **Redis** | Expectation-based mock | `github.com/go-redis/redismock/v9` |
| **NATS JetStream** | Embedded server (real NATS, in-process) | `github.com/nats-io/nats-server/v2/server` |
| **MinIO** | Interface-based mock (no testcontainers) | Define `ObjectStorage` interface, implement `mockStorage` in test files |
| **ffmpeg (os/exec)** | Interface-based `CommandRunner` | Define interface, inject into processors, verify args in tests |
| **HTTP handlers** | `httptest.NewRecorder` + `chi.NewRouter()` | Standard library `net/http/httptest` |

### Why These Choices
- **redismock**: Verifies exact Redis commands without a running server. Fast, deterministic.
- **Embedded NATS**: JetStream requires real stream/consumer semantics that are hard to mock. Embedded server starts in <50ms, uses `t.TempDir()`.
- **Interface mock for MinIO**: We only use 3 methods (Upload, Download, PresignURL). A 20-line mock struct is simpler than testcontainers.
- **Interface mock for ffmpeg**: We need to verify flag construction, not actually run ffmpeg. Tests must be fast and not require ffmpeg installed.

---

## Phase 1 — Skeleton Verification

### Checklist

| # | Check | Command | Expected |
|---|-------|---------|----------|
| 1.1 | go.mod valid | `go mod tidy` | Exit 0, no changes |
| 1.2 | All dirs exist | `ls cmd/chitra cmd/mudra internal/job internal/queue internal/state internal/storage internal/processor internal/api internal/metrics` | All present |
| 1.3 | Docker Compose valid | `docker compose config --quiet` | Exit 0 |
| 1.4 | All 9 services defined | `docker compose config --services \| wc -l` | 9 |
| 1.5 | Containers start | `docker compose up -d` | All containers running |
| 1.6 | NATS healthy | `curl -s http://localhost:8222/healthz` | `{"status":"ok"}` |
| 1.7 | Redis healthy | `docker compose exec redis redis-cli ping` | `PONG` |
| 1.8 | MinIO healthy | `curl -s http://localhost:9000/minio/health/live` | HTTP 200 |
| 1.9 | MinIO console | `curl -s -o /dev/null -w '%{http_code}' http://localhost:9001` | `200` |
| 1.10 | Prometheus up | `curl -s http://localhost:9090/-/healthy` | HTTP 200 |
| 1.11 | Nginx responds | `curl -s -o /dev/null -w '%{http_code}' http://localhost:3000` | `200` or `502` (no chitra yet — OK) |
| 1.12 | Makefile build | `make build` | `bin/chitra` and `bin/mudra` exist |
| 1.13 | Lint config valid | `golangci-lint run ./... 2>&1` | Exit 0 (may warn "no go files") |
| 1.14 | .env.example exists | `cat .env.example` | All env vars documented |
| 1.15 | Cleanup | `docker compose down -v` | Exit 0 |

### Gate
```bash
docker compose config --quiet && make build && docker compose up -d && sleep 10 && \
  docker compose exec redis redis-cli ping | grep -q PONG && \
  curl -sf http://localhost:8222/healthz > /dev/null && \
  curl -sf http://localhost:9000/minio/health/live > /dev/null && \
  echo "PHASE 1 PASSED" && docker compose down -v
```

---

## Phase 2 — Core Package Unit Tests

### 2.1 `internal/job/` — Job Model

**File: `internal/job/model_test.go`**

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestJobStatus_Constants` | `StatusQueued`, `StatusProcessing`, `StatusCompleted`, `StatusFailed` are distinct strings |
| `TestJobType_Constants` | `TypeOverlay`, `TypeTranscode`, `TypeExtract` are distinct strings |
| `TestJobType_IsValid` | Valid types return true; `"unknown"`, `""` return false |
| `TestJob_JSONRoundTrip` | Marshal Job → unmarshal → fields match (especially time.Time fields) |
| `TestJob_StatusTransitions` | Only valid transitions: queued→processing, processing→completed, processing→failed |

**File: `internal/job/id_test.go`**

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestNewID_Format` | Returns 26-char uppercase alphanumeric string (ULID format) |
| `TestNewID_Uniqueness` | 1000 generated IDs are all unique |
| `TestNewID_Sortable` | ID generated now > ID generated 1ms ago (lexicographic) |

**File: `internal/job/options_test.go`**

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestDefaultOverlayOptions` | FontSize=24, FontColor="white", BackgroundColor="black", BackgroundOpacity=0.5, Position="bottom" |
| `TestDefaultTranscodeOptions` | Resolution=480, VideoCodec="libx264", Preset="fast", CRF=23, AudioCodec="aac" |
| `TestDefaultExtractOptions` | Format="mp3", Bitrate="192k", Channels=2, SampleRate=44100 |
| `TestOverlayOptions_UnmarshalPartial` | `{"font_size":28}` → FontSize=28, all other fields zero-value |
| `TestOverlayOptions_ApplyDefaults` | Zero-value fields filled with defaults, non-zero fields preserved |
| `TestTranscodeOptions_ApplyDefaults` | Same pattern |
| `TestExtractOptions_ApplyDefaults` | Same pattern |

---

### 2.2 `internal/storage/minio.go` — Object Storage

**Mock pattern:**
```go
type mockStorage struct {
    uploadFn    func(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
    downloadFn  func(ctx context.Context, key string, destPath string) error
    presignFn   func(ctx context.Context, key string, expiry time.Duration) (string, error)
}
```

**File: `internal/storage/minio_test.go`**

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestUpload_Success` | Calls PutObject with correct bucket, key, reader, size, content-type |
| `TestUpload_Error` | Returns wrapped error on PutObject failure |
| `TestDownload_Success` | Calls GetObject, writes to dest path, file content matches |
| `TestDownload_NotFound` | Returns wrapped error when object doesn't exist |
| `TestPresignURL_Success` | Returns valid URL string with correct expiry |
| `TestPresignURL_Error` | Returns wrapped error on failure |

---

### 2.3 `internal/state/redis.go` — Job State

**Mock pattern:** `github.com/go-redis/redismock/v9`
```go
db, mock := redismock.NewClientMock()
defer db.Close()
store := state.NewRedisStore(db)
```

**File: `internal/state/redis_test.go`**

| Test Name | Redis Commands Verified |
|-----------|------------------------|
| `TestSetJob` | `HSET job:{id} status queued job_type transcode created_at ...` + `ZADD jobs {timestamp} {id}` |
| `TestGetJob_Found` | `HGETALL job:{id}` → returns populated Job struct |
| `TestGetJob_NotFound` | `HGETALL job:{id}` → returns nil/empty → returns `ErrNotFound` |
| `TestListJobs` | `ZREVRANGE jobs 0 -1` → for each ID: `HGETALL job:{id}` → returns slice |
| `TestListJobs_Empty` | `ZREVRANGE jobs 0 -1` → empty → returns empty slice, no error |
| `TestUpdateStatus` | `HSET job:{id} status processing worker_id ... started_at ...` |
| `TestUpdateStatus_Completed` | `HSET job:{id} status completed completed_at ... output_key ...` + `PUBLISH job:{id}:events {...}` |
| `TestUpdateStatus_Failed` | `HSET job:{id} status failed error "msg"` + `PUBLISH job:{id}:events {...}` |
| `TestSetHeartbeat` | `SET heartbeat:{workerID} 1 EX 60` |
| `TestSubscribe` | `SUBSCRIBE job:{id}:events` → channel receives messages → cancel closes subscription |
| `TestAllExpectationsMet` | Every test ends with `require.NoError(t, mock.ExpectationsWereMet())` |

---

### 2.4 `internal/queue/publisher.go` — NATS Publisher

**Mock pattern:** Embedded NATS server
```go
func startTestNATS(t *testing.T) (*server.Server, *nats.Conn, nats.JetStreamContext) {
    t.Helper()
    opts := &server.Options{JetStream: true, StoreDir: t.TempDir(), Port: -1}
    ns, err := server.NewServer(opts)
    require.NoError(t, err)
    go ns.Start()
    t.Cleanup(ns.Shutdown)
    require.True(t, ns.ReadyForConnections(5*time.Second))
    nc, err := nats.Connect(ns.ClientURL())
    require.NoError(t, err)
    t.Cleanup(nc.Close)
    js, err := nc.JetStream()
    require.NoError(t, err)
    _, err = js.AddStream(&nats.StreamConfig{
        Name: "MEDIA_JOBS", Subjects: []string{"JOBS.*"},
    })
    require.NoError(t, err)
    return ns, nc, js
}
```

**File: `internal/queue/publisher_test.go`**

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestPublish_Overlay` | Publishes to `JOBS.OVERLAY`, message data matches payload |
| `TestPublish_Transcode` | Publishes to `JOBS.TRANSCODE`, message data matches payload |
| `TestPublish_Extract` | Publishes to `JOBS.EXTRACT`, message data matches payload |
| `TestPublish_MessageFormat` | Published JSON contains `job_id`, `input_key`, `output_key`, `job_type` |
| `TestPublish_StreamVerify` | After publish, `js.StreamInfo("MEDIA_JOBS").State.Msgs == 1` |

---

### 2.5 `internal/queue/consumer.go` — NATS Consumer

**File: `internal/queue/consumer_test.go`**

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestConsume_ReceivesMessage` | Published message is received by pull consumer |
| `TestConsume_ACK` | After `msg.Ack()`, message not redelivered |
| `TestConsume_NACK` | After `msg.Nak()`, message is redelivered |
| `TestConsume_InProgress` | `msg.InProgress()` resets AckWait timer (no redelivery within window) |
| `TestConsume_ContextCancel` | Consumer exits cleanly when context is cancelled |
| `TestConsume_QueueGroup` | Two consumers on same group — each message delivered to only one |

---

### Phase 2 Gate
```bash
go test -race -count=1 -v ./internal/job/... ./internal/storage/... ./internal/state/... ./internal/queue/...
# Must: all pass, zero failures, no race conditions
```

---

## Phase 3 — Chitra (API Gateway) Tests

### 3.1 `internal/api/handlers_test.go`

**Mock dependencies injected into Handler:**
```go
type mockStateStore struct { ... }   // implements JobStateStore
type mockPublisher struct { ... }    // implements JobPublisher
type mockObjectStore struct { ... }  // implements ObjectStorage
```

#### POST /api/jobs — Submit Job

| Test Name | Setup | Expected Status | Expected Body |
|-----------|-------|-----------------|---------------|
| `TestSubmitJob_Transcode_Valid` | multipart: video=file, job_type=transcode | 202 | `{"job_id":"...","status":"queued","job_type":"transcode","stream_url":"/api/jobs/.../stream"}` |
| `TestSubmitJob_Overlay_Valid` | multipart: video=file, srt=file, job_type=overlay | 202 | job_id present |
| `TestSubmitJob_Extract_Valid` | multipart: video=file, job_type=extract | 202 | job_id present |
| `TestSubmitJob_WithOptions` | multipart: video=file, job_type=transcode, options=`{"resolution":720}` | 202 | job_id present |
| `TestSubmitJob_MissingVideo` | multipart: job_type=transcode (no video) | 400 | error message |
| `TestSubmitJob_MissingJobType` | multipart: video=file (no job_type) | 400 | error message |
| `TestSubmitJob_UnknownJobType` | multipart: video=file, job_type=unknown | 400 | error message |
| `TestSubmitJob_OverlayNoSRT` | multipart: video=file, job_type=overlay (no srt) | 400 | error message |
| `TestSubmitJob_NonOverlayWithSRT` | multipart: video=file, srt=file, job_type=transcode | 400 | error message |
| `TestSubmitJob_BadOptionsJSON` | multipart: video=file, job_type=transcode, options=`{broken` | 400 | error message |
| `TestSubmitJob_StorageError` | mock storage.Upload returns error | 500 | error message |
| `TestSubmitJob_QueueError` | mock publisher.Publish returns error | 500 | error message |

**Assertions per successful submit:**
- Response status 202
- Response body has `job_id` (26-char ULID format)
- Response body has `status: "queued"`
- Response body has `stream_url` containing the job_id
- `mockStateStore.SetJob` was called with correct Job fields
- `mockObjectStore.Upload` was called with key `input/{jobID}/original.{ext}`
- `mockPublisher.Publish` was called with correct job_type and payload

#### GET /api/jobs/:id — Get Job

| Test Name | Expected |
|-----------|----------|
| `TestGetJob_Found` | 200, full job JSON |
| `TestGetJob_NotFound` | 404, error message |

#### GET /api/jobs — List Jobs

| Test Name | Expected |
|-----------|----------|
| `TestListJobs_HasJobs` | 200, `{"jobs":[...],"total":N}` |
| `TestListJobs_Empty` | 200, `{"jobs":[],"total":0}` |

#### GET /api/jobs/:id/download — Download

| Test Name | Expected |
|-----------|----------|
| `TestDownload_Completed` | 302, Location header = presigned URL |
| `TestDownload_NotCompleted` | 409, error message |
| `TestDownload_NotFound` | 404, error message |

---

### 3.2 `internal/api/sse_test.go`

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestSSE_Headers` | Response has `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no` |
| `TestSSE_EventFormat` | Body contains `event: job_update\ndata: {...}\n\n` |
| `TestSSE_DoneEvent` | When status=completed, sends `event: done\ndata: {}\n\n` then closes |
| `TestSSE_FailedEvent` | When status=failed, sends update then `event: done` then closes |
| `TestSSE_ClientDisconnect` | When request context cancelled, Redis subscription cleaned up (verify via mock) |
| `TestSSE_JobNotFound` | Returns 404 immediately |
| `TestSSE_AlreadyCompleted` | Sends current state + done event immediately (no waiting) |

---

### 3.3 `internal/metrics/prometheus_test.go`

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestJobsSubmittedCounter` | `chitra_jobs_submitted_total{job_type="transcode"}` increments by 1 |
| `TestJobsSubmittedCounter_ByType` | Different job_types tracked separately |
| `TestHTTPDurationHistogram` | `chitra_http_request_duration_seconds` records a value |
| `TestMetricsRegistered` | All defined metrics are registered in the default registry (no panic on double-register) |

---

### 3.4 `internal/api/router_test.go`

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestRouter_RoutesExist` | All 5 API routes + /healthz + /metrics respond (not 404/405) |
| `TestRouter_CORS` | OPTIONS request returns correct CORS headers |
| `TestRouter_MethodNotAllowed` | POST to /api/jobs/:id returns 405 |

---

### Phase 3 Gate
```bash
go build ./cmd/chitra && \
go test -race -count=1 -v ./internal/api/... ./internal/metrics/... && \
golangci-lint run ./internal/api/... ./internal/metrics/... ./cmd/chitra/...
```

---

## Phase 4 — Mudra (Worker) Tests

### 4.1 `internal/processor/overlay_test.go`

**Mock pattern for ffmpeg:**
```go
// CommandRunner interface injected into processors
type CommandRunner interface {
    Run(ctx context.Context, name string, args ...string) (stderr string, err error)
}

type mockRunner struct {
    lastArgs []string
    err      error
    stderr   string
}
func (m *mockRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
    m.lastArgs = append([]string{name}, args...)
    return m.stderr, m.err
}
```

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestOverlay_DefaultArgs` | ffmpeg args include: `-y`, `-i`, `-vf subtitles=...`, `FontSize=24`, `PrimaryColour=&H00FFFFFF`, `BackColour=&H80000000`, `Alignment=2` |
| `TestOverlay_CustomFontSize` | `FontSize=28` appears in force_style string |
| `TestOverlay_ColorBGR_White` | `"white"` → `PrimaryColour=&H00FFFFFF` |
| `TestOverlay_ColorBGR_Yellow` | `"yellow"` → `PrimaryColour=&H0000FFFF` |
| `TestOverlay_ColorBGR_Red` | `"red"` → `PrimaryColour=&H000000FF` |
| `TestOverlay_Opacity_Full` | opacity=1.0 → `BackColour=&H00...` (alpha byte 0x00) |
| `TestOverlay_Opacity_Zero` | opacity=0.0 → `BackColour=&HFF...` (alpha byte 0xFF) |
| `TestOverlay_Opacity_Half` | opacity=0.5 → `BackColour=&H80...` (alpha byte 0x80) |
| `TestOverlay_Position_Bottom` | `"bottom"` → `Alignment=2` |
| `TestOverlay_Position_Center` | `"center"` → `Alignment=5` |
| `TestOverlay_Position_Top` | `"top"` → `Alignment=8` |
| `TestOverlay_SetsOutputKey` | After success, `job.OutputKey == "output/{id}/result.mp4"` |
| `TestOverlay_FFmpegError` | Runner returns error → Process returns wrapped error with stderr |
| `TestOverlay_DownloadError` | Mock storage download fails → Process returns wrapped error |

---

### 4.2 `internal/processor/transcode_test.go`

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestTranscode_DefaultArgs` | Args: `-vf scale=-2:480`, `-c:v libx264`, `-preset fast`, `-crf 23`, `-c:a aac`, `-b:a 128k` |
| `TestTranscode_Resolution720` | `-vf scale=-2:720` |
| `TestTranscode_Resolution1080` | `-vf scale=-2:1080` |
| `TestTranscode_CodecH265` | `-c:v libx265` |
| `TestTranscode_PresetSlow` | `-preset slow` |
| `TestTranscode_CRF18` | `-crf 18` |
| `TestTranscode_SetsOutputKey` | `job.OutputKey == "output/{id}/result.mp4"` |
| `TestTranscode_FFmpegError` | Returns wrapped error with stderr |

---

### 4.3 `internal/processor/extract_test.go`

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestExtract_DefaultArgs` | Args: `-vn`, `-acodec libmp3lame`, `-b:a 192k`, `-ar 44100`, `-ac 2`, output ends in `.mp3` |
| `TestExtract_FormatAAC` | `-acodec aac`, output ends in `.aac` |
| `TestExtract_FormatFLAC` | `-acodec flac`, output ends in `.flac`, no `-b:a` flag (lossless) |
| `TestExtract_FormatWAV` | `-acodec pcm_s16le`, output ends in `.wav`, no `-b:a` flag |
| `TestExtract_Bitrate320k` | `-b:a 320k` |
| `TestExtract_Mono` | `-ac 1` |
| `TestExtract_SampleRate48000` | `-ar 48000` |
| `TestExtract_SetsOutputKey` | `job.OutputKey == "output/{id}/result.mp3"` (extension matches format) |
| `TestExtract_FFmpegError` | Returns wrapped error with stderr |

---

### 4.4 Worker Loop Tests (in `cmd/mudra/` or `internal/worker/`)

| Test Name | What It Verifies |
|-----------|-----------------|
| `TestWorkerLoop_ProcessMessage` | Receives NATS msg → updates Redis to processing → calls processor → updates Redis to completed → ACKs msg |
| `TestWorkerLoop_Idempotency` | Receives msg for already-completed job → ACKs immediately without processing |
| `TestWorkerLoop_ProcessorError` | Processor returns error → updates Redis to failed with error message → NACKs msg |
| `TestWorkerLoop_ContextCancel` | Context cancelled → loop exits cleanly |
| `TestHeartbeat_Fires` | After 30s tick, `SET heartbeat:{id} 1 EX 60` called |
| `TestHeartbeat_StopsOnCancel` | Context cancelled → ticker stops, goroutine exits |
| `TestInProgressACK` | While processing, `msg.InProgress()` called every 30s |

---

### Phase 4 Gate
```bash
go build ./cmd/mudra && \
go test -race -count=1 -v ./internal/processor/... && \
golangci-lint run ./internal/processor/... ./cmd/mudra/...
```

---

## Phase 5 — Frontend (Vasu) Tests

### Checklist

| # | Check | Command | Expected |
|---|-------|---------|----------|
| 5.1 | Dependencies install | `cd web && npm install` | Exit 0 |
| 5.2 | TypeScript compiles | `cd web && npx tsc --noEmit` | Exit 0, zero errors |
| 5.3 | Build succeeds | `cd web && npm run build` | Exit 0, `dist/` created |
| 5.4 | Lint passes | `cd web && npm run lint` | Exit 0 |
| 5.5 | API client types match | Manual review: `client.ts` types match `docs/API.md` response shapes |
| 5.6 | SSE cleanup | Manual review: every `new EventSource()` has matching `.close()` in useEffect cleanup |
| 5.7 | No `any` types | `grep -r ": any" web/src/ --include="*.ts" --include="*.tsx"` | Zero matches |

### Manual Smoke Test (with backend running)
| # | Action | Expected |
|---|--------|----------|
| 5.8 | Open http://localhost:3000 | Submit form renders |
| 5.9 | Select "Transcode", attach video, submit | 202 response, navigates to status view |
| 5.10 | Watch status view | SSE updates: queued → processing → completed |
| 5.11 | Click download | File downloads |
| 5.12 | Go to "All Jobs" view | Table shows submitted job |
| 5.13 | Select "Overlay", no SRT attached | Submit button disabled or error shown |

### Phase 5 Gate
```bash
cd web && npm install && npx tsc --noEmit && npm run build && npm run lint
```

---

## Phase 6 — End-to-End Smoke Tests

### Script: `scripts/smoke-test.sh`

This script runs against the full `docker compose` stack. It requires a small test video file.

```bash
#!/usr/bin/env bash
set -euo pipefail

BASE_URL="http://localhost:3000"
TEST_VIDEO="scripts/testdata/sample.mp4"   # ~2MB test video
TEST_SRT="scripts/testdata/sample.srt"     # Simple SRT file
PASS=0
FAIL=0

check() {
  local name="$1" actual="$2" expected="$3"
  if [[ "$actual" == "$expected" ]]; then
    echo "  PASS: $name"
    ((PASS++))
  else
    echo "  FAIL: $name (expected=$expected, got=$actual)"
    ((FAIL++))
  fi
}

poll_status() {
  local job_id="$1" timeout="${2:-60}"
  for i in $(seq 1 "$timeout"); do
    status=$(curl -sf "$BASE_URL/api/jobs/$job_id" | jq -r '.status')
    if [[ "$status" == "completed" || "$status" == "failed" ]]; then
      echo "$status"
      return
    fi
    sleep 1
  done
  echo "timeout"
}

echo "=== E2E Smoke Tests ==="

# 1. Health check
echo "--- Health Check ---"
health=$(curl -sf "$BASE_URL/healthz" | jq -r '.status')
check "healthz returns ok" "$health" "ok"

# 2. Submit transcode job
echo "--- Transcode Job ---"
resp=$(curl -sf -X POST "$BASE_URL/api/jobs" \
  -F "job_type=transcode" \
  -F "video=@$TEST_VIDEO" \
  -w "\n%{http_code}")
http_code=$(echo "$resp" | tail -1)
body=$(echo "$resp" | head -1)
check "transcode submit returns 202" "$http_code" "202"
transcode_id=$(echo "$body" | jq -r '.job_id')
check "transcode has job_id" "$([ -n "$transcode_id" ] && echo yes)" "yes"

# 3. Poll transcode to completion
transcode_status=$(poll_status "$transcode_id" 120)
check "transcode completes" "$transcode_status" "completed"

# 4. Download transcode output
dl_code=$(curl -sf -o /dev/null -w '%{http_code}' -L "$BASE_URL/api/jobs/$transcode_id/download")
check "transcode download returns 200 (after redirect)" "$dl_code" "200"

# 5. Submit overlay job
echo "--- Overlay Job ---"
resp=$(curl -sf -X POST "$BASE_URL/api/jobs" \
  -F "job_type=overlay" \
  -F "video=@$TEST_VIDEO" \
  -F "srt=@$TEST_SRT" \
  -w "\n%{http_code}")
http_code=$(echo "$resp" | tail -1)
body=$(echo "$resp" | head -1)
check "overlay submit returns 202" "$http_code" "202"
overlay_id=$(echo "$body" | jq -r '.job_id')
overlay_status=$(poll_status "$overlay_id" 120)
check "overlay completes" "$overlay_status" "completed"

# 6. Submit extract job
echo "--- Extract Job ---"
resp=$(curl -sf -X POST "$BASE_URL/api/jobs" \
  -F "job_type=extract" \
  -F "video=@$TEST_VIDEO" \
  -w "\n%{http_code}")
http_code=$(echo "$resp" | tail -1)
body=$(echo "$resp" | head -1)
check "extract submit returns 202" "$http_code" "202"
extract_id=$(echo "$body" | jq -r '.job_id')
extract_status=$(poll_status "$extract_id" 120)
check "extract completes" "$extract_status" "completed"

# 7. List all jobs
echo "--- List Jobs ---"
total=$(curl -sf "$BASE_URL/api/jobs" | jq -r '.total')
check "list shows 3 jobs" "$total" "3"

# 8. Validation checks
echo "--- Validation ---"
bad_type=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/jobs" \
  -F "job_type=invalid" -F "video=@$TEST_VIDEO")
check "bad job_type returns 400" "$bad_type" "400"

no_video=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/jobs" \
  -F "job_type=transcode")
check "missing video returns 400" "$no_video" "400"

overlay_no_srt=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/jobs" \
  -F "job_type=overlay" -F "video=@$TEST_VIDEO")
check "overlay without srt returns 400" "$overlay_no_srt" "400"

transcode_with_srt=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/jobs" \
  -F "job_type=transcode" -F "video=@$TEST_VIDEO" -F "srt=@$TEST_SRT")
check "non-overlay with srt returns 400" "$transcode_with_srt" "400"

# 9. Metrics endpoint
echo "--- Metrics ---"
metrics_code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/metrics")
check "metrics endpoint returns 200" "$metrics_code" "200"
metrics_body=$(curl -sf "$BASE_URL/metrics")
check "metrics has jobs_submitted" "$(echo "$metrics_body" | grep -c 'chitra_jobs_submitted_total')" "1"

# 10. Get non-existent job
echo "--- Error Cases ---"
not_found=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/api/jobs/NONEXISTENT123456789012")
check "non-existent job returns 404" "$not_found" "404"

# Summary
echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="
if [[ $FAIL -gt 0 ]]; then exit 1; fi
```

### Test Data Files Required

**`scripts/testdata/sample.mp4`** — Generate a 5-second test video:
```bash
ffmpeg -y -f lavfi -i testsrc=duration=5:size=640x480:rate=30 \
  -f lavfi -i sine=frequency=440:duration=5 \
  -c:v libx264 -preset ultrafast -c:a aac -b:a 128k \
  scripts/testdata/sample.mp4
```

**`scripts/testdata/sample.srt`** — Minimal subtitle file:
```srt
1
00:00:00,000 --> 00:00:02,000
Hello World

2
00:00:02,500 --> 00:00:04,500
Testing Subtitles
```

### Phase 6 Gate
```bash
docker compose up -d --build && sleep 30 && bash scripts/smoke-test.sh && docker compose down -v
```

---

## Test Dependencies (add to go.mod)

```
# Testing
github.com/go-redis/redismock/v9        # Redis mock
github.com/nats-io/nats-server/v2       # Embedded NATS for queue tests
github.com/stretchr/testify             # assert/require helpers

# Already in deps (used in tests too)
github.com/redis/go-redis/v9
github.com/nats-io/nats.go
```

---

## Quick Reference: Which Tests Run When

| I changed... | Run these tests |
|-------------|----------------|
| `internal/job/*` | `go test ./internal/job/...` |
| `internal/storage/*` | `go test ./internal/storage/...` |
| `internal/state/*` | `go test ./internal/state/...` |
| `internal/queue/*` | `go test ./internal/queue/...` |
| `internal/api/*` | `go test ./internal/api/...` |
| `internal/metrics/*` | `go test ./internal/metrics/...` |
| `internal/processor/*` | `go test ./internal/processor/...` |
| `cmd/chitra/*` | `go build ./cmd/chitra` |
| `cmd/mudra/*` | `go build ./cmd/mudra` |
| `web/*` | `cd web && npm run build && npx tsc --noEmit` |
| Anything (pre-commit) | `go test -race ./... && golangci-lint run ./...` |
| Everything (CI) | All above + `scripts/smoke-test.sh` |
