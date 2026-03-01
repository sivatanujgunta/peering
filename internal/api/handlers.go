package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sivatanujgunta/peering/internal/job"
	"github.com/sivatanujgunta/peering/internal/metrics"
	"github.com/sivatanujgunta/peering/internal/state"
)

// JobStateStore defines the state operations the handler needs.
type JobStateStore interface {
	SetJob(ctx context.Context, j *job.Job) error
	GetJob(ctx context.Context, id string) (*job.Job, error)
	ListJobs(ctx context.Context) ([]*job.Job, error)
	UpdateStatus(ctx context.Context, id string, status job.Status, fields map[string]string) error
	Subscribe(ctx context.Context, jobID string) (<-chan string, func(), error)
	Ping(ctx context.Context) error
}

// JobPublisher defines the queue publish operation.
type JobPublisher interface {
	Publish(ctx context.Context, jobType string, payload []byte) error
}

// ObjectStorage defines the storage operations the handler needs.
type ObjectStorage interface {
	Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	PresignURL(ctx context.Context, key string, expiry time.Duration) (string, error)
}

// Handler holds the HTTP handler dependencies.
type Handler struct {
	state   JobStateStore
	queue   JobPublisher
	storage ObjectStorage
}

// NewHandler creates a new handler with injected dependencies.
func NewHandler(state JobStateStore, queue JobPublisher, storage ObjectStorage) *Handler {
	return &Handler{state: state, queue: queue, storage: storage}
}

// handleSubmitJob handles POST /api/jobs.
func (h *Handler) handleSubmitJob(w http.ResponseWriter, r *http.Request) {
	// Parse multipart — 64MB max.
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}

	// Validate job_type.
	jobType := r.FormValue("job_type")
	if !job.IsValidType(jobType) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid or missing job_type: %q", jobType))
		return
	}

	// Validate video file.
	videoFile, videoHeader, err := r.FormFile("video")
	if err != nil {
		writeError(w, http.StatusBadRequest, "video file is required")
		return
	}
	defer videoFile.Close()

	// Validate SRT rules.
	srtFile, srtHeader, srtErr := r.FormFile("srt")
	hasSRT := srtErr == nil
	if hasSRT {
		defer srtFile.Close()
	}

	if jobType == string(job.TypeOverlay) && !hasSRT {
		writeError(w, http.StatusBadRequest, "srt file is required for overlay jobs")
		return
	}
	if jobType != string(job.TypeOverlay) && hasSRT {
		writeError(w, http.StatusBadRequest, "srt file is only allowed for overlay jobs")
		return
	}

	// Validate options JSON if provided.
	optionsRaw := r.FormValue("options")
	if optionsRaw != "" {
		var check json.RawMessage
		if err := json.Unmarshal([]byte(optionsRaw), &check); err != nil {
			writeError(w, http.StatusBadRequest, "options must be valid JSON")
			return
		}
	}

	// Create job.
	ext := strings.ToLower(filepath.Ext(videoHeader.Filename))
	if ext == "" {
		ext = ".mp4"
	}
	j := job.NewJob(job.Type(jobType), "")
	inputKey := fmt.Sprintf("input/%s/original%s", j.ID, ext)
	j.InputKey = inputKey
	j.Options = optionsRaw

	// Upload video to MinIO.
	if err := h.storage.Upload(r.Context(), inputKey, videoFile, videoHeader.Size, videoHeader.Header.Get("Content-Type")); err != nil {
		slog.Error("upload video failed", "job_id", j.ID, "err", err)
		writeError(w, http.StatusInternalServerError, "failed to upload video")
		return
	}

	// Upload SRT if overlay.
	if hasSRT {
		srtKey := fmt.Sprintf("input/%s/subtitles.srt", j.ID)
		if err := h.storage.Upload(r.Context(), srtKey, srtFile, srtHeader.Size, "application/x-subrip"); err != nil {
			slog.Error("upload srt failed", "job_id", j.ID, "err", err)
			writeError(w, http.StatusInternalServerError, "failed to upload srt")
			return
		}
		j.SRTKey = srtKey
	}

	// Save job state.
	if err := h.state.SetJob(r.Context(), j); err != nil {
		slog.Error("save job state failed", "job_id", j.ID, "err", err)
		writeError(w, http.StatusInternalServerError, "failed to save job state")
		return
	}

	// Publish to NATS.
	payload, _ := json.Marshal(map[string]string{
		"job_id":    j.ID,
		"input_key": j.InputKey,
		"job_type":  string(j.JobType),
		"srt_key":   j.SRTKey,
		"options":   j.Options,
	})
	if err := h.queue.Publish(r.Context(), jobType, payload); err != nil {
		slog.Error("publish job failed", "job_id", j.ID, "err", err)
		writeError(w, http.StatusInternalServerError, "failed to queue job")
		return
	}

	metrics.JobsSubmitted.WithLabelValues(jobType).Inc()

	slog.Info("job submitted", "job_id", j.ID, "job_type", jobType)

	writeJSON(w, http.StatusAccepted, map[string]string{
		"job_id":     j.ID,
		"status":     string(j.Status),
		"job_type":   string(j.JobType),
		"created_at": j.CreatedAt,
		"stream_url": fmt.Sprintf("/api/jobs/%s/stream", j.ID),
	})
}

// handleGetJob handles GET /api/jobs/:id.
func (h *Handler) handleGetJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "id")

	j, err := h.state.GetJob(r.Context(), jobID)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "job not found")
			return
		}
		slog.Error("get job failed", "job_id", jobID, "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, j)
}

// handleListJobs handles GET /api/jobs.
func (h *Handler) handleListJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := h.state.ListJobs(r.Context())
	if err != nil {
		slog.Error("list jobs failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"jobs":  jobs,
		"total": len(jobs),
	})
}

// handleDownload handles GET /api/jobs/:id/download.
func (h *Handler) handleDownload(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "id")

	j, err := h.state.GetJob(r.Context(), jobID)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "job not found")
			return
		}
		slog.Error("download get job failed", "job_id", jobID, "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if j.Status != job.StatusCompleted {
		writeError(w, http.StatusConflict, fmt.Sprintf("job status is %q, not completed", j.Status))
		return
	}

	if j.OutputKey == "" {
		writeError(w, http.StatusConflict, "output not available")
		return
	}

	url, err := h.storage.PresignURL(r.Context(), j.OutputKey, 15*time.Minute)
	if err != nil {
		slog.Error("presign url failed", "job_id", jobID, "err", err)
		writeError(w, http.StatusInternalServerError, "failed to generate download url")
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

// handleHealthz handles GET /healthz.
func (h *Handler) handleHealthz(w http.ResponseWriter, r *http.Request) {
	result := map[string]string{"status": "ok"}
	statusCode := http.StatusOK

	if err := h.state.Ping(r.Context()); err != nil {
		result["redis"] = "error"
		result["status"] = "degraded"
		statusCode = http.StatusServiceUnavailable
	} else {
		result["redis"] = "ok"
	}

	writeJSON(w, statusCode, result)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data) //nolint:errcheck
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func isNotFound(err error) bool {
	return errors.Is(err, state.ErrNotFound)
}
