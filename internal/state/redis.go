package state

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sivatanujgunta/peering/internal/job"
)

// ErrNotFound is returned when a job does not exist in Redis.
var ErrNotFound = errors.New("job not found")

// Store manages job state in Redis.
type Store struct {
	rdb *redis.Client
}

// NewStore creates a new Redis state store.
func NewStore(rdb *redis.Client) *Store {
	return &Store{rdb: rdb}
}

// SetJob writes a new job hash and adds it to the sorted set.
func (s *Store) SetJob(ctx context.Context, j *job.Job) error {
	pipe := s.rdb.Pipeline()
	key := "job:" + j.ID

	fields := map[string]interface{}{
		"job_id":     j.ID,
		"status":     string(j.Status),
		"job_type":   string(j.JobType),
		"created_at": j.CreatedAt,
		"input_key":  j.InputKey,
	}
	if j.SRTKey != "" {
		fields["srt_key"] = j.SRTKey
	}
	if j.Options != "" {
		fields["options"] = j.Options
	}

	pipe.HSet(ctx, key, fields)
	pipe.ZAdd(ctx, "jobs", redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: j.ID,
	})

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("state.SetJob jobID=%s: %w", j.ID, err)
	}
	return nil
}

// GetJob reads a job hash from Redis.
func (s *Store) GetJob(ctx context.Context, id string) (*job.Job, error) {
	key := "job:" + id
	vals, err := s.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("state.GetJob jobID=%s: %w", id, err)
	}
	if len(vals) == 0 {
		return nil, ErrNotFound
	}
	return mapToJob(vals), nil
}

// ListJobs returns all jobs from the sorted set, newest first.
func (s *Store) ListJobs(ctx context.Context) ([]*job.Job, error) {
	ids, err := s.rdb.ZRangeArgs(ctx, redis.ZRangeArgs{
		Key:   "jobs",
		Start: 0,
		Stop:  -1,
		Rev:   true,
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("state.ListJobs: %w", err)
	}

	jobs := make([]*job.Job, 0, len(ids))
	for _, id := range ids {
		j, err := s.GetJob(ctx, id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				continue
			}
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}

// UpdateStatus updates a job's status and related fields.
func (s *Store) UpdateStatus(ctx context.Context, id string, status job.Status, fields map[string]string) error {
	key := "job:" + id
	fMap := make(map[string]interface{}, len(fields)+1)
	fMap["status"] = string(status)
	for k, v := range fields {
		fMap[k] = v
	}

	pipe := s.rdb.Pipeline()
	pipe.HSet(ctx, key, fMap)

	// Publish status change for SSE fan-out.
	event, _ := json.Marshal(fMap)
	pipe.Publish(ctx, "job:"+id+":events", string(event))

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("state.UpdateStatus jobID=%s status=%s: %w", id, status, err)
	}
	return nil
}

// SetHeartbeat sets a heartbeat key with TTL for a worker.
func (s *Store) SetHeartbeat(ctx context.Context, workerID string) error {
	key := "heartbeat:" + workerID
	if err := s.rdb.Set(ctx, key, "1", 60*time.Second).Err(); err != nil {
		return fmt.Errorf("state.SetHeartbeat workerID=%s: %w", workerID, err)
	}
	return nil
}

// Subscribe returns a channel that receives events for a specific job.
// The returned cancel function must be called to clean up the subscription.
func (s *Store) Subscribe(ctx context.Context, jobID string) (<-chan string, func(), error) {
	channel := "job:" + jobID + ":events"
	sub := s.rdb.Subscribe(ctx, channel)

	// Wait for subscription confirmation.
	if _, err := sub.Receive(ctx); err != nil {
		return nil, nil, fmt.Errorf("state.Subscribe jobID=%s: %w", jobID, err)
	}

	ch := make(chan string, 16)
	go func() {
		defer close(ch)
		msgCh := sub.Channel()
		for {
			select {
			case msg, ok := <-msgCh:
				if !ok {
					return
				}
				ch <- msg.Payload
			case <-ctx.Done():
				return
			}
		}
	}()

	cancel := func() {
		sub.Close()
	}

	return ch, cancel, nil
}

// Ping checks Redis connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.rdb.Ping(ctx).Err()
}

// Client returns the underlying Redis client for direct access if needed.
func (s *Store) Client() *redis.Client {
	return s.rdb
}

func mapToJob(m map[string]string) *job.Job {
	return &job.Job{
		ID:          m["job_id"],
		Status:      job.Status(m["status"]),
		JobType:     job.Type(m["job_type"]),
		WorkerID:    m["worker_id"],
		CreatedAt:   m["created_at"],
		StartedAt:   m["started_at"],
		CompletedAt: m["completed_at"],
		Error:       m["error"],
		InputKey:    m["input_key"],
		OutputKey:   m["output_key"],
		SRTKey:      m["srt_key"],
		Options:     m["options"],
	}
}
