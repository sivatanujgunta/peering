package job

import "time"

// Status represents a job's lifecycle state.
type Status string

const (
	StatusQueued     Status = "queued"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
)

// Type represents the kind of media processing job.
type Type string

const (
	TypeOverlay   Type = "overlay"
	TypeTranscode Type = "transcode"
	TypeExtract   Type = "extract"
)

// ValidTypes is the set of accepted job types.
var ValidTypes = map[Type]bool{
	TypeOverlay:   true,
	TypeTranscode: true,
	TypeExtract:   true,
}

// IsValidType returns true if the given string is a known job type.
func IsValidType(t string) bool {
	return ValidTypes[Type(t)]
}

// Job is the core domain object representing a media processing job.
type Job struct {
	ID          string `json:"job_id"`
	Status      Status `json:"status"`
	JobType     Type   `json:"job_type"`
	WorkerID    string `json:"worker_id,omitempty"`
	CreatedAt   string `json:"created_at"`
	StartedAt   string `json:"started_at,omitempty"`
	CompletedAt string `json:"completed_at,omitempty"`
	Error       string `json:"error,omitempty"`
	InputKey    string `json:"input_key,omitempty"`
	OutputKey   string `json:"output_key,omitempty"`
	SRTKey      string `json:"srt_key,omitempty"`
	Options     string `json:"options,omitempty"`
}

// NewJob creates a job in queued state with a new ULID.
func NewJob(jobType Type, inputKey string) *Job {
	return &Job{
		ID:        NewID(),
		Status:    StatusQueued,
		JobType:   jobType,
		InputKey:  inputKey,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
}
