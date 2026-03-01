package job

import (
	"encoding/json"
	"testing"
)

func TestJobStatus_Constants(t *testing.T) {
	statuses := []Status{StatusQueued, StatusProcessing, StatusCompleted, StatusFailed}
	seen := make(map[Status]bool)
	for _, s := range statuses {
		if s == "" {
			t.Error("status constant is empty string")
		}
		if seen[s] {
			t.Errorf("duplicate status: %s", s)
		}
		seen[s] = true
	}
}

func TestJobType_Constants(t *testing.T) {
	types := []Type{TypeOverlay, TypeTranscode, TypeExtract}
	seen := make(map[Type]bool)
	for _, ty := range types {
		if ty == "" {
			t.Error("type constant is empty string")
		}
		if seen[ty] {
			t.Errorf("duplicate type: %s", ty)
		}
		seen[ty] = true
	}
}

func TestIsValidType(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"overlay", true},
		{"transcode", true},
		{"extract", true},
		{"unknown", false},
		{"", false},
		{"OVERLAY", false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := IsValidType(tt.input); got != tt.want {
				t.Errorf("IsValidType(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestJob_JSONRoundTrip(t *testing.T) {
	j := NewJob(TypeTranscode, "input/abc/original.mp4")
	j.WorkerID = "mudra-transcode-1"
	j.StartedAt = "2026-03-01T12:00:00Z"
	j.CompletedAt = "2026-03-01T12:01:00Z"
	j.OutputKey = "output/abc/result.mp4"

	data, err := json.Marshal(j)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got Job
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.ID != j.ID {
		t.Errorf("ID = %q, want %q", got.ID, j.ID)
	}
	if got.Status != j.Status {
		t.Errorf("Status = %q, want %q", got.Status, j.Status)
	}
	if got.JobType != j.JobType {
		t.Errorf("JobType = %q, want %q", got.JobType, j.JobType)
	}
	if got.WorkerID != j.WorkerID {
		t.Errorf("WorkerID = %q, want %q", got.WorkerID, j.WorkerID)
	}
	if got.InputKey != j.InputKey {
		t.Errorf("InputKey = %q, want %q", got.InputKey, j.InputKey)
	}
	if got.OutputKey != j.OutputKey {
		t.Errorf("OutputKey = %q, want %q", got.OutputKey, j.OutputKey)
	}
}

func TestNewJob(t *testing.T) {
	j := NewJob(TypeOverlay, "input/xyz/original.mp4")
	if j.ID == "" {
		t.Error("ID should not be empty")
	}
	if j.Status != StatusQueued {
		t.Errorf("Status = %q, want %q", j.Status, StatusQueued)
	}
	if j.JobType != TypeOverlay {
		t.Errorf("JobType = %q, want %q", j.JobType, TypeOverlay)
	}
	if j.InputKey != "input/xyz/original.mp4" {
		t.Errorf("InputKey = %q, want %q", j.InputKey, "input/xyz/original.mp4")
	}
	if j.CreatedAt == "" {
		t.Error("CreatedAt should not be empty")
	}
}
