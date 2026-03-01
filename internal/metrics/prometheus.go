package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Chitra metrics.
var (
	JobsSubmitted = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "chitra_jobs_submitted_total",
		Help: "Total jobs submitted by type.",
	}, []string{"job_type"})

	HTTPDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "chitra_http_request_duration_seconds",
		Help:    "HTTP request latency.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path", "status"})
)

// Mudra metrics.
var (
	JobsProcessed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "mudra_jobs_processed_total",
		Help: "Total jobs processed by type and status.",
	}, []string{"job_type", "status"})

	ProcessingDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "mudra_job_processing_duration_seconds",
		Help:    "FFmpeg processing time.",
		Buckets: []float64{1, 5, 10, 30, 60, 120, 300, 600},
	}, []string{"job_type"})

	WorkerHeartbeat = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "mudra_worker_heartbeat_timestamp_seconds",
		Help: "Last heartbeat timestamp.",
	}, []string{"worker_id"})

	JobsInFlight = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "mudra_jobs_in_flight",
		Help: "Number of jobs currently being processed (0 or 1).",
	}, []string{"worker_id", "job_type"})
)
