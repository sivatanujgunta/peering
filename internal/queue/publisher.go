package queue

import (
	"context"
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
)

// Publisher publishes job messages to NATS JetStream.
type Publisher struct {
	js nats.JetStreamContext
}

// NewPublisher creates a Publisher and ensures the MEDIA_JOBS stream exists.
func NewPublisher(js nats.JetStreamContext) (*Publisher, error) {
	_, err := js.AddStream(&nats.StreamConfig{
		Name:     "MEDIA_JOBS",
		Subjects: []string{"JOBS.*"},
		Storage:  nats.FileStorage,
	})
	if err != nil {
		return nil, fmt.Errorf("queue.NewPublisher: create stream: %w", err)
	}
	return &Publisher{js: js}, nil
}

// Publish sends a job payload to the appropriate NATS subject.
func (p *Publisher) Publish(ctx context.Context, jobType string, payload []byte) error {
	subject := "JOBS." + strings.ToUpper(jobType)
	_, err := p.js.Publish(subject, payload, nats.Context(ctx))
	if err != nil {
		return fmt.Errorf("queue.Publish subject=%s: %w", subject, err)
	}
	return nil
}
