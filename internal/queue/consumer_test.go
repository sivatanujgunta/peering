package queue

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

func TestConsume_ReceivesMessage(t *testing.T) {
	_, _, js := startTestNATS(t)

	pub, err := NewPublisher(js)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}

	consumer, err := NewConsumer(js, "transcode", 5*time.Minute)
	if err != nil {
		t.Fatalf("NewConsumer: %v", err)
	}

	// Publish a message.
	ctx := context.Background()
	if err := pub.Publish(ctx, "transcode", []byte(`{"job_id":"01ABC"}`)); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	// Consume with timeout.
	consumeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var received atomic.Bool
	go consumer.Run(consumeCtx, func(_ context.Context, msg *nats.Msg) error {
		received.Store(true)
		return msg.Ack()
	})

	// Wait for message to be processed.
	deadline := time.After(3 * time.Second)
	for {
		if received.Load() {
			break
		}
		select {
		case <-deadline:
			t.Fatal("timed out waiting for message")
		default:
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func TestConsume_ContextCancel(t *testing.T) {
	_, _, js := startTestNATS(t)

	// Stream must exist before creating consumer.
	_, err := NewPublisher(js)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}

	consumer, err := NewConsumer(js, "transcode", 5*time.Minute)
	if err != nil {
		t.Fatalf("NewConsumer: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		consumer.Run(ctx, func(_ context.Context, msg *nats.Msg) error {
			return msg.Ack()
		})
		close(done)
	}()

	// Cancel should cause Run to exit.
	cancel()

	select {
	case <-done:
		// good
	case <-time.After(3 * time.Second):
		t.Fatal("consumer did not exit after context cancel")
	}
}

func TestConsume_QueueGroup(t *testing.T) {
	_, _, js := startTestNATS(t)

	pub, err := NewPublisher(js)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}

	c1, err := NewConsumer(js, "extract", 5*time.Minute)
	if err != nil {
		t.Fatalf("NewConsumer 1: %v", err)
	}
	c2, err := NewConsumer(js, "extract", 5*time.Minute)
	if err != nil {
		t.Fatalf("NewConsumer 2: %v", err)
	}

	// Publish 2 messages.
	ctx := context.Background()
	if err := pub.Publish(ctx, "extract", []byte(`{"job_id":"01"}`)); err != nil {
		t.Fatalf("Publish 1: %v", err)
	}
	if err := pub.Publish(ctx, "extract", []byte(`{"job_id":"02"}`)); err != nil {
		t.Fatalf("Publish 2: %v", err)
	}

	// Both consumers receive a total of 2 messages (no duplicates with queue group).
	consumeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var totalReceived atomic.Int32

	handler := func(_ context.Context, msg *nats.Msg) error {
		totalReceived.Add(1)
		return msg.Ack()
	}

	go c1.Run(consumeCtx, handler)
	go c2.Run(consumeCtx, handler)

	deadline := time.After(3 * time.Second)
	for {
		if totalReceived.Load() >= 2 {
			break
		}
		select {
		case <-deadline:
			t.Fatalf("received %d messages, want 2", totalReceived.Load())
		default:
			time.Sleep(50 * time.Millisecond)
		}
	}

	// Give a moment to ensure no extra deliveries.
	time.Sleep(200 * time.Millisecond)
	if totalReceived.Load() != 2 {
		t.Errorf("received %d messages, want exactly 2", totalReceived.Load())
	}
}
