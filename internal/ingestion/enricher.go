package ingestion

import (
	"time"

	"github.com/google/uuid"
)

// Enricher enriches ingestion events with additional metadata.
type Enricher struct{}

// NewEnricher creates a new Enricher.
func NewEnricher() *Enricher {
	return &Enricher{}
}

// Enrich enriches a single event with generated IDs, normalized timestamps, and metadata.
func (e *Enricher) Enrich(event *IngestEvent) error {
	now := time.Now().UTC()

	// Generate ID if not provided
	if event.ID == "" {
		event.ID = uuid.New().String()
	}

	// Set timestamp if zero
	if event.Timestamp.IsZero() {
		event.Timestamp = now
	} else {
		// Normalize to UTC
		event.Timestamp = event.Timestamp.UTC()
	}

	// For trace events, set TraceID to match ID
	if event.Type == EventTypeTrace && event.TraceID == "" {
		event.TraceID = event.ID
	}

	// Add server metadata
	if event.Payload == nil {
		event.Payload = make(map[string]any)
	}
	event.Payload["_received_at"] = now

	return nil
}

// EnrichBatch enriches a batch of events.
func (e *Enricher) EnrichBatch(events []*IngestEvent) error {
	if events == nil {
		return nil
	}

	for _, event := range events {
		if err := e.Enrich(event); err != nil {
			return err
		}
	}
	return nil
}
