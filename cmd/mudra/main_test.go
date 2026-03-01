package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-redis/redismock/v9"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/sivatanujgunta/peering/internal/job"
	"github.com/sivatanujgunta/peering/internal/queue"
	"github.com/sivatanujgunta/peering/internal/state"
)

// mockProcessor implements processor.Processor for testing.
type mockProcessor struct {
	err       error
	outputKey string
	called    bool
}

func (m *mockProcessor) Process(_ context.Context, j *job.Job) error {
	m.called = true
	if m.err != nil {
		return m.err
	}
	if m.outputKey != "" {
		j.OutputKey = m.outputKey
	}
	return nil
}

func startTestNATS(t *testing.T) (*server.Server, *nats.Conn, nats.JetStreamContext) {
	t.Helper()
	opts := &server.Options{
		JetStream: true,
		StoreDir:  t.TempDir(),
		Port:      -1,
		Host:      "127.0.0.1",
	}
	ns, err := server.NewServer(opts)
	if err != nil {
		t.Fatalf("new nats server: %v", err)
	}
	go ns.Start()
	t.Cleanup(ns.Shutdown)
	if !ns.ReadyForConnections(5 * time.Second) {
		t.Fatal("NATS server not ready")
	}
	nc, err := nats.Connect(ns.ClientURL())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(nc.Close)
	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}
	return ns, nc, js
}

// publishAndConsume publishes a message and fetches it as a real *nats.Msg for testing.
func publishAndConsume(t *testing.T, js nats.JetStreamContext, jobType string, payload []byte) *nats.Msg {
	t.Helper()
	pub, err := queue.NewPublisher(js)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}
	if err := pub.Publish(context.Background(), jobType, payload); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	sub, err := js.PullSubscribe("JOBS."+strings.ToUpper(jobType), "test-"+jobType+"-"+job.NewID()[:6])
	if err != nil {
		t.Fatalf("PullSubscribe: %v", err)
	}
	msgs, err := sub.Fetch(1, nats.MaxWait(3*time.Second))
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("got %d msgs, want 1", len(msgs))
	}
	return msgs[0]
}

// setupMockRedis creates a redismock that allows all operations via MatchAny.
func setupMockRedis(t *testing.T) (*state.Store, redismock.ClientMock) {
	t.Helper()
	rdb, mock := redismock.NewClientMock()
	t.Cleanup(func() { rdb.Close() })
	return state.NewStore(rdb), mock
}

func TestProcessMessage_Success(t *testing.T) {
	_, _, js := startTestNATS(t)
	stateStore, mock := setupMockRedis(t)

	jm := jobMessage{
		JobID:    "TEST01",
		InputKey: "input/TEST01/original.mp4",
		JobType:  "transcode",
	}
	payload, _ := json.Marshal(jm)
	msg := publishAndConsume(t, js, "transcode", payload)

	// Idempotency check — job not found.
	mock.ExpectHGetAll("job:TEST01").SetVal(map[string]string{})

	// UpdateStatus to processing (pipeline: HSet + Publish).
	mock.Regexp().ExpectHSet("job:TEST01", "status", "processing", ".*", ".*", ".*", ".*").SetVal(3)
	mock.Regexp().ExpectPublish("job:TEST01:events", ".*").SetVal(1)

	// UpdateStatus to completed (pipeline: HSet + Publish).
	mock.Regexp().ExpectHSet("job:TEST01", "status", "completed", ".*", ".*", ".*", ".*").SetVal(3)
	mock.Regexp().ExpectPublish("job:TEST01:events", ".*").SetVal(1)

	proc := &mockProcessor{outputKey: "output/TEST01/result.mp4"}
	err := processMessage(context.Background(), msg, stateStore, proc, "mudra-transcode-abc", "transcode")
	if err != nil {
		t.Fatalf("processMessage: %v", err)
	}
	if !proc.called {
		t.Error("processor was not called")
	}
}

func TestProcessMessage_Idempotency_AlreadyCompleted(t *testing.T) {
	_, _, js := startTestNATS(t)
	stateStore, mock := setupMockRedis(t)

	jm := jobMessage{
		JobID:    "TEST02",
		InputKey: "input/TEST02/original.mp4",
		JobType:  "transcode",
	}
	payload, _ := json.Marshal(jm)
	msg := publishAndConsume(t, js, "transcode", payload)

	// GetJob returns completed — should ACK immediately without processing.
	mock.ExpectHGetAll("job:TEST02").SetVal(map[string]string{
		"job_id":   "TEST02",
		"status":   string(job.StatusCompleted),
		"job_type": "transcode",
	})

	proc := &mockProcessor{err: fmt.Errorf("should not be called")}
	err := processMessage(context.Background(), msg, stateStore, proc, "mudra-transcode-abc", "transcode")
	if err != nil {
		t.Fatalf("processMessage should succeed for idempotent job: %v", err)
	}
	if proc.called {
		t.Error("processor should not be called for already-completed job")
	}
}

func TestProcessMessage_ProcessorError_NAKs(t *testing.T) {
	_, _, js := startTestNATS(t)
	stateStore, mock := setupMockRedis(t)

	jm := jobMessage{
		JobID:    "TEST03",
		InputKey: "input/TEST03/original.mp4",
		JobType:  "overlay",
	}
	payload, _ := json.Marshal(jm)
	msg := publishAndConsume(t, js, "overlay", payload)

	// Idempotency check — not found.
	mock.ExpectHGetAll("job:TEST03").SetVal(map[string]string{})

	// UpdateStatus to processing.
	mock.Regexp().ExpectHSet("job:TEST03", "status", "processing", ".*", ".*", ".*", ".*").SetVal(3)
	mock.Regexp().ExpectPublish("job:TEST03:events", ".*").SetVal(1)

	// UpdateStatus to failed.
	mock.Regexp().ExpectHSet("job:TEST03", "status", "failed", ".*", ".*").SetVal(2)
	mock.Regexp().ExpectPublish("job:TEST03:events", ".*").SetVal(1)

	proc := &mockProcessor{err: fmt.Errorf("ffmpeg crashed")}
	err := processMessage(context.Background(), msg, stateStore, proc, "mudra-overlay-abc", "overlay")
	if err == nil {
		t.Fatal("expected error from failed processor")
	}
	if !strings.Contains(err.Error(), "ffmpeg crashed") {
		t.Errorf("error = %q, want to contain 'ffmpeg crashed'", err)
	}
}

func TestProcessMessage_BadJSON_NAKs(t *testing.T) {
	_, _, js := startTestNATS(t)
	stateStore, _ := setupMockRedis(t)

	msg := publishAndConsume(t, js, "transcode", []byte(`{invalid json`))

	proc := &mockProcessor{}
	err := processMessage(context.Background(), msg, stateStore, proc, "mudra-transcode-abc", "transcode")
	// processMessage returns msg.Nak() result for bad JSON.
	if err != nil {
		t.Fatalf("processMessage with bad JSON should NAK successfully: %v", err)
	}
	if proc.called {
		t.Error("processor should not be called for bad JSON")
	}
}
