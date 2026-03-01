package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"github.com/sivatanujgunta/peering/internal/api"
	"github.com/sivatanujgunta/peering/internal/queue"
	"github.com/sivatanujgunta/peering/internal/state"
	"github.com/sivatanujgunta/peering/internal/storage"
)

type config struct {
	Port          string `env:"PORT"             envDefault:"8080"`
	RedisAddr     string `env:"REDIS_ADDR"       envDefault:"localhost:6379"`
	NATSAddr      string `env:"NATS_ADDR"        envDefault:"nats://localhost:4222"`
	MinIOEndpoint string `env:"MINIO_ENDPOINT"   envDefault:"localhost:9000"`
	MinIOAccess   string `env:"MINIO_ACCESS_KEY"  envDefault:"minioadmin"`
	MinIOSecret   string `env:"MINIO_SECRET_KEY"  envDefault:"minioadmin"`
	MinIOBucket   string `env:"MINIO_BUCKET"      envDefault:"media-pipeline"`
	MinIOUseSSL   bool   `env:"MINIO_USE_SSL"     envDefault:"false"`
	MinIOPublic   string `env:"MINIO_PUBLIC_URL"`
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
	pub, err := queue.NewPublisher(js)
	if err != nil {
		return fmt.Errorf("run publisher: %w", err)
	}

	// MinIO.
	storageClient, err := storage.New(ctx, storage.Config{
		Endpoint:  cfg.MinIOEndpoint,
		AccessKey: cfg.MinIOAccess,
		SecretKey: cfg.MinIOSecret,
		Bucket:    cfg.MinIOBucket,
		UseSSL:    cfg.MinIOUseSSL,
		PublicEndpoint: cfg.MinIOPublic,
	})
	if err != nil {
		return fmt.Errorf("run minio: %w", err)
	}

	// Router.
	handler := api.NewHandler(stateStore, pub, storageClient)
	router := api.NewRouter(handler)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0, // SSE needs unlimited write timeout
		IdleTimeout:  120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("chitra starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutdown signal received")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown failed", "err", err)
	}
	slog.Info("shutdown complete")
	return nil
}

// Compile-time interface compliance checks.
var (
	_ api.ObjectStorage = (*storage.Client)(nil)
	_ api.JobStateStore = (*state.Store)(nil)
	_ api.JobPublisher  = (*queue.Publisher)(nil)
)
