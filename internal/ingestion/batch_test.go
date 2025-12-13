package ingestion

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBatchProcessor_NewBatchProcessor(t *testing.T) {
	config := BatchConfig{
		MaxSize:      100,
		FlushTimeout: 100 * time.Millisecond,
	}

	bp := NewBatchProcessor(config)

	require.NotNil(t, bp)
	assert.Equal(t, 100, bp.config.MaxSize)
	assert.Equal(t, 100*time.Millisecond, bp.config.FlushTimeout)
}

func TestBatchProcessor_DefaultConfig(t *testing.T) {
	config := DefaultBatchConfig()

	assert.Equal(t, 100, config.MaxSize)
	assert.Equal(t, 100*time.Millisecond, config.FlushTimeout)
}

func TestBatchProcessor_Add_SingleEvent(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 10, FlushTimeout: time.Hour})
	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := bp.Add(event)

	assert.NoError(t, err)
	assert.Equal(t, 1, bp.Size())
}

func TestBatchProcessor_Add_MultipleEvents(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 10, FlushTimeout: time.Hour})

	for i := 0; i < 5; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := bp.Add(event)
		require.NoError(t, err)
	}

	assert.Equal(t, 5, bp.Size())
}

func TestBatchProcessor_Flush_ReturnsEvents(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 10, FlushTimeout: time.Hour})

	for i := 0; i < 3; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			ID:        string(rune('a' + i)),
			Payload:   map[string]any{"name": "test"},
		}
		err := bp.Add(event)
		require.NoError(t, err)
	}

	events := bp.Flush()

	assert.Len(t, events, 3)
	assert.Equal(t, 0, bp.Size())
}

func TestBatchProcessor_Flush_EmptyBatch(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 10, FlushTimeout: time.Hour})

	events := bp.Flush()

	assert.Empty(t, events)
}

func TestBatchProcessor_IsFull_True(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 3, FlushTimeout: time.Hour})

	for i := 0; i < 3; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := bp.Add(event)
		require.NoError(t, err)
	}

	assert.True(t, bp.IsFull())
}

func TestBatchProcessor_IsFull_False(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 10, FlushTimeout: time.Hour})

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}
	err := bp.Add(event)
	require.NoError(t, err)

	assert.False(t, bp.IsFull())
}

func TestBatchProcessor_ShouldFlush_WhenFull(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 2, FlushTimeout: time.Hour})

	for i := 0; i < 2; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := bp.Add(event)
		require.NoError(t, err)
	}

	assert.True(t, bp.ShouldFlush())
}

func TestBatchProcessor_ShouldFlush_WhenTimeout(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 100, FlushTimeout: 10 * time.Millisecond})

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}
	err := bp.Add(event)
	require.NoError(t, err)

	// Wait for timeout
	time.Sleep(20 * time.Millisecond)

	assert.True(t, bp.ShouldFlush())
}

func TestBatchProcessor_ShouldFlush_False(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 100, FlushTimeout: time.Hour})

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}
	err := bp.Add(event)
	require.NoError(t, err)

	assert.False(t, bp.ShouldFlush())
}

func TestBatchProcessor_ShouldFlush_EmptyBatch(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 10, FlushTimeout: 10 * time.Millisecond})

	// Even with timeout elapsed, empty batch shouldn't flush
	time.Sleep(20 * time.Millisecond)

	assert.False(t, bp.ShouldFlush())
}

func TestBatchProcessor_ConcurrentAdds(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 1000, FlushTimeout: time.Hour})
	var wg sync.WaitGroup
	numGoroutines := 10
	eventsPerGoroutine := 50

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
				err := bp.Add(event)
				assert.NoError(t, err)
			}
		}()
	}

	wg.Wait()

	assert.Equal(t, numGoroutines*eventsPerGoroutine, bp.Size())
}

func TestBatchProcessor_ConcurrentAddAndFlush(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 1000, FlushTimeout: time.Hour})
	var wg sync.WaitGroup
	totalEvents := 0
	var mu sync.Mutex

	// Add events concurrently
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			event := &IngestEvent{
				Type:      EventTypeTrace,
				ProjectID: "proj-123",
				Payload:   map[string]any{"name": "test"},
			}
			err := bp.Add(event)
			assert.NoError(t, err)
			time.Sleep(time.Microsecond)
		}
	}()

	// Flush concurrently
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			events := bp.Flush()
			mu.Lock()
			totalEvents += len(events)
			mu.Unlock()
			time.Sleep(time.Millisecond)
		}
	}()

	wg.Wait()

	// Flush remaining
	remaining := bp.Flush()
	totalEvents += len(remaining)

	assert.Equal(t, 100, totalEvents)
}

func TestBatchProcessor_Reset(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 10, FlushTimeout: time.Hour})

	for i := 0; i < 5; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := bp.Add(event)
		require.NoError(t, err)
	}

	bp.Reset()

	assert.Equal(t, 0, bp.Size())
	assert.False(t, bp.ShouldFlush())
}

func TestBatchProcessor_TimeSinceFirstEvent(t *testing.T) {
	bp := NewBatchProcessor(BatchConfig{MaxSize: 100, FlushTimeout: time.Hour})

	// Empty batch should return 0
	assert.Equal(t, time.Duration(0), bp.TimeSinceFirstEvent())

	event := &IngestEvent{
		Type:      EventTypeTrace,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}
	err := bp.Add(event)
	require.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	duration := bp.TimeSinceFirstEvent()
	assert.True(t, duration >= 10*time.Millisecond)
}
