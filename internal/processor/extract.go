package processor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/sivatanujgunta/peering/internal/job"
)

// Extract pulls audio from a video file.
type Extract struct {
	storage Storage
	runner  CommandRunner
}

// NewExtract creates an extract processor.
func NewExtract(storage Storage, runner CommandRunner) *Extract {
	return &Extract{storage: storage, runner: runner}
}

// Process downloads video, runs ffmpeg audio extraction, uploads result.
func (p *Extract) Process(ctx context.Context, j *job.Job) error {
	ctx, cancel := context.WithTimeout(ctx, ProcessTimeout)
	defer cancel()

	opts, err := job.ParseExtractOptions(j.Options)
	if err != nil {
		return fmt.Errorf("extract.Process parse options: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "mudra-extract-*")
	if err != nil {
		return fmt.Errorf("extract.Process create tmpdir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	inputPath := filepath.Join(tmpDir, "input.mp4")
	if err := p.storage.Download(ctx, j.InputKey, inputPath); err != nil {
		return fmt.Errorf("extract.Process download: %w", err)
	}

	outputPath := filepath.Join(tmpDir, "output."+opts.Format)

	codec, ok := FormatCodec[opts.Format]
	if !ok {
		return fmt.Errorf("extract.Process unsupported format: %s", opts.Format)
	}

	args := []string{
		"-y",
		"-i", inputPath,
		"-vn",
		"-acodec", codec,
	}

	// Only add bitrate for lossy formats.
	if !LosslessFormats[opts.Format] {
		args = append(args, "-b:a", opts.Bitrate)
	}

	args = append(args,
		"-ar", strconv.Itoa(opts.SampleRate),
		"-ac", strconv.Itoa(opts.Channels),
		outputPath,
	)

	if _, err := p.runner.Run(ctx, "ffmpeg", args...); err != nil {
		return fmt.Errorf("extract.Process ffmpeg: %w", err)
	}

	contentType := "audio/mpeg"
	switch opts.Format {
	case "aac":
		contentType = "audio/aac"
	case "flac":
		contentType = "audio/flac"
	case "wav":
		contentType = "audio/wav"
	}

	outputKey := fmt.Sprintf("output/%s/result.%s", j.ID, opts.Format)
	if err := uploadFile(ctx, p.storage, outputKey, outputPath, contentType); err != nil {
		return fmt.Errorf("extract.Process upload: %w", err)
	}
	j.OutputKey = outputKey

	return nil
}
