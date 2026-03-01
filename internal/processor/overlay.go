package processor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sivatanujgunta/peering/internal/job"
)

// Overlay burns SRT subtitles into a video.
type Overlay struct {
	storage Storage
	runner  CommandRunner
}

// NewOverlay creates an overlay processor.
func NewOverlay(storage Storage, runner CommandRunner) *Overlay {
	return &Overlay{storage: storage, runner: runner}
}

// Process downloads video+srt, runs ffmpeg subtitles filter, uploads result.
func (p *Overlay) Process(ctx context.Context, j *job.Job) error {
	ctx, cancel := context.WithTimeout(ctx, ProcessTimeout)
	defer cancel()

	opts, err := job.ParseOverlayOptions(j.Options)
	if err != nil {
		return fmt.Errorf("overlay.Process parse options: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "mudra-overlay-*")
	if err != nil {
		return fmt.Errorf("overlay.Process create tmpdir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Download video.
	inputPath := filepath.Join(tmpDir, "input.mp4")
	if err := p.storage.Download(ctx, j.InputKey, inputPath); err != nil {
		return fmt.Errorf("overlay.Process download video: %w", err)
	}

	// Download SRT.
	srtPath := filepath.Join(tmpDir, "input.srt")
	if err := p.storage.Download(ctx, j.SRTKey, srtPath); err != nil {
		return fmt.Errorf("overlay.Process download srt: %w", err)
	}

	outputPath := filepath.Join(tmpDir, "output.mp4")

	// Build force_style string.
	forceStyle := buildForceStyle(opts)

	// Build ffmpeg args.
	vf := fmt.Sprintf("subtitles=%s:force_style='%s'", srtPath, forceStyle)
	args := []string{
		"-y",
		"-i", inputPath,
		"-vf", vf,
		outputPath,
	}

	if _, err := p.runner.Run(ctx, "ffmpeg", args...); err != nil {
		return fmt.Errorf("overlay.Process ffmpeg: %w", err)
	}

	// Upload output.
	outputKey := fmt.Sprintf("output/%s/result.mp4", j.ID)
	if err := uploadFile(ctx, p.storage, outputKey, outputPath, "video/mp4"); err != nil {
		return fmt.Errorf("overlay.Process upload: %w", err)
	}
	j.OutputKey = outputKey

	return nil
}

func buildForceStyle(opts job.OverlayOptions) string {
	// Font color — BGR.
	fontBGR := NamedColorsBGR["white"]
	if c, ok := NamedColorsBGR[opts.FontColor]; ok {
		fontBGR = c
	}
	primaryColour := fmt.Sprintf("&H00%s", fontBGR)

	// Background color — BGR with alpha.
	bgBGR := NamedColorsBGR["black"]
	if c, ok := NamedColorsBGR[opts.BackgroundColor]; ok {
		bgBGR = c
	}
	alpha := OpacityToAlpha(opts.BackgroundOpacity)
	backColour := fmt.Sprintf("&H%s%s", alpha, bgBGR)

	// Alignment.
	alignment := 2
	if a, ok := PositionAlignment[opts.Position]; ok {
		alignment = a
	}

	return fmt.Sprintf("FontSize=%d,PrimaryColour=%s,BorderStyle=3,BackColour=%s,MarginV=20,Alignment=%d",
		opts.FontSize, primaryColour, backColour, alignment)
}
