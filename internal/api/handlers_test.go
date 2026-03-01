package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sivatanujgunta/peering/internal/job"
	"github.com/sivatanujgunta/peering/internal/state"
)

// --- Mocks ---

type mockState struct {
	jobs map[string]*job.Job
}

func newMockState() *mockState {
	return &mockState{jobs: make(map[string]*job.Job)}
}

func (m *mockState) SetJob(_ context.Context, j *job.Job) error {
	m.jobs[j.ID] = j
	return nil
}

func (m *mockState) GetJob(_ context.Context, id string) (*job.Job, error) {
	j, ok := m.jobs[id]
	if !ok {
		return nil, state.ErrNotFound
	}
	return j, nil
}

func (m *mockState) ListJobs(_ context.Context) ([]*job.Job, error) {
	result := make([]*job.Job, 0, len(m.jobs))
	for _, j := range m.jobs {
		result = append(result, j)
	}
	return result, nil
}

func (m *mockState) UpdateStatus(_ context.Context, id string, s job.Status, fields map[string]string) error {
	j, ok := m.jobs[id]
	if !ok {
		return state.ErrNotFound
	}
	j.Status = s
	if v, ok := fields["worker_id"]; ok {
		j.WorkerID = v
	}
	return nil
}

func (m *mockState) Subscribe(_ context.Context, _ string) (<-chan string, func(), error) {
	ch := make(chan string)
	return ch, func() { close(ch) }, nil
}

func (m *mockState) Ping(_ context.Context) error { return nil }

type mockPublisher struct {
	published [][]byte
}

func (m *mockPublisher) Publish(_ context.Context, _ string, payload []byte) error {
	m.published = append(m.published, payload)
	return nil
}

type mockStorage struct {
	uploaded map[string][]byte
}

func newMockStorage() *mockStorage {
	return &mockStorage{uploaded: make(map[string][]byte)}
}

func (m *mockStorage) Upload(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	data, _ := io.ReadAll(r)
	m.uploaded[key] = data
	return nil
}

func (m *mockStorage) PresignURL(_ context.Context, key string, _ time.Duration) (string, error) {
	return "http://minio:9000/media-pipeline/" + key + "?signed=yes", nil
}

// --- Helpers ---

func createMultipart(t *testing.T, fields map[string]string, files map[string][]byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		var filename string
		if name == "video" {
			filename = "test.mp4"
		} else {
			filename = "test.srt"
		}
		part, err := writer.CreateFormFile(name, filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	writer.Close()
	return body, writer.FormDataContentType()
}

func newTestRouter(h *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Post("/api/jobs", h.handleSubmitJob)
	r.Get("/api/jobs", h.handleListJobs)
	r.Get("/api/jobs/{id}", h.handleGetJob)
	r.Get("/api/jobs/{id}/stream", h.handleStreamJob)
	r.Get("/api/jobs/{id}/download", h.handleDownload)
	r.Get("/healthz", h.handleHealthz)
	return r
}

// --- Tests ---

func TestSubmitJob_Transcode_Valid(t *testing.T) {
	ms := newMockState()
	mp := &mockPublisher{}
	mo := newMockStorage()
	h := NewHandler(ms, mp, mo)
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{"job_type": "transcode"},
		map[string][]byte{"video": []byte("fake-video-data")},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202. Body: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]string
	json.NewDecoder(rr.Body).Decode(&resp)

	if resp["job_id"] == "" {
		t.Error("missing job_id")
	}
	if resp["status"] != "queued" {
		t.Errorf("status = %q, want queued", resp["status"])
	}
	if resp["stream_url"] == "" {
		t.Error("missing stream_url")
	}
	if len(mp.published) != 1 {
		t.Errorf("published %d messages, want 1", len(mp.published))
	}
	if len(mo.uploaded) == 0 {
		t.Error("nothing uploaded to storage")
	}
}

func TestSubmitJob_Overlay_Valid(t *testing.T) {
	h := NewHandler(newMockState(), &mockPublisher{}, newMockStorage())
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{"job_type": "overlay"},
		map[string][]byte{"video": []byte("video"), "srt": []byte("1\n00:00:00,000 --> 00:00:01,000\nHello\n")},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202. Body: %s", rr.Code, rr.Body.String())
	}
}

func TestSubmitJob_MissingVideo(t *testing.T) {
	h := NewHandler(newMockState(), &mockPublisher{}, newMockStorage())
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{"job_type": "transcode"},
		map[string][]byte{},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestSubmitJob_MissingJobType(t *testing.T) {
	h := NewHandler(newMockState(), &mockPublisher{}, newMockStorage())
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{},
		map[string][]byte{"video": []byte("data")},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestSubmitJob_UnknownJobType(t *testing.T) {
	h := NewHandler(newMockState(), &mockPublisher{}, newMockStorage())
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{"job_type": "unknown"},
		map[string][]byte{"video": []byte("data")},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestSubmitJob_OverlayNoSRT(t *testing.T) {
	h := NewHandler(newMockState(), &mockPublisher{}, newMockStorage())
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{"job_type": "overlay"},
		map[string][]byte{"video": []byte("data")},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestSubmitJob_NonOverlayWithSRT(t *testing.T) {
	h := NewHandler(newMockState(), &mockPublisher{}, newMockStorage())
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{"job_type": "transcode"},
		map[string][]byte{"video": []byte("data"), "srt": []byte("srt-data")},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestSubmitJob_BadOptionsJSON(t *testing.T) {
	h := NewHandler(newMockState(), &mockPublisher{}, newMockStorage())
	router := newTestRouter(h)

	body, ct := createMultipart(t,
		map[string]string{"job_type": "transcode", "options": "{broken"},
		map[string][]byte{"video": []byte("data")},
	)

	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	req.Header.Set("Content-Type", ct)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestGetJob_Found(t *testing.T) {
	ms := newMockState()
	ms.jobs["TESTJOB1"] = &job.Job{
		ID: "TESTJOB1", Status: job.StatusCompleted, JobType: job.TypeTranscode,
	}
	h := NewHandler(ms, nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/TESTJOB1", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}

	var j job.Job
	json.NewDecoder(rr.Body).Decode(&j)
	if j.ID != "TESTJOB1" {
		t.Errorf("ID = %q", j.ID)
	}
}

func TestGetJob_NotFound(t *testing.T) {
	h := NewHandler(newMockState(), nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/NOPE", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestListJobs_HasJobs(t *testing.T) {
	ms := newMockState()
	ms.jobs["A"] = &job.Job{ID: "A", Status: job.StatusQueued, JobType: job.TypeExtract}
	ms.jobs["B"] = &job.Job{ID: "B", Status: job.StatusCompleted, JobType: job.TypeTranscode}
	h := NewHandler(ms, nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}

	var resp struct {
		Jobs  []job.Job `json:"jobs"`
		Total int       `json:"total"`
	}
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 2 {
		t.Errorf("total = %d, want 2", resp.Total)
	}
}

func TestListJobs_Empty(t *testing.T) {
	h := NewHandler(newMockState(), nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}

	var resp struct {
		Total int `json:"total"`
	}
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 0 {
		t.Errorf("total = %d, want 0", resp.Total)
	}
}

func TestDownload_Completed(t *testing.T) {
	ms := newMockState()
	ms.jobs["DL1"] = &job.Job{
		ID: "DL1", Status: job.StatusCompleted, OutputKey: "output/DL1/result.mp4",
	}
	h := NewHandler(ms, nil, newMockStorage())
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/DL1/download", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusFound {
		t.Errorf("status = %d, want 302", rr.Code)
	}
	loc := rr.Header().Get("Location")
	if loc == "" {
		t.Error("missing Location header")
	}
}

func TestDownload_NotCompleted(t *testing.T) {
	ms := newMockState()
	ms.jobs["DL2"] = &job.Job{ID: "DL2", Status: job.StatusProcessing}
	h := NewHandler(ms, nil, newMockStorage())
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/DL2/download", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rr.Code)
	}
}

func TestDownload_NotFound(t *testing.T) {
	h := NewHandler(newMockState(), nil, newMockStorage())
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/NOPE/download", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestHealthz(t *testing.T) {
	h := NewHandler(newMockState(), nil, nil)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}

	var resp map[string]string
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp["status"] != "ok" {
		t.Errorf("status = %q, want ok", resp["status"])
	}
}
