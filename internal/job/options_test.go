package job

import (
	"testing"
)

func TestDefaultOverlayOptions(t *testing.T) {
	o := DefaultOverlayOptions()
	if o.FontSize != 24 {
		t.Errorf("FontSize = %d, want 24", o.FontSize)
	}
	if o.FontColor != "white" {
		t.Errorf("FontColor = %q, want %q", o.FontColor, "white")
	}
	if o.BackgroundColor != "black" {
		t.Errorf("BackgroundColor = %q, want %q", o.BackgroundColor, "black")
	}
	if o.BackgroundOpacity != 0.5 {
		t.Errorf("BackgroundOpacity = %f, want 0.5", o.BackgroundOpacity)
	}
	if o.Position != "bottom" {
		t.Errorf("Position = %q, want %q", o.Position, "bottom")
	}
}

func TestDefaultTranscodeOptions(t *testing.T) {
	o := DefaultTranscodeOptions()
	if o.Resolution != 480 {
		t.Errorf("Resolution = %d, want 480", o.Resolution)
	}
	if o.VideoCodec != "libx264" {
		t.Errorf("VideoCodec = %q, want %q", o.VideoCodec, "libx264")
	}
	if o.Preset != "fast" {
		t.Errorf("Preset = %q, want %q", o.Preset, "fast")
	}
	if o.CRF != 23 {
		t.Errorf("CRF = %d, want 23", o.CRF)
	}
	if o.AudioCodec != "aac" {
		t.Errorf("AudioCodec = %q, want %q", o.AudioCodec, "aac")
	}
}

func TestDefaultExtractOptions(t *testing.T) {
	o := DefaultExtractOptions()
	if o.Format != "mp3" {
		t.Errorf("Format = %q, want %q", o.Format, "mp3")
	}
	if o.Bitrate != "192k" {
		t.Errorf("Bitrate = %q, want %q", o.Bitrate, "192k")
	}
	if o.Channels != 2 {
		t.Errorf("Channels = %d, want 2", o.Channels)
	}
	if o.SampleRate != 44100 {
		t.Errorf("SampleRate = %d, want 44100", o.SampleRate)
	}
}

func TestOverlayOptions_ApplyDefaults(t *testing.T) {
	o := OverlayOptions{FontSize: 28}
	o.ApplyDefaults()
	if o.FontSize != 28 {
		t.Errorf("FontSize should be preserved: got %d", o.FontSize)
	}
	if o.FontColor != "white" {
		t.Errorf("FontColor should be defaulted: got %q", o.FontColor)
	}
	if o.Position != "bottom" {
		t.Errorf("Position should be defaulted: got %q", o.Position)
	}
}

func TestTranscodeOptions_ApplyDefaults(t *testing.T) {
	o := TranscodeOptions{Resolution: 720}
	o.ApplyDefaults()
	if o.Resolution != 720 {
		t.Errorf("Resolution should be preserved: got %d", o.Resolution)
	}
	if o.VideoCodec != "libx264" {
		t.Errorf("VideoCodec should be defaulted: got %q", o.VideoCodec)
	}
}

func TestExtractOptions_ApplyDefaults(t *testing.T) {
	o := ExtractOptions{Format: "flac"}
	o.ApplyDefaults()
	if o.Format != "flac" {
		t.Errorf("Format should be preserved: got %q", o.Format)
	}
	if o.Bitrate != "192k" {
		t.Errorf("Bitrate should be defaulted: got %q", o.Bitrate)
	}
}

func TestParseOverlayOptions_Partial(t *testing.T) {
	opts, err := ParseOverlayOptions(`{"font_size":28}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.FontSize != 28 {
		t.Errorf("FontSize = %d, want 28", opts.FontSize)
	}
	if opts.FontColor != "white" {
		t.Errorf("FontColor = %q, want defaulted to %q", opts.FontColor, "white")
	}
}

func TestParseOverlayOptions_Empty(t *testing.T) {
	opts, err := ParseOverlayOptions("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	d := DefaultOverlayOptions()
	if opts != d {
		t.Errorf("empty parse should equal defaults: got %+v", opts)
	}
}

func TestParseOverlayOptions_BadJSON(t *testing.T) {
	_, err := ParseOverlayOptions("{broken")
	if err == nil {
		t.Error("expected error for bad JSON")
	}
}

func TestParseTranscodeOptions(t *testing.T) {
	opts, err := ParseTranscodeOptions(`{"resolution":720,"preset":"slow"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Resolution != 720 {
		t.Errorf("Resolution = %d, want 720", opts.Resolution)
	}
	if opts.Preset != "slow" {
		t.Errorf("Preset = %q, want %q", opts.Preset, "slow")
	}
	if opts.VideoCodec != "libx264" {
		t.Errorf("VideoCodec should be defaulted: got %q", opts.VideoCodec)
	}
}

func TestParseExtractOptions(t *testing.T) {
	opts, err := ParseExtractOptions(`{"format":"flac","channels":1}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Format != "flac" {
		t.Errorf("Format = %q, want %q", opts.Format, "flac")
	}
	if opts.Channels != 1 {
		t.Errorf("Channels = %d, want 1", opts.Channels)
	}
	if opts.Bitrate != "192k" {
		t.Errorf("Bitrate should be defaulted: got %q", opts.Bitrate)
	}
}
