---
name: ffmpeg-processor
description: Writing the three ffmpeg processor implementations — overlay (SRT burn), transcode (downscale), extract (audio). Includes options struct handling and color format translation.
---

# Skill: FFmpeg Processors

You are implementing the three processors in `internal/processor/`.

## Context Files to Read First
1. `docs/API.md` §2 — Full ffmpeg command reference, options tables, color format, Go structs
2. `docs/STANDARDS.md` §2 — Go coding rules (especially errors + context)
3. `PROGRESS.md` — Current build state

## Files You Own
```
internal/processor/processor.go   — Processor interface + shared helpers
internal/processor/overlay.go     — SRT subtitle burn
internal/processor/transcode.go   — 480p downscale
internal/processor/extract.go     — audio extraction
internal/job/options.go           — OverlayOptions, TranscodeOptions, ExtractOptions structs
```

## Processor Interface
```go
type Processor interface {
    // Process downloads input from storage, runs ffmpeg, uploads output.
    // It sets job.OutputKey before returning on success.
    Process(ctx context.Context, job *job.Job) error
}
```

## Standard tmpDir Pattern (Use in Every Processor)
```go
tmpDir, err := os.MkdirTemp("", "mudra-*")
if err != nil {
    return fmt.Errorf("processor.Process: create tmpdir: %w", err)
}
defer os.RemoveAll(tmpDir) // always clean up

// Download input
inputPath := filepath.Join(tmpDir, "input.mp4")
if err := p.storage.Download(ctx, job.InputKey, inputPath); err != nil {
    return fmt.Errorf("processor.Process: download input: %w", err)
}

// ... run ffmpeg ...

// Upload output
outputKey := fmt.Sprintf("output/%s/result.%s", job.ID, ext)
if err := p.storage.Upload(ctx, outputKey, f, info.Size(), mimeType); err != nil {
    return fmt.Errorf("processor.Process: upload output: %w", err)
}
job.OutputKey = outputKey  // caller reads this field to store in Redis
```

## Standard ffmpeg Subprocess Pattern
```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
defer cancel()

cmd := exec.CommandContext(ctx, "ffmpeg",
    "-y",           // REQUIRED: overwrite output without interactive prompt
    "-i", inputPath,
    // ... type-specific flags ...
    outputPath,
)
var stderr bytes.Buffer
cmd.Stderr = &stderr  // ffmpeg writes ALL info to stderr, not stdout
if err := cmd.Run(); err != nil {
    return fmt.Errorf("ffmpeg: %w\nstderr: %s", err, stderr.String())
}
```

## Overlay: Color Format (Critical — Read Carefully)
```
ffmpeg uses reversed BGR hex in ASS format, not standard RGB:
  PrimaryColour (text color):    &H00{BB}{GG}{RR}   (AA is always 00 for text)
  BackColour (background box):   &H{AA}{BB}{GG}{RR}  (AA = opacity, 0x00=opaque, 0xFF=transparent)

opacity 0.5 → alpha = 0x80 (128/255)
opacity 1.0 → alpha = 0x00 (fully opaque)
opacity 0.0 → alpha = 0xFF (fully transparent)

Named color map to RGB then reverse to BGR:
  white   → FFFFFF → PrimaryColour=&H00FFFFFF
  yellow  → FFFF00 → PrimaryColour=&H0000FFFF  (note: RR and BB swap)
  red     → FF0000 → PrimaryColour=&H000000FF
```

## Overlay ffmpeg Command (force_style)
```bash
ffmpeg -y -i input.mp4 \
  -vf "subtitles=input.srt:force_style='FontSize=24,PrimaryColour=&H00FFFFFF,BorderStyle=3,BackColour=&H80000000,MarginV=20,Alignment=2'" \
  output.mp4
```
Build the `force_style` string dynamically from translated OverlayOptions.

## Transcode ffmpeg Command
```bash
ffmpeg -y -i input.mp4 \
  -vf scale=-2:{resolution} \
  -c:v {video_codec} -preset {preset} -crf {crf} \
  -c:a {audio_codec} -b:a 128k \
  output.mp4
```

## Extract ffmpeg Command
```bash
ffmpeg -y -i input.mp4 \
  -vn \
  -acodec {codec_for_format} -b:a {bitrate} \
  -ar {sample_rate} -ac {channels} \
  output.{format}
```
Format → codec map: `mp3`→`libmp3lame`, `aac`→`aac`, `flac`→`flac`, `wav`→`pcm_s16le`

## Done Criteria
```bash
go build ./...                              # compiles
golangci-lint run ./internal/processor/... # zero issues
go test -race ./internal/processor/...     # all pass
# End-to-end: submit overlay job → output file has burned subtitles
```
