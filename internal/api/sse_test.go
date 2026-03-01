package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sivatanujgunta/peering/internal/job"
)

func TestSSE_Headers(t *testing.T) {
	ms := newMockState()
	ms.jobs["SSE1"] = &job.Job{
		ID: "SSE1", Status: job.StatusCompleted, JobType: job.TypeTranscode,
	}
	h := NewHandler(ms, nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/SSE1/stream", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
	if cc := rr.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", cc)
	}
	if xab := rr.Header().Get("X-Accel-Buffering"); xab != "no" {
		t.Errorf("X-Accel-Buffering = %q, want no", xab)
	}
}

func TestSSE_AlreadyCompleted(t *testing.T) {
	ms := newMockState()
	ms.jobs["SSE2"] = &job.Job{
		ID: "SSE2", Status: job.StatusCompleted, JobType: job.TypeExtract,
	}
	h := NewHandler(ms, nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/SSE2/stream", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	body := rr.Body.String()
	if !strings.Contains(body, "event: job_update") {
		t.Error("missing job_update event")
	}
	if !strings.Contains(body, "event: done") {
		t.Error("missing done event")
	}
}

func TestSSE_JobNotFound(t *testing.T) {
	h := NewHandler(newMockState(), nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/NOPE/stream", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}
