package ingestion

import (
	"context"
	"sync"
	"testing"
	"time"
)

// BenchmarkValidator_Validate benchmarks single event validation.
func BenchmarkValidator_Validate(b *testing.B) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "benchmark-trace"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validator.Validate(event)
	}
}

// BenchmarkValidator_ValidateBatch benchmarks batch validation.
func BenchmarkValidator_ValidateBatch(b *testing.B) {
	validator := NewValidator()
	events := make([]*IngestEvent, 100)
	for i := range events {
		events[i] = &IngestEvent{
			Type:      EventTypeTrace,
			Timestamp: time.Now(),
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "benchmark-trace"},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validator.ValidateBatch(events)
	}
}

// BenchmarkEnricher_Enrich benchmarks single event enrichment.
func BenchmarkEnricher_Enrich(b *testing.B) {
	enricher := NewEnricher()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "benchmark-trace"},
		}
		_ = enricher.Enrich(event)
	}
}

// BenchmarkEnricher_EnrichBatch benchmarks batch enrichment.
func BenchmarkEnricher_EnrichBatch(b *testing.B) {
	enricher := NewEnricher()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		events := make([]*IngestEvent, 100)
		for j := range events {
			events[j] = &IngestEvent{
				Type:      EventTypeTrace,
				ProjectID: "proj-123",
				Payload:   map[string]any{"name": "benchmark-trace"},
			}
		}
		_ = enricher.EnrichBatch(events)
	}
}

// BenchmarkBatchProcessor_Add benchmarks adding events to batch.
func BenchmarkBatchProcessor_Add(b *testing.B) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 100000, FlushTimeout: time.Hour})

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "benchmark-trace"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bp.Add(event)
	}
}

// BenchmarkBatchProcessor_AddConcurrent benchmarks concurrent adds.
func BenchmarkBatchProcessor_AddConcurrent(b *testing.B) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 1000000, FlushTimeout: time.Hour})

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "benchmark-trace"},
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = bp.Add(event)
		}
	})
}

// noopPersister is a no-op persister for benchmarking.
type noopPersister struct{}

func (n *noopPersister) PersistBatch(ctx context.Context, events []*IngestEvent) error {
	return nil
}

// BenchmarkPipeline_Submit benchmarks submitting events to the pipeline.
func BenchmarkPipeline_Submit(b *testing.B) {
	persister := &noopPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 1000, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   10000,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "benchmark-trace"},
		}
		_ = pipeline.Submit(event)
	}
}

// BenchmarkPipeline_SubmitConcurrent benchmarks concurrent pipeline submits.
func BenchmarkPipeline_SubmitConcurrent(b *testing.B) {
	persister := &noopPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 1000, FlushTimeout: time.Hour},
		WorkerCount: 4,
		QueueSize:   100000,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			event := &IngestEvent{
				Type:      EventTypeTrace,
				ProjectID: "proj-123",
				Payload:   map[string]any{"name": "benchmark-trace"},
			}
			_ = pipeline.Submit(event)
		}
	})
}

// BenchmarkPipeline_Throughput measures events per second.
func BenchmarkPipeline_Throughput(b *testing.B) {
	persister := &noopPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 100, FlushTimeout: 10 * time.Millisecond},
		WorkerCount: 4,
		QueueSize:   100000,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	numEvents := 10000
	events := make([]*IngestEvent, numEvents)
	for i := range events {
		events[i] = &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "benchmark-trace"},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		for _, event := range events {
			wg.Add(1)
			go func(e *IngestEvent) {
				defer wg.Done()
				_ = pipeline.Submit(e)
			}(event)
		}
		wg.Wait()
	}
	b.ReportMetric(float64(numEvents), "events/op")
}

// BenchmarkFullFlow benchmarks the complete validation + enrichment flow.
func BenchmarkFullFlow(b *testing.B) {
	validator := NewValidator()
	enricher := NewEnricher()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "benchmark-trace"},
		}
		_ = validator.Validate(event)
		_ = enricher.Enrich(event)
	}
}
