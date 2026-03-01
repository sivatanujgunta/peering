package state

import (
	"context"
	"testing"
	"time"

	"github.com/go-redis/redismock/v9"
	"github.com/redis/go-redis/v9" //nolint:staticcheck // used by redismock
	"github.com/sivatanujgunta/peering/internal/job"
)

func newMockStore() (*Store, redismock.ClientMock) {
	db, mock := redismock.NewClientMock()
	return NewStore(db), mock
}

func TestSetJob(t *testing.T) {
	store, mock := newMockStore()
	ctx := context.Background()

	j := &job.Job{
		ID:        "01ABC",
		Status:    job.StatusQueued,
		JobType:   job.TypeTranscode,
		CreatedAt: "2026-03-01T12:00:00Z",
		InputKey:  "input/01ABC/original.mp4",
	}

	mock.ExpectHSet("job:01ABC", "job_id", "01ABC", "status", "queued", "job_type", "transcode", "created_at", "2026-03-01T12:00:00Z", "input_key", "input/01ABC/original.mp4").SetVal(5)
	mock.ExpectZAdd("jobs", redis.Z{Score: float64(time.Now().Unix()), Member: "01ABC"}).SetVal(1)

	err := store.SetJob(ctx, j)
	if err != nil {
		t.Fatalf("SetJob: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGetJob_Found(t *testing.T) {
	store, mock := newMockStore()
	ctx := context.Background()

	mock.ExpectHGetAll("job:01ABC").SetVal(map[string]string{
		"job_id":     "01ABC",
		"status":     "completed",
		"job_type":   "transcode",
		"created_at": "2026-03-01T12:00:00Z",
		"worker_id":  "mudra-1",
		"output_key": "output/01ABC/result.mp4",
	})

	j, err := store.GetJob(ctx, "01ABC")
	if err != nil {
		t.Fatalf("GetJob: %v", err)
	}
	if j.ID != "01ABC" {
		t.Errorf("ID = %q, want %q", j.ID, "01ABC")
	}
	if j.Status != job.StatusCompleted {
		t.Errorf("Status = %q, want %q", j.Status, job.StatusCompleted)
	}
	if j.OutputKey != "output/01ABC/result.mp4" {
		t.Errorf("OutputKey = %q", j.OutputKey)
	}
}

func TestGetJob_NotFound(t *testing.T) {
	store, mock := newMockStore()
	ctx := context.Background()

	mock.ExpectHGetAll("job:NOPE").SetVal(map[string]string{})

	_, err := store.GetJob(ctx, "NOPE")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestListJobs(t *testing.T) {
	store, mock := newMockStore()
	ctx := context.Background()

	mock.ExpectZRangeArgs(redis.ZRangeArgs{Key: "jobs", Start: 0, Stop: -1, Rev: true}).SetVal([]string{"02DEF", "01ABC"})
	mock.ExpectHGetAll("job:02DEF").SetVal(map[string]string{
		"job_id": "02DEF", "status": "queued", "job_type": "overlay", "created_at": "2026-03-01T13:00:00Z",
	})
	mock.ExpectHGetAll("job:01ABC").SetVal(map[string]string{
		"job_id": "01ABC", "status": "completed", "job_type": "transcode", "created_at": "2026-03-01T12:00:00Z",
	})

	jobs, err := store.ListJobs(ctx)
	if err != nil {
		t.Fatalf("ListJobs: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("len = %d, want 2", len(jobs))
	}
	if jobs[0].ID != "02DEF" {
		t.Errorf("first job ID = %q, want %q", jobs[0].ID, "02DEF")
	}
}

func TestListJobs_Empty(t *testing.T) {
	store, mock := newMockStore()
	ctx := context.Background()

	mock.ExpectZRangeArgs(redis.ZRangeArgs{Key: "jobs", Start: 0, Stop: -1, Rev: true}).SetVal([]string{})

	jobs, err := store.ListJobs(ctx)
	if err != nil {
		t.Fatalf("ListJobs: %v", err)
	}
	if len(jobs) != 0 {
		t.Errorf("len = %d, want 0", len(jobs))
	}
}

func TestUpdateStatus(t *testing.T) {
	store, mock := newMockStore()
	ctx := context.Background()

	mock.ExpectHSet("job:01ABC", "status", "processing", "worker_id", "mudra-1", "started_at", "2026-03-01T12:00:10Z").SetVal(3)
	mock.Regexp().ExpectPublish("job:01ABC:events", `.*processing.*`).SetVal(1)

	err := store.UpdateStatus(ctx, "01ABC", job.StatusProcessing, map[string]string{
		"worker_id":  "mudra-1",
		"started_at": "2026-03-01T12:00:10Z",
	})
	if err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
}

func TestSetHeartbeat(t *testing.T) {
	store, mock := newMockStore()
	ctx := context.Background()

	mock.ExpectSet("heartbeat:mudra-1", "1", 60*time.Second).SetVal("OK")

	err := store.SetHeartbeat(ctx, "mudra-1")
	if err != nil {
		t.Fatalf("SetHeartbeat: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
