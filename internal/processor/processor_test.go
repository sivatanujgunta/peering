package processor

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --- Mocks ---

type mockStorage struct {
	files     map[string][]byte
	uploaded  map[string][]byte
	presigned map[string]string
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		files:     make(map[string][]byte),
		uploaded:  make(map[string][]byte),
		presigned: make(map[string]string),
	}
}

func (m *mockStorage) Upload(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	data, _ := io.ReadAll(r)
	m.uploaded[key] = data
	return nil
}

func (m *mockStorage) Download(_ context.Context, key string, destPath string) error {
	data, ok := m.files[key]
	if !ok {
		return fmt.Errorf("mock: key not found: %s", key)
	}
	return os.WriteFile(destPath, data, 0o644)
}

type mockRunner struct {
	lastArgs []string
	err      error
	// createOutput: if set, create a file at this path when Run is called.
	createOutput bool
}

func (m *mockRunner) Run(_ context.Context, name string, args ...string) (string, error) {
	m.lastArgs = append([]string{name}, args...)
	if m.err != nil {
		return "mock stderr", m.err
	}
	// Create output file if requested (simulates ffmpeg writing output).
	if m.createOutput {
		for i, arg := range args {
			if i == len(args)-1 {
				os.WriteFile(arg, []byte("fake-output"), 0o644) //nolint:errcheck
			}
		}
	}
	return "", nil
}

// --- Helper ---

func argsContain(args []string, substring string) bool {
	for _, a := range args {
		if strings.Contains(a, substring) {
			return true
		}
	}
	return false
}

func argValue(args []string, flag string) string {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// TestOpacityToAlpha tests the alpha byte conversion.
func TestOpacityToAlpha(t *testing.T) {
	tests := []struct {
		opacity float64
		want    string
	}{
		{0.0, "FF"},
		{1.0, "00"},
		{0.5, "7F"},
	}
	for _, tt := range tests {
		got := OpacityToAlpha(tt.opacity)
		if got != tt.want {
			t.Errorf("OpacityToAlpha(%f) = %q, want %q", tt.opacity, got, tt.want)
		}
	}
}

// TestNamedColorsBGR verifies key mappings.
func TestNamedColorsBGR(t *testing.T) {
	tests := map[string]string{
		"white":  "FFFFFF",
		"yellow": "00FFFF",
		"red":    "0000FF",
	}
	for name, want := range tests {
		got, ok := NamedColorsBGR[name]
		if !ok {
			t.Errorf("missing color: %s", name)
		}
		if got != want {
			t.Errorf("color %s = %q, want %q", name, got, want)
		}
	}
}

// TestFormatCodec verifies format to codec mapping.
func TestFormatCodec(t *testing.T) {
	tests := map[string]string{
		"mp3":  "libmp3lame",
		"aac":  "aac",
		"flac": "flac",
		"wav":  "pcm_s16le",
	}
	for format, want := range tests {
		got, ok := FormatCodec[format]
		if !ok {
			t.Errorf("missing format: %s", format)
		}
		if got != want {
			t.Errorf("FormatCodec[%s] = %q, want %q", format, got, want)
		}
	}
}

// setupMockFiles creates a mock storage with video (and optionally srt) data.
func setupMockFiles(inputKey string, srtKey string) *mockStorage {
	ms := newMockStorage()
	ms.files[inputKey] = []byte("fake-video-data")
	if srtKey != "" {
		ms.files[srtKey] = []byte("1\n00:00:00,000 --> 00:00:01,000\nHello\n")
	}
	return ms
}

// createMockOutputRunner creates a runner that writes a fake output file.
func createMockOutputRunner() *mockRunner {
	return &mockRunner{createOutput: true}
}

func findLastArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[len(args)-1]
}

// Verify output file extension from the last arg.
func outputExt(args []string) string {
	last := findLastArg(args)
	return filepath.Ext(last)
}
