package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sivatanujgunta/peering/internal/job"
)

// handleStreamJob handles SSE streaming for a job's status updates.
func (h *Handler) handleStreamJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "id")

	// Check if job exists and get current state.
	j, err := h.state.GetJob(r.Context(), jobID)
	if err != nil {
		if isNotFound(err) {
			http.Error(w, `{"error":"job not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("sse get job failed", "job_id", jobID, "err", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	// Set SSE headers.
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	// Send current state immediately.
	sendSSEEvent(w, flusher, "job_update", j)

	// If already terminal, send done and return.
	if j.Status == job.StatusCompleted || j.Status == job.StatusFailed {
		sendSSEDone(w, flusher)
		return
	}

	// Subscribe to Redis pub/sub for this job.
	ch, cancel, err := h.state.Subscribe(r.Context(), jobID)
	if err != nil {
		slog.Error("sse subscribe failed", "job_id", jobID, "err", err)
		return
	}
	defer cancel()

	for {
		select {
		case <-r.Context().Done():
			slog.Info("sse client disconnected", "job_id", jobID)
			return
		case payload, ok := <-ch:
			if !ok {
				return
			}
			// Parse the payload to check status.
			var update map[string]string
			if err := json.Unmarshal([]byte(payload), &update); err != nil {
				slog.Warn("sse unmarshal error", "job_id", jobID, "err", err)
				continue
			}

			// Send event.
			fmt.Fprintf(w, "event: job_update\ndata: %s\n\n", payload)
			flusher.Flush()

			// If terminal, send done and exit.
			if update["status"] == string(job.StatusCompleted) || update["status"] == string(job.StatusFailed) {
				sendSSEDone(w, flusher)
				return
			}
		}
	}
}

func sendSSEEvent(w http.ResponseWriter, flusher http.Flusher, event string, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, jsonData)
	flusher.Flush()
}

func sendSSEDone(w http.ResponseWriter, flusher http.Flusher) {
	fmt.Fprint(w, "event: done\ndata: {}\n\n")
	flusher.Flush()
}
