// Package metrics provides Prometheus metrics for the Tracely server.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// RequestsTotal counts the total number of HTTP requests.
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "tracely_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// RequestDuration observes HTTP request duration in seconds.
	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "tracely_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// IngestionEventsTotal counts the total number of ingested events.
	IngestionEventsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "tracely_ingestion_events_total",
			Help: "Total number of ingested events",
		},
	)

	// IngestionBatchesTotal counts the total number of ingestion batches.
	IngestionBatchesTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "tracely_ingestion_batches_total",
			Help: "Total number of ingestion batches processed",
		},
	)

	// ActiveTraces tracks the number of currently running traces.
	ActiveTraces = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "tracely_active_traces",
			Help: "Number of currently running traces",
		},
	)

	// DatabaseQueryDuration observes database query duration in seconds.
	DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "tracely_database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)
