package queue

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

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

func TestPublish_Transcode(t *testing.T) {
	_, _, js := startTestNATS(t)
	ctx := context.Background()

	pub, err := NewPublisher(js)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}

	payload := map[string]string{
		"job_id":    "01ABC",
		"input_key": "input/01ABC/original.mp4",
		"job_type":  "transcode",
	}
	data, _ := json.Marshal(payload)

	if err := pub.Publish(ctx, "transcode", data); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	// Verify message landed in stream.
	info, err := js.StreamInfo("MEDIA_JOBS")
	if err != nil {
		t.Fatalf("StreamInfo: %v", err)
	}
	if info.State.Msgs != 1 {
		t.Errorf("stream msgs = %d, want 1", info.State.Msgs)
	}
}

func TestPublish_Overlay(t *testing.T) {
	_, _, js := startTestNATS(t)
	ctx := context.Background()

	pub, err := NewPublisher(js)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}

	data := []byte(`{"job_id":"02DEF","job_type":"overlay"}`)
	if err := pub.Publish(ctx, "overlay", data); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	// Verify it went to the right subject by subscribing.
	sub, err := js.PullSubscribe("JOBS.OVERLAY", "test-overlay")
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	msgs, err := sub.Fetch(1, nats.MaxWait(2*time.Second))
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("got %d msgs, want 1", len(msgs))
	}
	if string(msgs[0].Data) != string(data) {
		t.Errorf("data = %s, want %s", msgs[0].Data, data)
	}
}

func TestPublish_Extract(t *testing.T) {
	_, _, js := startTestNATS(t)
	ctx := context.Background()

	pub, err := NewPublisher(js)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}

	data := []byte(`{"job_id":"03GHI","job_type":"extract"}`)
	if err := pub.Publish(ctx, "extract", data); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	info, err := js.StreamInfo("MEDIA_JOBS")
	if err != nil {
		t.Fatalf("StreamInfo: %v", err)
	}
	if info.State.Msgs != 1 {
		t.Errorf("stream msgs = %d, want 1", info.State.Msgs)
	}
}
