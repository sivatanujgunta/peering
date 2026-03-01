package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"github.com/sivatanujgunta/peering/internal/job"
	"github.com/sivatanujgunta/peering/internal/metrics"
	"github.com/sivatanujgunta/peering/internal/processor"
	"github.com/sivatanujgunta/peering/internal/queue"
	"github.com/sivatanujgunta/peering/internal/state"
	"github.com/sivatanujgunta/peering/internal/storage"

	"net/http"
)

type config struct {
	WorkerType    string        `env:"WORKER_TYPE,required"`
	RedisAddr     string        `env:"REDIS_ADDR"       envDefault:"localhost:6379"`
	NATSAddr      string        `env:"NATS_ADDR"        envDefault:"nats://localhost:4222"`
	NATSAckWait   time.Duration `env:"NATS_ACK_WAIT"    envDefault:"5m"`
	MinIOEndpoint string        `env:"MINIO_ENDPOINT"   envDefault:"localhost:9000"`
	MinIOAccess   string        `env:"MINIO_ACCESS_KEY"  envDefault:"minioadmin"`
	MinIOSecret   string        `env:"MINIO_SECRET_KEY"  envDefault:"minioadmin"`
	MinIOBucket   string        `env:"MINIO_BUCKET"      envDefault:"media-pipeline"`
	MinIOUseSSL   bool          `env:"MINIO_USE_SSL"     envDefault:"false"`
	MetricsPort   string        `env:"METRICS_PORT"      envDefault:"8081"`
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := env.ParseAs[config]()
	if err != nil {
		return fmt.Errorf("run parse config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	workerID := "mudra-" + cfg.WorkerType + "-" + job.NewID()[:8]
	slog.Info("mudra starting", "worker_type", cfg.WorkerType, "worker_id", workerID)

	// Redis.
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("run redis ping: %w", err)
	}
	defer rdb.Close()
	stateStore := state.NewStore(rdb)

	// NATS.
	nc, err := nats.Connect(cfg.NATSAddr)
	if err != nil {
		return fmt.Errorf("run nats connect: %w", err)
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		return fmt.Errorf("run jetstream: %w", err)
	}

	// Ensure stream exists (publisher creates it, but in case mudra starts first).
	_, err = queue.NewPublisher(js)
	if err != nil {
		return fmt.Errorf("run publisher: %w", err)
	}

	consumer, err := queue.NewConsumer(js, cfg.WorkerType, cfg.NATSAckWait)
	if err != nil {
		return fmt.Errorf("run consumer: %w", err)
	}

	// MinIO.
	storageClient, err := storage.New(ctx, storage.Config{
		Endpoint:  cfg.MinIOEndpoint,
		AccessKey: cfg.MinIOAccess,
		SecretKey: cfg.MinIOSecret,
		Bucket:    cfg.MinIOBucket,
		UseSSL:    cfg.MinIOUseSSL,
	})
	if err != nil {
		return fmt.Errorf("run minio: %w", err)
	}

	// Select processor.
	runner := &processor.ExecRunner{}
	var proc processor.Processor
	switch cfg.WorkerType {
	case "overlay":
		proc = processor.NewOverlay(storageClient, runner)
	case "transcode":
		proc = processor.NewTranscode(storageClient, runner)
	case "extract":
		proc = processor.NewExtract(storageClient, runner)
	default:
		return fmt.Errorf("run unknown WORKER_TYPE: %s", cfg.WorkerType)
	}

	// Start metrics server.
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	metricsSrv := &http.Server{
		Addr:         ":" + cfg.MetricsPort,
		Handler:      metricsMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	go func() {
		if err := metricsSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("metrics server failed", "err", err)
		}
	}()

	// Start heartbeat.
	startHeartbeat(ctx, stateStore, workerID)

	// Consume and process.
	slog.Info("mudra consuming", "worker_type", cfg.WorkerType, "worker_id", workerID)
	consumer.Run(ctx, func(msgCtx context.Context, msg *nats.Msg) error {
		return processMessage(msgCtx, msg, stateStore, proc, workerID, cfg.WorkerType)
	})

	slog.Info("mudra shutting down", "worker_id", workerID)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	metricsSrv.Shutdown(shutdownCtx) //nolint:errcheck
	return nil
}

type jobMessage struct {
	JobID    string `json:"job_id"`
	InputKey string `json:"input_key"`
	JobType  string `json:"job_type"`
	SRTKey   string `json:"srt_key"`
	Options  string `json:"options"`
}

func processMessage(ctx context.Context, msg *nats.Msg, stateStore *state.Store, proc processor.Processor, workerID, workerType string) error {
	var jm jobMessage
	if err := json.Unmarshal(msg.Data, &jm); err != nil {
		slog.Error("unmarshal message failed", "err", err)
		return msg.Nak() //nolint:errcheck
	}

	slog.Info("processing job", "job_id", jm.JobID, "worker_id", workerID)

	// Idempotency: if already completed, just ACK.
	existing, err := stateStore.GetJob(ctx, jm.JobID)
	if err == nil && existing.Status == job.StatusCompleted {
		slog.Info("job already completed, skipping", "job_id", jm.JobID)
		return msg.Ack()
	}

	// Update status to processing.
	if err := stateStore.UpdateStatus(ctx, jm.JobID, job.StatusProcessing, map[string]string{
		"worker_id":  workerID,
		"started_at": time.Now().Format(time.RFC3339),
	}); err != nil {
		slog.Error("update status failed", "job_id", jm.JobID, "err", err)
	}

	// Start in-progress ACK ticker.
	processingDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				msg.InProgress() //nolint:errcheck
			case <-processingDone:
				return
			}
		}
	}()

	// Build job for processor.
	j := &job.Job{
		ID:       jm.JobID,
		JobType:  job.Type(jm.JobType),
		InputKey: jm.InputKey,
		SRTKey:   jm.SRTKey,
		Options:  jm.Options,
	}

	metrics.JobsInFlight.WithLabelValues(workerID, workerType).Set(1)
	start := time.Now()

	// Run processor.
	procErr := proc.Process(ctx, j)
	close(processingDone)

	duration := time.Since(start).Seconds()
	metrics.JobsInFlight.WithLabelValues(workerID, workerType).Set(0)
	metrics.ProcessingDuration.WithLabelValues(workerType).Observe(duration)

	if procErr != nil {
		slog.Error("processing failed", "job_id", jm.JobID, "err", procErr)
		metrics.JobsProcessed.WithLabelValues(workerType, "failed").Inc()
		stateStore.UpdateStatus(ctx, jm.JobID, job.StatusFailed, map[string]string{ //nolint:errcheck
			"error": procErr.Error(),
		})
		msg.NakWithDelay(30 * time.Second) //nolint:errcheck
		return procErr
	}

	// Success.
	if err := stateStore.UpdateStatus(ctx, jm.JobID, job.StatusCompleted, map[string]string{
		"completed_at": time.Now().Format(time.RFC3339),
		"output_key":   j.OutputKey,
	}); err != nil {
		slog.Error("update completed status failed", "job_id", jm.JobID, "err", err)
	}

	metrics.JobsProcessed.WithLabelValues(workerType, "completed").Inc()
	metrics.WorkerHeartbeat.WithLabelValues(workerID).SetToCurrentTime()

	slog.Info("job completed", "job_id", jm.JobID, "duration_s", duration, "output_key", j.OutputKey)
	return msg.Ack()
}

func startHeartbeat(ctx context.Context, stateStore *state.Store, workerID string) {
	// Set initial heartbeat.
	stateStore.SetHeartbeat(ctx, workerID) //nolint:errcheck

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				stateStore.SetHeartbeat(ctx, workerID) //nolint:errcheck
				metrics.WorkerHeartbeat.WithLabelValues(workerID).SetToCurrentTime()
			case <-ctx.Done():
				slog.Info("heartbeat stopped", "worker_id", workerID)
				return
			}
		}
	}()
}
