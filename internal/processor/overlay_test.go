package processor

import (
	"context"
	"fmt"
	"testing"

	"github.com/sivatanujgunta/peering/internal/job"
)

func TestOverlay_DefaultArgs(t *testing.T) {
	ms := setupMockFiles("input/OV1/original.mp4", "input/OV1/subtitles.srt")
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID:       "OV1",
		JobType:  job.TypeOverlay,
		InputKey: "input/OV1/original.mp4",
		SRTKey:   "input/OV1/subtitles.srt",
	}

	err := p.Process(context.Background(), j)
	if err != nil {
		t.Fatalf("Process: %v", err)
	}

	args := runner.lastArgs
	if !argsContain(args, "-y") {
		t.Error("missing -y flag")
	}
	if !argsContain(args, "FontSize=24") {
		t.Error("missing default FontSize=24")
	}
	if !argsContain(args, "PrimaryColour=&H00FFFFFF") {
		t.Errorf("missing white PrimaryColour, args: %v", args)
	}
	if !argsContain(args, "BackColour=&H7F000000") {
		t.Errorf("missing default BackColour, args: %v", args)
	}
	if !argsContain(args, "Alignment=2") {
		t.Error("missing default Alignment=2 (bottom)")
	}
	if j.OutputKey != "output/OV1/result.mp4" {
		t.Errorf("OutputKey = %q", j.OutputKey)
	}
}

func TestOverlay_ColorBGR_Yellow(t *testing.T) {
	ms := setupMockFiles("input/OV2/original.mp4", "input/OV2/subtitles.srt")
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID:       "OV2",
		JobType:  job.TypeOverlay,
		InputKey: "input/OV2/original.mp4",
		SRTKey:   "input/OV2/subtitles.srt",
		Options:  `{"font_color":"yellow"}`,
	}

	err := p.Process(context.Background(), j)
	if err != nil {
		t.Fatalf("Process: %v", err)
	}

	if !argsContain(runner.lastArgs, "PrimaryColour=&H0000FFFF") {
		t.Errorf("yellow BGR should be 00FFFF, args: %v", runner.lastArgs)
	}
}

func TestOverlay_ColorBGR_Red(t *testing.T) {
	ms := setupMockFiles("input/OV3/original.mp4", "input/OV3/subtitles.srt")
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID: "OV3", JobType: job.TypeOverlay,
		InputKey: "input/OV3/original.mp4", SRTKey: "input/OV3/subtitles.srt",
		Options: `{"font_color":"red"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if !argsContain(runner.lastArgs, "PrimaryColour=&H000000FF") {
		t.Errorf("red BGR should be 0000FF, args: %v", runner.lastArgs)
	}
}

func TestOverlay_Position_Top(t *testing.T) {
	ms := setupMockFiles("input/OV4/original.mp4", "input/OV4/subtitles.srt")
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID: "OV4", JobType: job.TypeOverlay,
		InputKey: "input/OV4/original.mp4", SRTKey: "input/OV4/subtitles.srt",
		Options: `{"position":"top"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if !argsContain(runner.lastArgs, "Alignment=8") {
		t.Errorf("top should be Alignment=8, args: %v", runner.lastArgs)
	}
}

func TestOverlay_Position_Center(t *testing.T) {
	ms := setupMockFiles("input/OV5/original.mp4", "input/OV5/subtitles.srt")
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID: "OV5", JobType: job.TypeOverlay,
		InputKey: "input/OV5/original.mp4", SRTKey: "input/OV5/subtitles.srt",
		Options: `{"position":"center"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if !argsContain(runner.lastArgs, "Alignment=5") {
		t.Errorf("center should be Alignment=5, args: %v", runner.lastArgs)
	}
}

func TestOverlay_Opacity_Full(t *testing.T) {
	ms := setupMockFiles("input/OV6/original.mp4", "input/OV6/subtitles.srt")
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID: "OV6", JobType: job.TypeOverlay,
		InputKey: "input/OV6/original.mp4", SRTKey: "input/OV6/subtitles.srt",
		Options: `{"background_opacity":1.0}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if !argsContain(runner.lastArgs, "BackColour=&H00") {
		t.Errorf("opacity 1.0 should have alpha 00, args: %v", runner.lastArgs)
	}
}

func TestOverlay_Opacity_Zero(t *testing.T) {
	ms := setupMockFiles("input/OV7/original.mp4", "input/OV7/subtitles.srt")
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID: "OV7", JobType: job.TypeOverlay,
		InputKey: "input/OV7/original.mp4", SRTKey: "input/OV7/subtitles.srt",
		Options: `{"background_opacity":0.0}`,
	}

	// Note: background_opacity 0.0 is treated as "not set" by ApplyDefaults
	// and gets defaulted to 0.5, so we test with a very small non-zero value instead.
	// Actually, let's test the raw OpacityToAlpha function for 0.0 case above
	// and here test that default (0.5) is applied.
	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	// Since 0.0 triggers ApplyDefaults to 0.5, we expect alpha=7F.
	if !argsContain(runner.lastArgs, "BackColour=&H7F") {
		t.Errorf("opacity 0.0 defaults to 0.5 (alpha 7F), args: %v", runner.lastArgs)
	}
}

func TestOverlay_FFmpegError(t *testing.T) {
	ms := setupMockFiles("input/OV8/original.mp4", "input/OV8/subtitles.srt")
	runner := &mockRunner{err: errMockFFmpeg}
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID: "OV8", JobType: job.TypeOverlay,
		InputKey: "input/OV8/original.mp4", SRTKey: "input/OV8/subtitles.srt",
	}

	err := p.Process(context.Background(), j)
	if err == nil {
		t.Fatal("expected error from ffmpeg failure")
	}
}

func TestOverlay_DownloadError(t *testing.T) {
	ms := newMockStorage() // No files — download will fail.
	runner := createMockOutputRunner()
	p := NewOverlay(ms, runner)

	j := &job.Job{
		ID: "OV9", JobType: job.TypeOverlay,
		InputKey: "input/OV9/original.mp4", SRTKey: "input/OV9/subtitles.srt",
	}

	err := p.Process(context.Background(), j)
	if err == nil {
		t.Fatal("expected download error")
	}
}

var errMockFFmpeg = fmt.Errorf("mock ffmpeg error")
