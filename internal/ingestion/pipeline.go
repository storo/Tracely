package ingestion

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// EventPersister defines the interface for persisting events.
type EventPersister interface {
	PersistBatch(ctx context.Context, events []*IngestEvent) error
}

// PipelineConfig holds configuration for the ingestion pipeline.
type PipelineConfig struct {
	// BatchConfig configures batching behavior.
	BatchConfig BatchConfig

	// WorkerCount is the number of worker goroutines for processing.
	WorkerCount int

	// QueueSize is the size of the internal event queue.
	QueueSize int
}

// DefaultPipelineConfig returns sensible default configuration.
func DefaultPipelineConfig() PipelineConfig {
	return PipelineConfig{
		BatchConfig: DefaultBatchConfig(),
		WorkerCount: 4,
		QueueSize:   10000,
	}
}

// PipelineMetrics holds metrics about pipeline operation.
type PipelineMetrics struct {
	EventsReceived  int64
	EventsProcessed int64
	EventsFailed    int64
	BatchesFlushed  int64
}

// Pipeline orchestrates the ingestion flow: validate → enrich → batch → persist.
type Pipeline struct {
	config    PipelineConfig
	validator *Validator
	enricher  *Enricher
	batch     *BatchProcessor
	persister EventPersister

	stopCh  chan struct{}
	doneCh  chan struct{}
	wg      sync.WaitGroup
	mu      sync.RWMutex
	closed  bool
	flushMu sync.Mutex

	// Metrics
	eventsReceived  int64
	eventsProcessed int64
	eventsFailed    int64
	batchesFlushed  int64
}

// NewPipeline creates a new ingestion pipeline.
func NewPipeline(config PipelineConfig, persister EventPersister) *Pipeline {
	return &Pipeline{
		config:    config,
		validator: NewValidator(),
		enricher:  NewEnricher(),
		batch:     NewBatchProcessor(config.BatchConfig),
		persister: persister,
		stopCh:    make(chan struct{}),
		doneCh:    make(chan struct{}),
	}
}

// Start starts the pipeline background tasks.
func (p *Pipeline) Start() {
	// Start flush ticker for timeout-based flushing
	p.wg.Add(1)
	go p.flushTicker()
}

// Stop gracefully stops the pipeline, flushing remaining events.
func (p *Pipeline) Stop() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	// Signal stop
	close(p.stopCh)

	// Wait for background tasks to finish
	p.wg.Wait()

	// Final flush
	p.flush()

	close(p.doneCh)
}

// Submit submits an event to the pipeline for processing.
func (p *Pipeline) Submit(event *IngestEvent) error {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return ErrPipelineClosed
	}
	p.mu.RUnlock()

	// Validate first (synchronous)
	if err := p.validator.Validate(event); err != nil {
		return err
	}

	// Enrich
	if err := p.enricher.Enrich(event); err != nil {
		return err
	}

	atomic.AddInt64(&p.eventsReceived, 1)

	// Add to batch
	p.flushMu.Lock()
	if err := p.batch.Add(event); err != nil {
		p.flushMu.Unlock()
		return err
	}

	// Check if we should flush
	if p.batch.ShouldFlush() {
		events := p.batch.Flush()
		p.flushMu.Unlock()
		if len(events) > 0 {
			p.persistBatch(events)
		}
	} else {
		p.flushMu.Unlock()
	}

	return nil
}

// SubmitBatch submits multiple events, returning validation results for each.
func (p *Pipeline) SubmitBatch(events []*IngestEvent) []error {
	results := make([]error, len(events))
	for i, event := range events {
		results[i] = p.Submit(event)
	}
	return results
}

// Metrics returns current pipeline metrics.
func (p *Pipeline) Metrics() PipelineMetrics {
	return PipelineMetrics{
		EventsReceived:  atomic.LoadInt64(&p.eventsReceived),
		EventsProcessed: atomic.LoadInt64(&p.eventsProcessed),
		EventsFailed:    atomic.LoadInt64(&p.eventsFailed),
		BatchesFlushed:  atomic.LoadInt64(&p.batchesFlushed),
	}
}

// flushTicker periodically checks for timeout-based flushes.
func (p *Pipeline) flushTicker() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.config.BatchConfig.FlushTimeout / 2)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.checkFlush()
		case <-p.stopCh:
			return
		}
	}
}

// checkFlush checks if a timeout-based flush is needed.
func (p *Pipeline) checkFlush() {
	p.flushMu.Lock()
	defer p.flushMu.Unlock()

	if p.batch.ShouldFlush() {
		events := p.batch.Flush()
		if len(events) > 0 {
			p.persistBatch(events)
		}
	}
}

// flush flushes any remaining events in the batch.
func (p *Pipeline) flush() {
	p.flushMu.Lock()
	defer p.flushMu.Unlock()

	events := p.batch.Flush()
	if len(events) > 0 {
		p.persistBatch(events)
	}
}

// persistBatch persists a batch of events.
func (p *Pipeline) persistBatch(events []*IngestEvent) {
	ctx := context.Background()
	if err := p.persister.PersistBatch(ctx, events); err != nil {
		atomic.AddInt64(&p.eventsFailed, int64(len(events)))
		// In production, would log error and possibly retry
		return
	}
	atomic.AddInt64(&p.eventsProcessed, int64(len(events)))
	atomic.AddInt64(&p.batchesFlushed, 1)
}
