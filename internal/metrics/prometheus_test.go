package metrics

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

func TestJobsSubmittedCounter(t *testing.T) {
	JobsSubmitted.WithLabelValues("transcode").Inc()
	JobsSubmitted.WithLabelValues("transcode").Inc()
	JobsSubmitted.WithLabelValues("overlay").Inc()

	// Collect and verify.
	ch := make(chan prometheus.Metric, 10)
	JobsSubmitted.Collect(ch)
	close(ch)

	found := 0
	for m := range ch {
		var d dto.Metric
		if err := m.Write(&d); err != nil {
			t.Fatal(err)
		}
		found++
		if d.Counter == nil {
			t.Error("expected counter metric")
		}
	}
	if found == 0 {
		t.Error("no metrics collected")
	}
}

func TestHTTPDurationHistogram(t *testing.T) {
	HTTPDuration.WithLabelValues("GET", "/api/jobs", "200").Observe(0.123)

	ch := make(chan prometheus.Metric, 10)
	HTTPDuration.Collect(ch)
	close(ch)

	found := false
	for range ch {
		found = true
	}
	if !found {
		t.Error("no histogram metrics collected")
	}
}

func TestWorkerHeartbeatGaugeVec(t *testing.T) {
	WorkerHeartbeat.WithLabelValues("mudra-overlay-abc12345").SetToCurrentTime()
	WorkerHeartbeat.WithLabelValues("mudra-transcode-def67890").SetToCurrentTime()

	ch := make(chan prometheus.Metric, 10)
	WorkerHeartbeat.Collect(ch)
	close(ch)

	count := 0
	for range ch {
		count++
	}
	if count < 2 {
		t.Errorf("expected at least 2 worker heartbeat metrics, got %d", count)
	}
}

func TestJobsInFlightGaugeVec(t *testing.T) {
	JobsInFlight.WithLabelValues("mudra-overlay-abc12345", "overlay").Set(1)
	JobsInFlight.WithLabelValues("mudra-transcode-def67890", "transcode").Set(1)

	ch := make(chan prometheus.Metric, 10)
	JobsInFlight.Collect(ch)
	close(ch)

	count := 0
	for m := range ch {
		var d dto.Metric
		if err := m.Write(&d); err != nil {
			t.Fatal(err)
		}
		if d.Gauge == nil {
			t.Error("expected gauge metric")
		}
		count++
	}
	if count < 2 {
		t.Errorf("expected at least 2 in-flight metrics, got %d", count)
	}
}
