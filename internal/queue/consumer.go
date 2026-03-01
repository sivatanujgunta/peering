package queue

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

// MessageHandler is called for each consumed message.
type MessageHandler func(ctx context.Context, msg *nats.Msg) error

// Consumer pulls messages from a NATS JetStream subject.
type Consumer struct {
	sub        *nats.Subscription
	workerType string
}

// NewConsumer creates a durable pull consumer for the given worker type.
func NewConsumer(js nats.JetStreamContext, workerType string, ackWait time.Duration) (*Consumer, error) {
	subject := "JOBS." + strings.ToUpper(workerType)
	consumerName := "mudra-" + workerType

	sub, err := js.PullSubscribe(
		subject,
		consumerName,
		nats.AckWait(ackWait),
		nats.MaxDeliver(5),
	)
	if err != nil {
		return nil, fmt.Errorf("queue.NewConsumer subject=%s: %w", subject, err)
	}
	return &Consumer{sub: sub, workerType: workerType}, nil
}

// Run pulls messages in a loop until ctx is cancelled. Calls handler for each message.
func (c *Consumer) Run(ctx context.Context, handler MessageHandler) {
	for {
		select {
		case <-ctx.Done():
			slog.Info("consumer stopping", "worker_type", c.workerType)
			return
		default:
		}

		msgs, err := c.sub.Fetch(1, nats.Context(ctx))
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("consumer fetch error", "worker_type", c.workerType, "err", err)
			continue
		}

		for _, msg := range msgs {
			if err := handler(ctx, msg); err != nil {
				slog.Error("message handler failed", "worker_type", c.workerType, "err", err)
			}
		}
	}
}
