package processor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/sivatanujgunta/peering/internal/job"
)

// Transcode downscales video to a target resolution.
type Transcode struct {
	storage Storage
	runner  CommandRunner
}

// NewTranscode creates a transcode processor.
func NewTranscode(storage Storage, runner CommandRunner) *Transcode {
	return &Transcode{storage: storage, runner: runner}
}

// Process downloads video, runs ffmpeg scale filter, uploads result.
func (p *Transcode) Process(ctx context.Context, j *job.Job) error {
	ctx, cancel := context.WithTimeout(ctx, ProcessTimeout)
	defer cancel()

	opts, err := job.ParseTranscodeOptions(j.Options)
	if err != nil {
		return fmt.Errorf("transcode.Process parse options: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "mudra-transcode-*")
	if err != nil {
		return fmt.Errorf("transcode.Process create tmpdir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	inputPath := filepath.Join(tmpDir, "input.mp4")
	if err := p.storage.Download(ctx, j.InputKey, inputPath); err != nil {
		return fmt.Errorf("transcode.Process download: %w", err)
	}

	outputPath := filepath.Join(tmpDir, "output.mp4")

	scale := fmt.Sprintf("scale=-2:%d", opts.Resolution)
	args := []string{
		"-y",
		"-i", inputPath,
		"-vf", scale,
		"-c:v", opts.VideoCodec,
		"-preset", opts.Preset,
		"-crf", strconv.Itoa(opts.CRF),
		"-c:a", opts.AudioCodec,
		"-b:a", "128k",
		outputPath,
	}

	if _, err := p.runner.Run(ctx, "ffmpeg", args...); err != nil {
		return fmt.Errorf("transcode.Process ffmpeg: %w", err)
	}

	outputKey := fmt.Sprintf("output/%s/result.mp4", j.ID)
	if err := uploadFile(ctx, p.storage, outputKey, outputPath, "video/mp4"); err != nil {
		return fmt.Errorf("transcode.Process upload: %w", err)
	}
	j.OutputKey = outputKey

	return nil
}
