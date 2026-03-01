# /project:write-processor

You are implementing one or more ffmpeg processor(s) in `internal/processor/`.

Read these files NOW before writing anything:
1. `PROGRESS.md` — which processor(s) to implement
2. `docs/API.md` §2 — ffmpeg commands, options tables, color format, Go structs
3. `docs/STANDARDS.md` §2 — Go coding rules

## Key Implementation Notes
- Every processor uses `os.MkdirTemp` + `defer os.RemoveAll` — no exceptions
- Add `-y` flag to every ffmpeg command (non-interactive)
- Capture stderr only (`cmd.Stderr = &stderr`) — ffmpeg writes everything there
- Set `job.OutputKey` before returning — caller stores this in Redis
- For extract: output file extension = `options.Format` field (mp3/aac/flac/wav)
- For overlay: font/background colors need BGR hex conversion (see docs/API.md §2.1)

## context.WithTimeout
Always wrap ffmpeg execution with a 30-minute timeout:
```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
defer cancel()
```

## Before Marking Done
```bash
go build ./... && golangci-lint run ./internal/processor/... && go test -race ./internal/processor/
```
Update PROGRESS.md after completing each processor file.
