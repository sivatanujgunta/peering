package processor

import (
	"context"
	"testing"

	"github.com/sivatanujgunta/peering/internal/job"
)

func TestTranscode_DefaultArgs(t *testing.T) {
	ms := setupMockFiles("input/TC1/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewTranscode(ms, runner)

	j := &job.Job{
		ID: "TC1", JobType: job.TypeTranscode,
		InputKey: "input/TC1/original.mp4",
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	args := runner.lastArgs
	if argValue(args, "-vf") != "scale=-2:480" {
		t.Errorf("missing scale=-2:480, args: %v", args)
	}
	if argValue(args, "-c:v") != "libx264" {
		t.Errorf("missing -c:v libx264, args: %v", args)
	}
	if argValue(args, "-preset") != "fast" {
		t.Errorf("missing -preset fast, args: %v", args)
	}
	if argValue(args, "-crf") != "23" {
		t.Errorf("missing -crf 23, args: %v", args)
	}
	if argValue(args, "-c:a") != "aac" {
		t.Errorf("missing -c:a aac, args: %v", args)
	}
	if j.OutputKey != "output/TC1/result.mp4" {
		t.Errorf("OutputKey = %q", j.OutputKey)
	}
}

func TestTranscode_Resolution720(t *testing.T) {
	ms := setupMockFiles("input/TC2/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewTranscode(ms, runner)

	j := &job.Job{
		ID: "TC2", JobType: job.TypeTranscode,
		InputKey: "input/TC2/original.mp4",
		Options:  `{"resolution":720}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-vf") != "scale=-2:720" {
		t.Errorf("expected scale=-2:720, args: %v", runner.lastArgs)
	}
}

func TestTranscode_CodecH265(t *testing.T) {
	ms := setupMockFiles("input/TC3/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewTranscode(ms, runner)

	j := &job.Job{
		ID: "TC3", JobType: job.TypeTranscode,
		InputKey: "input/TC3/original.mp4",
		Options:  `{"video_codec":"libx265"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-c:v") != "libx265" {
		t.Errorf("expected -c:v libx265, args: %v", runner.lastArgs)
	}
}

func TestTranscode_PresetSlow(t *testing.T) {
	ms := setupMockFiles("input/TC4/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewTranscode(ms, runner)

	j := &job.Job{
		ID: "TC4", JobType: job.TypeTranscode,
		InputKey: "input/TC4/original.mp4",
		Options:  `{"preset":"slow"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-preset") != "slow" {
		t.Errorf("expected -preset slow, args: %v", runner.lastArgs)
	}
}

func TestTranscode_FFmpegError(t *testing.T) {
	ms := setupMockFiles("input/TC5/original.mp4", "")
	runner := &mockRunner{err: errMockFFmpeg}
	p := NewTranscode(ms, runner)

	j := &job.Job{
		ID: "TC5", JobType: job.TypeTranscode,
		InputKey: "input/TC5/original.mp4",
	}

	err := p.Process(context.Background(), j)
	if err == nil {
		t.Fatal("expected error")
	}
}
