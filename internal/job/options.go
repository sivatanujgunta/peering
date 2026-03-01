package job

import "encoding/json"

// OverlayOptions configures the subtitle burn-in processor.
type OverlayOptions struct {
	FontSize          int     `json:"font_size"`
	FontColor         string  `json:"font_color"`
	BackgroundColor   string  `json:"background_color"`
	BackgroundOpacity float64 `json:"background_opacity"`
	Position          string  `json:"position"`
}

// TranscodeOptions configures the video downscale processor.
type TranscodeOptions struct {
	Resolution int    `json:"resolution"`
	VideoCodec string `json:"video_codec"`
	Preset     string `json:"preset"`
	CRF        int    `json:"crf"`
	AudioCodec string `json:"audio_codec"`
}

// ExtractOptions configures the audio extraction processor.
type ExtractOptions struct {
	Format     string `json:"format"`
	Bitrate    string `json:"bitrate"`
	Channels   int    `json:"channels"`
	SampleRate int    `json:"sample_rate"`
}

// DefaultOverlayOptions returns sensible defaults for overlay processing.
func DefaultOverlayOptions() OverlayOptions {
	return OverlayOptions{
		FontSize:          24,
		FontColor:         "white",
		BackgroundColor:   "black",
		BackgroundOpacity: 0.5,
		Position:          "bottom",
	}
}

// DefaultTranscodeOptions returns sensible defaults for transcode processing.
func DefaultTranscodeOptions() TranscodeOptions {
	return TranscodeOptions{
		Resolution: 480,
		VideoCodec: "libx264",
		Preset:     "fast",
		CRF:        23,
		AudioCodec: "aac",
	}
}

// DefaultExtractOptions returns sensible defaults for audio extraction.
func DefaultExtractOptions() ExtractOptions {
	return ExtractOptions{
		Format:     "mp3",
		Bitrate:    "192k",
		Channels:   2,
		SampleRate: 44100,
	}
}

// ApplyDefaults fills zero-value fields with defaults.
func (o *OverlayOptions) ApplyDefaults() {
	d := DefaultOverlayOptions()
	if o.FontSize == 0 {
		o.FontSize = d.FontSize
	}
	if o.FontColor == "" {
		o.FontColor = d.FontColor
	}
	if o.BackgroundColor == "" {
		o.BackgroundColor = d.BackgroundColor
	}
	if o.BackgroundOpacity == 0 {
		o.BackgroundOpacity = d.BackgroundOpacity
	}
	if o.Position == "" {
		o.Position = d.Position
	}
}

// ApplyDefaults fills zero-value fields with defaults.
func (o *TranscodeOptions) ApplyDefaults() {
	d := DefaultTranscodeOptions()
	if o.Resolution == 0 {
		o.Resolution = d.Resolution
	}
	if o.VideoCodec == "" {
		o.VideoCodec = d.VideoCodec
	}
	if o.Preset == "" {
		o.Preset = d.Preset
	}
	if o.CRF == 0 {
		o.CRF = d.CRF
	}
	if o.AudioCodec == "" {
		o.AudioCodec = d.AudioCodec
	}
}

// ApplyDefaults fills zero-value fields with defaults.
func (o *ExtractOptions) ApplyDefaults() {
	d := DefaultExtractOptions()
	if o.Format == "" {
		o.Format = d.Format
	}
	if o.Bitrate == "" {
		o.Bitrate = d.Bitrate
	}
	if o.Channels == 0 {
		o.Channels = d.Channels
	}
	if o.SampleRate == 0 {
		o.SampleRate = d.SampleRate
	}
}

// ParseOverlayOptions unmarshals JSON and applies defaults.
func ParseOverlayOptions(raw string) (OverlayOptions, error) {
	opts := OverlayOptions{}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &opts); err != nil {
			return opts, err
		}
	}
	opts.ApplyDefaults()
	return opts, nil
}

// ParseTranscodeOptions unmarshals JSON and applies defaults.
func ParseTranscodeOptions(raw string) (TranscodeOptions, error) {
	opts := TranscodeOptions{}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &opts); err != nil {
			return opts, err
		}
	}
	opts.ApplyDefaults()
	return opts, nil
}

// ParseExtractOptions unmarshals JSON and applies defaults.
func ParseExtractOptions(raw string) (ExtractOptions, error) {
	opts := ExtractOptions{}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &opts); err != nil {
			return opts, err
		}
	}
	opts.ApplyDefaults()
	return opts, nil
}
