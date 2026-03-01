# Distributed Media Pipeline — `peering`
**Gateway:** `chitra` | **Workers:** `mudra` | **UI:** `Vasu` | **Module:** `github.com/sivatanujgunta/peering`

---

## Quick Navigation

| What you need | Go here |
|---------------|---------|
| System design, data flow, trade-offs | [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) |
| API reference, FFmpeg options, curl examples | [`docs/API.md`](docs/API.md) |
| Docker Compose, Prometheus, implementation order | [`docs/OPERATIONS.md`](docs/OPERATIONS.md) |
| Go coding rules, package contracts, linting, TS rules | [`docs/STANDARDS.md`](docs/STANDARDS.md) |
| **Current build state, next exact step** | [`PROGRESS.md`](PROGRESS.md) ← Start here |

---

## System in One Diagram

```
Browser (Vasu UI)
    │ HTTP REST + SSE
    ▼
chitra (Go/Chi gateway) ─── MinIO (object storage)
    │ NATS JetStream             ▲
    ├─ JOBS.OVERLAY  ──► mudra-overlay   │
    ├─ JOBS.TRANSCODE ─► mudra-transcode ├── ffmpeg
    └─ JOBS.EXTRACT  ──► mudra-extract   │
    │ Redis (job state + heartbeat + SSE fanout)
    ▼
Prometheus (metrics + alerts)
```

---

## Key Numbers

| Thing | Value |
|-------|-------|
| Go module | `github.com/sivatanujgunta/peering` |
| NATS stream | `MEDIA_JOBS` |
| NATS subjects | `JOBS.OVERLAY`, `JOBS.TRANSCODE`, `JOBS.EXTRACT` |
| Redis job key | `job:{ulid}` (Hash) |
| Redis job list | `jobs` (ZSET scored by Unix timestamp) |
| Redis heartbeat | `heartbeat:{workerID}` (TTL 60s) |
| Redis SSE channel | `job:{id}:events` (pub/sub) |
| MinIO bucket | `media-pipeline` |
| MinIO input path | `input/{jobID}/original.{ext}` |
| MinIO output path | `output/{jobID}/result.{ext}` |
| NATS AckWait | 5 minutes (overlay), 2 minutes (extract) |
| Heartbeat refresh | every 30s |
| SSE presigned URL TTL | 15 minutes |
| Nginx port | 3000 |
| chitra port | 8080 |

---

## AI Agent Entry Points

### Antigravity (Gemini) sessions
1. `/session-start` workflow — reads `PROGRESS.md`, orients, asks before coding
2. Skills auto-load context per task:
   - Writing chitra → `.agent/skills/api-gateway/SKILL.md`
   - Writing mudra → `.agent/skills/go-worker/SKILL.md`
   - Writing processors → `.agent/skills/ffmpeg-processor/SKILL.md`
   - Writing Vasu UI → `.agent/skills/frontend-ui/SKILL.md`

### Claude Code (`claude` in terminal) sessions
1. Reads `CLAUDE.md` automatically at session start
2. Use project slash commands:
   - `/project:implement-gateway` — chitra work
   - `/project:implement-worker` — mudra work
   - `/project:write-processor` — ffmpeg processor work

### What Each AI Is Best At
| Task | Best AI |
|------|---------|
| Architecture decisions, trade-offs, research | **Antigravity** |
| Go scaffolding, fast file creation | **Claude Code** |
| Debugging runtime errors (terminal output) | **Claude Code** |
| Writing DESIGN.md / README.md prose | **Antigravity** |
| Complex goroutine / concurrency reasoning | **Antigravity** |
| UI component code | Either |

---

## Job Types Reference

| Type | Input | Output | Key option |
|------|-------|--------|------------|
| `overlay` | video + **srt (required)** | video with burned subtitles | `font_color`, `position` |
| `transcode` | video | downscaled video | `resolution` (360/480/720/1080) |
| `extract` | video | audio file | `format` (mp3/aac/flac/wav) |

*All options are optional with sensible defaults. See `docs/API.md` §2 for full option tables.*
