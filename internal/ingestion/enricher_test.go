package ingestion

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnricher_Enrich_GeneratesID(t *testing.T) {
	enricher := NewEnricher()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		ID:        "", // Empty, should be generated
		Payload:   map[string]any{"name": "test"},
	}

	err := enricher.Enrich(event)

	require.NoError(t, err)
	assert.NotEmpty(t, event.ID)
	assert.Len(t, event.ID, 36) // UUID format
}

func TestEnricher_Enrich_PreservesExistingID(t *testing.T) {
	enricher := NewEnricher()
	existingID := "existing-id-123"
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		ID:        existingID,
		Payload:   map[string]any{"name": "test"},
	}

	err := enricher.Enrich(event)

	require.NoError(t, err)
	assert.Equal(t, existingID, event.ID)
}

func TestEnricher_Enrich_SetsTimestampIfZero(t *testing.T) {
	enricher := NewEnricher()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Time{}, // Zero time
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	beforeEnrich := time.Now().UTC()
	err := enricher.Enrich(event)
	afterEnrich := time.Now().UTC()

	require.NoError(t, err)
	assert.True(t, !event.Timestamp.IsZero())
	assert.True(t, event.Timestamp.After(beforeEnrich) || event.Timestamp.Equal(beforeEnrich))
	assert.True(t, event.Timestamp.Before(afterEnrich) || event.Timestamp.Equal(afterEnrich))
}

func TestEnricher_Enrich_NormalizesTimestampToUTC(t *testing.T) {
	enricher := NewEnricher()
	// Create a timestamp in a non-UTC timezone
	loc, _ := time.LoadLocation("America/New_York")
	localTime := time.Date(2024, 1, 15, 10, 30, 0, 0, loc)

	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: localTime,
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := enricher.Enrich(event)

	require.NoError(t, err)
	assert.Equal(t, time.UTC, event.Timestamp.Location())
	// The time value should be equivalent (same instant in time)
	assert.True(t, event.Timestamp.Equal(localTime.UTC()))
}

func TestEnricher_Enrich_AddsReceivedAt(t *testing.T) {
	enricher := NewEnricher()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	beforeEnrich := time.Now().UTC()
	err := enricher.Enrich(event)
	afterEnrich := time.Now().UTC()

	require.NoError(t, err)
	receivedAt, ok := event.Payload["_received_at"].(time.Time)
	require.True(t, ok, "received_at should be a time.Time")
	assert.True(t, receivedAt.After(beforeEnrich) || receivedAt.Equal(beforeEnrich))
	assert.True(t, receivedAt.Before(afterEnrich) || receivedAt.Equal(afterEnrich))
}

func TestEnricher_Enrich_GeneratesTraceIDForTrace(t *testing.T) {
	enricher := NewEnricher()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "", // Empty for trace event, should use ID
		Payload:   map[string]any{"name": "test"},
	}

	err := enricher.Enrich(event)

	require.NoError(t, err)
	// For trace events, TraceID should be same as ID
	assert.Equal(t, event.ID, event.TraceID)
}

func TestEnricher_Enrich_PreservesTraceIDForObservation(t *testing.T) {
	enricher := NewEnricher()
	event := &IngestEvent{
		Type:      EventTypeObservation,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "trace-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := enricher.Enrich(event)

	require.NoError(t, err)
	assert.Equal(t, "trace-123", event.TraceID)
}

func TestEnricher_EnrichBatch_EnrichesAllEvents(t *testing.T) {
	enricher := NewEnricher()
	events := []*IngestEvent{
		{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "trace-1"},
		},
		{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "trace-2"},
		},
		{
			Type:      EventTypeObservation,
			ProjectID: "proj-123",
			TraceID:   "existing-trace",
			Payload:   map[string]any{"name": "obs-1"},
		},
	}

	err := enricher.EnrichBatch(events)

	require.NoError(t, err)
	for _, event := range events {
		assert.NotEmpty(t, event.ID, "ID should be generated")
		assert.NotZero(t, event.Timestamp, "Timestamp should be set")
		assert.Contains(t, event.Payload, "_received_at", "received_at should be added")
	}
}

func TestEnricher_EnrichBatch_EmptyBatch(t *testing.T) {
	enricher := NewEnricher()
	events := []*IngestEvent{}

	err := enricher.EnrichBatch(events)

	assert.NoError(t, err)
}

func TestEnricher_EnrichBatch_NilBatch(t *testing.T) {
	enricher := NewEnricher()

	err := enricher.EnrichBatch(nil)

	assert.NoError(t, err)
}

func TestEnricher_Enrich_UniqueIDs(t *testing.T) {
	enricher := NewEnricher()
	ids := make(map[string]bool)

	// Generate many IDs and ensure they're unique
	for i := 0; i < 100; i++ {
		event := &IngestEvent{
			Type:      EventTypeTrace,
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "test"},
		}
		err := enricher.Enrich(event)
		require.NoError(t, err)
		require.False(t, ids[event.ID], "ID should be unique: %s", event.ID)
		ids[event.ID] = true
	}
}
