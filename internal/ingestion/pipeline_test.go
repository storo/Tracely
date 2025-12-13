package ingestion

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockPersister is a mock implementation of EventPersister for testing.
type mockPersister struct {
	mu              sync.Mutex
	persistedEvents []*IngestEvent
	persistErr      error
	persistDelay    time.Duration
}

func (m *mockPersister) PersistBatch(ctx context.Context, events []*IngestEvent) error {
	if m.persistDelay > 0 {
		time.Sleep(m.persistDelay)
	}
	if m.persistErr != nil {
		return m.persistErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.persistedEvents = append(m.persistedEvents, events...)
	return nil
}

func (m *mockPersister) getPersistedEvents() []*IngestEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.persistedEvents
}

func TestPipeline_NewPipeline(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: DefaultBatchConfig(),
		WorkerCount: 2,
	}

	pipeline := NewPipeline(config, persister)

	require.NotNil(t, pipeline)
}

func TestPipeline_DefaultConfig(t *testing.T) {
	config := DefaultPipelineConfig()

	assert.Equal(t, 100, config.BatchConfig.MaxSize)
	assert.Equal(t, 100*time.Millisecond, config.BatchConfig.FlushTimeout)
	assert.Equal(t, 4, config.WorkerCount)
	assert.Equal(t, 10000, config.QueueSize)
}

func TestPipeline_Submit_ValidEvent(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 1, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := pipeline.Submit(event)
	require.NoError(t, err)

	// Wait for processing
	time.Sleep(50 * time.Millisecond)

	events := persister.getPersistedEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "proj-123", events[0].ProjectID)
}

func TestPipeline_Submit_InvalidEvent(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: DefaultBatchConfig(),
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	event := &IngestEvent{
		Type:      EventType("invalid"), // Invalid type
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := pipeline.Submit(event)

	assert.ErrorIs(t, err, ErrInvalidEventType)
}

func TestPipeline_Submit_EnrichesEvent(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 1, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		ID:        "", // Should be generated
		Payload:   map[string]any{"name": "test"},
	}

	err := pipeline.Submit(event)
	require.NoError(t, err)

	// Wait for processing
	time.Sleep(50 * time.Millisecond)

	events := persister.getPersistedEvents()
	require.Len(t, events, 1)
	assert.NotEmpty(t, events[0].ID)
	assert.Contains(t, events[0].Payload, "_received_at")
}

func TestPipeline_Submit_BatchesEvents(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 5, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	// Submit 5 events (batch size)
	for i := 0; i < 5; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := pipeline.Submit(event)
		require.NoError(t, err)
	}

	// Wait for processing
	time.Sleep(50 * time.Millisecond)

	events := persister.getPersistedEvents()
	assert.Len(t, events, 5)
}

func TestPipeline_Submit_FlushesOnTimeout(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 100, FlushTimeout: 50 * time.Millisecond},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}
	err := pipeline.Submit(event)
	require.NoError(t, err)

	// Wait for timeout flush
	time.Sleep(100 * time.Millisecond)

	events := persister.getPersistedEvents()
	assert.Len(t, events, 1)
}

func TestPipeline_Stop_FlushesRemaining(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 100, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()

	// Submit events but don't wait for batch to fill
	for i := 0; i < 3; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := pipeline.Submit(event)
		require.NoError(t, err)
	}

	// Stop should flush remaining
	pipeline.Stop()

	events := persister.getPersistedEvents()
	assert.Len(t, events, 3)
}

func TestPipeline_Submit_AfterStop(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: DefaultBatchConfig(),
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	pipeline.Stop()

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := pipeline.Submit(event)

	assert.ErrorIs(t, err, ErrPipelineClosed)
}

func TestPipeline_ConcurrentSubmit(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 10, FlushTimeout: 50 * time.Millisecond},
		WorkerCount: 4,
		QueueSize:   1000,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	var wg sync.WaitGroup
	numGoroutines := 10
	eventsPerGoroutine := 50
	var successCount int64

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < eventsPerGoroutine; j++ {
				event := &IngestEvent{
					Type:      EventTypeTrace,
					ProjectID: "proj-123",
					Payload:   map[string]any{"name": "test"},
				}
				if err := pipeline.Submit(event); err == nil {
					atomic.AddInt64(&successCount, 1)
				}
			}
		}()
	}

	wg.Wait()
	time.Sleep(200 * time.Millisecond) // Wait for all batches to flush

	events := persister.getPersistedEvents()
	assert.Equal(t, int64(numGoroutines*eventsPerGoroutine), successCount)
	assert.Len(t, events, numGoroutines*eventsPerGoroutine)
}

func TestPipeline_PersistError(t *testing.T) {
	persistErr := errors.New("persist failed")
	persister := &mockPersister{persistErr: persistErr}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 1, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	// Submit should succeed (error happens async in worker)
	err := pipeline.Submit(event)
	assert.NoError(t, err)

	// The error is handled internally, check metrics
	time.Sleep(50 * time.Millisecond)
	metrics := pipeline.Metrics()
	assert.Equal(t, int64(1), metrics.EventsReceived)
}

func TestPipeline_Metrics(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 2, FlushTimeout: 20 * time.Millisecond},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	// Submit 5 events
	for i := 0; i < 5; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := pipeline.Submit(event)
		require.NoError(t, err)
	}

	// Wait for timeout flush of remaining event
	time.Sleep(100 * time.Millisecond)

	metrics := pipeline.Metrics()
	assert.Equal(t, int64(5), metrics.EventsReceived)
	assert.Equal(t, int64(5), metrics.EventsProcessed)
	assert.True(t, metrics.BatchesFlushed >= 2) // At least 2 batches of size 2 + 1 partial
}

func TestPipeline_SubmitBatch(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 10, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	events := []*IngestEvent{
		{Type: EventTypeTrace, ProjectID: "proj-123", Payload: map[string]any{"name": "test1"}},
		{Type: EventTypeTrace, ProjectID: "proj-123", Payload: map[string]any{"name": "test2"}},
		{Type: EventTypeTrace, ProjectID: "proj-123", Payload: map[string]any{"name": "test3"}},
	}

	results := pipeline.SubmitBatch(events)

	require.Len(t, results, 3)
	for _, err := range results {
		assert.NoError(t, err)
	}
}

func TestPipeline_SubmitBatch_MixedResults(t *testing.T) {
	persister := &mockPersister{}
	config := PipelineConfig{
		BatchConfig: BatchConfig{MaxSize: 10, FlushTimeout: time.Hour},
		WorkerCount: 1,
		QueueSize:   100,
	}
	pipeline := NewPipeline(config, persister)
	pipeline.Start()
	defer pipeline.Stop()

	events := []*IngestEvent{
		{Type: EventTypeTrace, ProjectID: "proj-123", Payload: map[string]any{"name": "valid"}},
		{Type: EventType("invalid"), ProjectID: "proj-123", Payload: map[string]any{"name": "invalid"}},
		{Type: EventTypeTrace, ProjectID: "proj-123", Payload: map[string]any{"name": "valid2"}},
	}

	results := pipeline.SubmitBatch(events)

	require.Len(t, results, 3)
	assert.NoError(t, results[0])
	assert.ErrorIs(t, results[1], ErrInvalidEventType)
	assert.NoError(t, results[2])
}
