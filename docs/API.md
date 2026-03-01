# API Reference & FFmpeg Implementation
> Read this before writing any handler, processor, or API client code.

---

## 1. HTTP API Reference

### Base URL
When accessed through Nginx: `http://localhost:3000/api`
Direct to chitra: `http://localhost:8080`

### Ports
| Service | Port |
|---------|------|
| Nginx (UI + API proxy) | 3000 |
| chitra (direct) | 8080 |
| NATS | 4222 |
| Redis | 6379 |
| MinIO S3 API | 9000 |
| MinIO Console | 9001 |
| Prometheus | 9090 |

---

### POST /api/jobs — Submit a Job

```
POST /api/jobs
Content-Type: multipart/form-data

Form fields:
  job_type  string  required     "overlay" | "transcode" | "extract"
  video     file    required     Any ffmpeg-compatible video format
  srt       file    conditional  Required when job_type=overlay; rejected for other types
  options   string  optional     JSON string with job-type-specific config (see §2)

Validation rules (enforced by chitra before queuing):
  - job_type=overlay  AND srt missing  → 400 Bad Request
  - job_type!=overlay AND srt provided → 400 Bad Request
  - options JSON malformed             → 400 Bad Request
  - video field missing                → 400 Bad Request
  - unknown job_type                   → 400 Bad Request

Response: 202 Accepted
{
  "job_id":     "01JN2A4XKBMSA5BZRP1234567",
  "status":     "queued",
  "job_type":   "transcode",
  "created_at": "2026-03-01T15:51:07+05:30",
  "stream_url": "/api/jobs/01JN2A4XKBMSA5BZRP1234567/stream"
}
```

**Options field examples:**
```json
// Overlay (all optional — sensible defaults applied if omitted)
{ "font_size": 24, "font_color": "white", "background_color": "black",
  "background_opacity": 0.5, "position": "bottom" }

// Transcode (all optional)
{ "resolution": 480, "video_codec": "libx264", "preset": "fast",
  "crf": 23, "audio_codec": "aac" }

// Extract (all optional)
{ "format": "mp3", "bitrate": "192k", "channels": 2, "sample_rate": 44100 }
```

---

### GET /api/jobs/:id — Get Job Status

```
GET /api/jobs/:id

Response: 200 OK
{
  "job_id":       "01JN2A4XKBMSA5BZRP1234567",
  "status":       "completed",          // queued|processing|completed|failed
  "job_type":     "transcode",
  "worker_id":    "mudra-transcode-abc123",
  "created_at":   "2026-03-01T15:51:07+05:30",
  "started_at":   "2026-03-01T15:51:10+05:30",
  "completed_at": "2026-03-01T15:51:45+05:30",
  "error":        null
}

Error responses:
  404 Not Found  — job_id does not exist
  500            — Redis unreachable
```

---

### GET /api/jobs/:id/stream — SSE Real-Time Status

```
GET /api/jobs/:id/stream
Accept: text/event-stream

Response: 200 OK (streaming, keep-alive)
event: job_update
data: {"status":"processing","worker_id":"mudra-transcode-abc123"}

event: job_update
data: {"status":"completed","completed_at":"2026-03-01T15:51:45+05:30"}

event: done
data: {}
[connection closes]
```

**Client usage (TypeScript):**
```typescript
const es = new EventSource(`/api/jobs/${jobId}/stream`);
es.addEventListener('job_update', (e) => {
  const update = JSON.parse(e.data);
  setStatus(update.status);
  if (update.status === 'completed' || update.status === 'failed') es.close();
});
es.addEventListener('done', () => es.close());
```

**Implementation note:** SSE handler subscribes to Redis pub/sub channel `job:{id}:events`. The mudra worker publishes to this channel after each Redis state update. The SSE handler fans out to all connected clients watching that job.

---

### GET /api/jobs/:id/download — Download Output

```
GET /api/jobs/:id/download

Response: 302 Found
Location: http://minio:9000/media-pipeline/output/{jobID}/result.{ext}?X-Amz-Signature=...
(MinIO presigned URL, valid 15 minutes)

Error responses:
  404 — job not found or not yet completed
  409 — job exists but status is not "completed"
```

**Note:** The `{ext}` in the output key is stored in the Redis job hash as `output_key` by the worker after processing. The download handler reads this field — it does NOT hardcode `.mp4`.

---

### GET /api/jobs — List All Jobs

```
GET /api/jobs

Response: 200 OK
{
  "jobs": [
    { "job_id": "...", "status": "completed", "job_type": "transcode",
      "created_at": "...", "completed_at": "..." },
    { "job_id": "...", "status": "processing", "job_type": "overlay",
      "created_at": "...", "started_at": "..." }
  ],
  "total": 2
}
```

**Implementation:** Jobs stored in Redis ZSET `jobs` scored by Unix timestamp. `ZREVRANGE jobs 0 -1` returns all jobs newest-first. Each job detail fetched from `job:{id}` hash.

---

### GET /healthz — Health Check

```
GET /healthz

Response: 200 OK
{ "status": "ok", "redis": "ok", "nats": "ok", "minio": "ok" }

Or: 503 Service Unavailable if any dependency is down
```

---

### GET /metrics — Prometheus Metrics

```
GET /metrics
(standard Prometheus text format)
```

See `docs/OPERATIONS.md` for full metric definitions.

---

## 2. FFmpeg Processor Reference

### 2.1 Overlay — Burn SRT Subtitles into Video

**Required inputs:** `video` file + `srt` subtitle file (both mandatory, validated before queuing)

ffmpeg uses the `subtitles` filter which converts SRT → ASS format internally. `force_style` overrides ASS rendering.

**Default command:**
```bash
ffmpeg -y -i input.mp4 \
  -vf "subtitles=input.srt:force_style='FontSize=24,PrimaryColour=&H00FFFFFF,BorderStyle=3,BackColour=&H80000000,MarginV=20,Alignment=2'" \
  output.mp4
```

**Configurable options:**

| Field | Type | Default | ffmpeg mapping | Notes |
|-------|------|---------|---------------|-------|
| `font_size` | int | `24` | `FontSize=N` | pixels |
| `font_color` | string | `"white"` | `PrimaryColour=&H00BBGGRR` | ffmpeg uses **reversed BGR** hex — Go must translate |
| `background_color` | string | `"black"` | `BackColour=&HAABBGGRR` | color of subtitle box |
| `background_opacity` | float64 | `0.5` | alpha byte in `BackColour` | 0.0=transparent, 1.0=opaque; `0x80`=50% |
| `position` | string | `"bottom"` | `Alignment=N` | `"bottom"`→2, `"center"`→5, `"top"`→8 |

**Color translation table (Go must implement):**
```go
var namedColors = map[string]string{
    "white":   "FFFFFF", "black":  "000000", "yellow": "FFFF00",
    "red":     "0000FF", "green":  "00FF00", "blue":   "FF0000",
    "cyan":    "FFFF00", "magenta":"FF00FF",
}
// ffmpeg BGR: PrimaryColour=&H00{BB}{GG}{RR}
// opacity 0.5 → 0x80 → BackColour=&H80{BB}{GG}{RR}
```

**Output:** `.mp4` with permanently burned-in subtitles

---

### 2.2 Transcode — Downscale Video

**Required inputs:** `video` file only

**Default command (480p):**
```bash
ffmpeg -y -i input.mp4 \
  -vf scale=-2:480 \
  -c:v libx264 -preset fast -crf 23 \
  -c:a aac -b:a 128k \
  output.mp4
```

**Configurable options:**

| Field | Type | Default | ffmpeg mapping | Notes |
|-------|------|---------|---------------|-------|
| `resolution` | int | `480` | `-vf scale=-2:N` | Allowed: 360, 480, 720, 1080. `-2` preserves aspect ratio and ensures even width |
| `video_codec` | string | `"libx264"` | `-c:v VALUE` | `"libx264"` (H.264) or `"libx265"` (H.265, smaller files, slower) |
| `preset` | string | `"fast"` | `-preset VALUE` | `ultrafast`/`fast`/`medium`/`slow` — speed vs file size tradeoff |
| `crf` | int | `23` | `-crf N` | 0–51; lower = better quality + larger file; 23 = visually lossless |
| `audio_codec` | string | `"aac"` | `-c:a VALUE` | `"aac"` preferred for mp4; `"libmp3lame"` also valid |

**Output:** `.mp4` at target resolution

---

### 2.3 Extract — Audio to File

**Required inputs:** `video` file only

**Default command (MP3, 192kbps, stereo):**
```bash
ffmpeg -y -i input.mp4 \
  -vn \
  -acodec libmp3lame -b:a 192k \
  -ar 44100 -ac 2 \
  output.mp3
```

**Configurable options:**

| Field | Type | Default | ffmpeg mapping | Notes |
|-------|------|---------|---------------|-------|
| `format` | string | `"mp3"` | output extension + `-acodec` | `"mp3"`→`libmp3lame`, `"aac"`→`aac`, `"flac"`→`flac`, `"wav"`→`pcm_s16le` |
| `bitrate` | string | `"192k"` | `-b:a VALUE` | e.g. `"128k"`, `"192k"`, `"320k"`. Ignored for lossless (flac, wav) |
| `channels` | int | `2` | `-ac N` | `1`=mono, `2`=stereo |
| `sample_rate` | int | `44100` | `-ar N` | `44100` or `48000` Hz |

**⚠ Output key is dynamic:** `output/{jobID}/result.{format}` — the worker stores the resolved output key in Redis `output_key` field. The download handler reads this field; never hardcode `.mp3`.

**Why `-vn`:** Explicitly strips video streams. Without it, some containers require a video stream and ffmpeg errors.

---

### 2.4 Go Options Structs

```go
// internal/job/options.go

type OverlayOptions struct {
    FontSize          int     `json:"font_size"`          // default: 24
    FontColor         string  `json:"font_color"`         // default: "white"
    BackgroundColor   string  `json:"background_color"`   // default: "black"
    BackgroundOpacity float64 `json:"background_opacity"` // default: 0.5
    Position          string  `json:"position"`           // default: "bottom"
}

type TranscodeOptions struct {
    Resolution int    `json:"resolution"`  // default: 480
    VideoCodec string `json:"video_codec"` // default: "libx264"
    Preset     string `json:"preset"`      // default: "fast"
    CRF        int    `json:"crf"`         // default: 23
    AudioCodec string `json:"audio_codec"` // default: "aac"
}

type ExtractOptions struct {
    Format     string `json:"format"`      // default: "mp3"
    Bitrate    string `json:"bitrate"`     // default: "192k"
    Channels   int    `json:"channels"`    // default: 2
    SampleRate int    `json:"sample_rate"` // default: 44100
}

func DefaultOverlayOptions() OverlayOptions {
    return OverlayOptions{FontSize: 24, FontColor: "white",
        BackgroundColor: "black", BackgroundOpacity: 0.5, Position: "bottom"}
}
func DefaultTranscodeOptions() TranscodeOptions {
    return TranscodeOptions{Resolution: 480, VideoCodec: "libx264",
        Preset: "fast", CRF: 23, AudioCodec: "aac"}
}
func DefaultExtractOptions() ExtractOptions {
    return ExtractOptions{Format: "mp3", Bitrate: "192k", Channels: 2, SampleRate: 44100}
}
```

The `options` JSON string from the multipart form is unmarshalled into the struct. Missing fields = zero values → `ApplyDefaults()` fills them before ffmpeg call.

---

### 2.5 Go Subprocess Pattern (All Processors)

```go
// Standard pattern — use this in every processor
ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
defer cancel()

tmpDir, err := os.MkdirTemp("", "mudra-*")
if err != nil {
    return fmt.Errorf("processor.Process: create tmpdir: %w", err)
}
defer os.RemoveAll(tmpDir) // always clean up, even on panic

cmd := exec.CommandContext(ctx, "ffmpeg",
    "-y",         // overwrite output without interactive prompt — REQUIRED
    "-i", inputPath,
    // ... job-type-specific flags built from options struct ...
    outputPath,
)
// ffmpeg writes ALL progress/error info to stderr, not stdout
var stderr bytes.Buffer
cmd.Stderr = &stderr
if err := cmd.Run(); err != nil {
    return fmt.Errorf("ffmpeg failed: %w\nstderr: %s", err, stderr.String())
}
```

---

## 3. curl Demo Examples

```bash
# Submit a transcode job
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=transcode" \
  -F "video=@/path/to/input.mp4"

# Submit a transcode job with custom options
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=transcode" \
  -F "video=@/path/to/input.mp4" \
  -F 'options={"resolution":720,"preset":"medium","crf":20}'

# Submit an overlay job (SRT required)
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=overlay" \
  -F "video=@/path/to/input.mp4" \
  -F "srt=@/path/to/subtitles.srt" \
  -F 'options={"font_size":28,"font_color":"yellow","position":"bottom"}'

# Submit an extract job
curl -X POST http://localhost:3000/api/jobs \
  -F "job_type=extract" \
  -F "video=@/path/to/input.mp4" \
  -F 'options={"format":"flac","channels":1}'

# Poll status
curl http://localhost:3000/api/jobs/01JN2A...

# Stream live status (SSE — works in terminal)
curl -N http://localhost:3000/api/jobs/01JN2A.../stream

# Download result (follows presigned redirect)
curl -L http://localhost:3000/api/jobs/01JN2A.../download -o result.mp4

# List all jobs
curl http://localhost:3000/api/jobs

# Health check
curl http://localhost:3000/healthz
```
