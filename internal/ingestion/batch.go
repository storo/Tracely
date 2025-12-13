package ingestion

import (
	"sync"
	"time"
)

// BatchConfig holds configuration for the batch processor.
type BatchConfig struct {
	// MaxSize is the maximum number of events in a batch before flush.
	MaxSize int

	// FlushTimeout is the maximum time to wait before flushing a batch.
	FlushTimeout time.Duration
}

// DefaultBatchConfig returns sensible default configuration.
func DefaultBatchConfig() BatchConfig {
	return BatchConfig{
		MaxSize:      100,
		FlushTimeout: 100 * time.Millisecond,
	}
}

// BatchProcessor accumulates events into batches for efficient processing.
type BatchProcessor struct {
	config     BatchConfig
	events     []*IngestEvent
	firstAdded time.Time
	mu         sync.RWMutex
}

// NewBatchProcessor creates a new BatchProcessor with the given configuration.
func NewBatchProcessor(config BatchConfig) *BatchProcessor {
	return &BatchProcessor{
		config: config,
		events: make([]*IngestEvent, 0, config.MaxSize),
	}
}

// Add adds an event to the batch.
func (bp *BatchProcessor) Add(event *IngestEvent) error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	if len(bp.events) == 0 {
		bp.firstAdded = time.Now()
	}

	bp.events = append(bp.events, event)
	return nil
}

// Flush returns all events in the batch and clears it.
func (bp *BatchProcessor) Flush() []*IngestEvent {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	if len(bp.events) == 0 {
		return nil
	}

	events := bp.events
	bp.events = make([]*IngestEvent, 0, bp.config.MaxSize)
	bp.firstAdded = time.Time{}

	return events
}

// Size returns the current number of events in the batch.
func (bp *BatchProcessor) Size() int {
	bp.mu.RLock()
	defer bp.mu.RUnlock()
	return len(bp.events)
}

// IsFull returns true if the batch has reached its maximum size.
func (bp *BatchProcessor) IsFull() bool {
	bp.mu.RLock()
	defer bp.mu.RUnlock()
	return len(bp.events) >= bp.config.MaxSize
}

// ShouldFlush returns true if the batch should be flushed (full or timeout).
func (bp *BatchProcessor) ShouldFlush() bool {
	bp.mu.RLock()
	defer bp.mu.RUnlock()

	if len(bp.events) == 0 {
		return false
	}

	// Flush if full
	if len(bp.events) >= bp.config.MaxSize {
		return true
	}

	// Flush if timeout elapsed
	if !bp.firstAdded.IsZero() && time.Since(bp.firstAdded) >= bp.config.FlushTimeout {
		return true
	}

	return false
}

// Reset clears the batch without returning events.
func (bp *BatchProcessor) Reset() {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	bp.events = make([]*IngestEvent, 0, bp.config.MaxSize)
	bp.firstAdded = time.Time{}
}

// TimeSinceFirstEvent returns the duration since the first event was added.
// Returns 0 if the batch is empty.
func (bp *BatchProcessor) TimeSinceFirstEvent() time.Duration {
	bp.mu.RLock()
	defer bp.mu.RUnlock()

	if bp.firstAdded.IsZero() {
		return 0
	}
	return time.Since(bp.firstAdded)
}
