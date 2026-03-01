package processor

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/sivatanujgunta/peering/internal/job"
)

// Processor processes a media job (download, ffmpeg, upload).
type Processor interface {
	Process(ctx context.Context, j *job.Job) error
}

// Storage defines the object storage operations processors need.
type Storage interface {
	Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Download(ctx context.Context, key string, destPath string) error
}

// CommandRunner abstracts os/exec for testability.
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) (stderr string, err error)
}

// FormatCodec maps audio format names to ffmpeg codec names.
var FormatCodec = map[string]string{
	"mp3":  "libmp3lame",
	"aac":  "aac",
	"flac": "flac",
	"wav":  "pcm_s16le",
}

// LosslessFormats are formats that don't use bitrate.
var LosslessFormats = map[string]bool{
	"flac": true,
	"wav":  true,
}

// PositionAlignment maps position names to ASS alignment values.
var PositionAlignment = map[string]int{
	"bottom": 2,
	"center": 5,
	"top":    8,
}

// NamedColorsBGR maps color names to BGR hex for ffmpeg ASS subtitles.
// ffmpeg ASS format uses reversed BGR: &H00BBGGRR
var NamedColorsBGR = map[string]string{
	"white":   "FFFFFF",
	"black":   "000000",
	"yellow":  "00FFFF",
	"red":     "0000FF",
	"green":   "00FF00",
	"blue":    "FF0000",
	"cyan":    "FFFF00",
	"magenta": "FF00FF",
}

// OpacityToAlpha converts 0.0-1.0 opacity to ASS alpha byte (hex string).
// ASS: 0x00 = fully opaque, 0xFF = fully transparent.
func OpacityToAlpha(opacity float64) string {
	if opacity <= 0 {
		return "FF"
	}
	if opacity >= 1 {
		return "00"
	}
	alpha := int((1.0 - opacity) * 255)
	return fmt.Sprintf("%02X", alpha)
}

// ProcessTimeout is the maximum time for a single ffmpeg execution.
const ProcessTimeout = 30 * time.Minute
