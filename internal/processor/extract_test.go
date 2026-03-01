package processor

import (
	"context"
	"testing"

	"github.com/sivatanujgunta/peering/internal/job"
)

func TestExtract_DefaultArgs(t *testing.T) {
	ms := setupMockFiles("input/EX1/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX1", JobType: job.TypeExtract,
		InputKey: "input/EX1/original.mp4",
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	args := runner.lastArgs
	if !argsContain(args, "-vn") {
		t.Error("missing -vn flag")
	}
	if argValue(args, "-acodec") != "libmp3lame" {
		t.Errorf("expected -acodec libmp3lame, args: %v", args)
	}
	if argValue(args, "-b:a") != "192k" {
		t.Errorf("expected -b:a 192k, args: %v", args)
	}
	if argValue(args, "-ar") != "44100" {
		t.Errorf("expected -ar 44100, args: %v", args)
	}
	if argValue(args, "-ac") != "2" {
		t.Errorf("expected -ac 2, args: %v", args)
	}
	if outputExt(args) != ".mp3" {
		t.Errorf("output should end in .mp3, args: %v", args)
	}
	if j.OutputKey != "output/EX1/result.mp3" {
		t.Errorf("OutputKey = %q", j.OutputKey)
	}
}

func TestExtract_FormatAAC(t *testing.T) {
	ms := setupMockFiles("input/EX2/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX2", JobType: job.TypeExtract,
		InputKey: "input/EX2/original.mp4",
		Options:  `{"format":"aac"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-acodec") != "aac" {
		t.Errorf("expected -acodec aac, args: %v", runner.lastArgs)
	}
	if outputExt(runner.lastArgs) != ".aac" {
		t.Errorf("output should end in .aac")
	}
	if j.OutputKey != "output/EX2/result.aac" {
		t.Errorf("OutputKey = %q", j.OutputKey)
	}
}

func TestExtract_FormatFLAC(t *testing.T) {
	ms := setupMockFiles("input/EX3/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX3", JobType: job.TypeExtract,
		InputKey: "input/EX3/original.mp4",
		Options:  `{"format":"flac"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-acodec") != "flac" {
		t.Errorf("expected -acodec flac, args: %v", runner.lastArgs)
	}
	// FLAC is lossless — should NOT have -b:a flag.
	if argsContain(runner.lastArgs, "-b:a") {
		t.Error("lossless format should not have -b:a")
	}
	if j.OutputKey != "output/EX3/result.flac" {
		t.Errorf("OutputKey = %q", j.OutputKey)
	}
}

func TestExtract_FormatWAV(t *testing.T) {
	ms := setupMockFiles("input/EX4/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX4", JobType: job.TypeExtract,
		InputKey: "input/EX4/original.mp4",
		Options:  `{"format":"wav"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-acodec") != "pcm_s16le" {
		t.Errorf("expected -acodec pcm_s16le, args: %v", runner.lastArgs)
	}
	if argsContain(runner.lastArgs, "-b:a") {
		t.Error("lossless format should not have -b:a")
	}
}

func TestExtract_Bitrate320k(t *testing.T) {
	ms := setupMockFiles("input/EX5/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX5", JobType: job.TypeExtract,
		InputKey: "input/EX5/original.mp4",
		Options:  `{"bitrate":"320k"}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-b:a") != "320k" {
		t.Errorf("expected -b:a 320k, args: %v", runner.lastArgs)
	}
}

func TestExtract_Mono(t *testing.T) {
	ms := setupMockFiles("input/EX6/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX6", JobType: job.TypeExtract,
		InputKey: "input/EX6/original.mp4",
		Options:  `{"channels":1}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-ac") != "1" {
		t.Errorf("expected -ac 1, args: %v", runner.lastArgs)
	}
}

func TestExtract_SampleRate48000(t *testing.T) {
	ms := setupMockFiles("input/EX7/original.mp4", "")
	runner := createMockOutputRunner()
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX7", JobType: job.TypeExtract,
		InputKey: "input/EX7/original.mp4",
		Options:  `{"sample_rate":48000}`,
	}

	if err := p.Process(context.Background(), j); err != nil {
		t.Fatalf("Process: %v", err)
	}

	if argValue(runner.lastArgs, "-ar") != "48000" {
		t.Errorf("expected -ar 48000, args: %v", runner.lastArgs)
	}
}

func TestExtract_FFmpegError(t *testing.T) {
	ms := setupMockFiles("input/EX8/original.mp4", "")
	runner := &mockRunner{err: errMockFFmpeg}
	p := NewExtract(ms, runner)

	j := &job.Job{
		ID: "EX8", JobType: job.TypeExtract,
		InputKey: "input/EX8/original.mp4",
	}

	err := p.Process(context.Background(), j)
	if err == nil {
		t.Fatal("expected error")
	}
}
