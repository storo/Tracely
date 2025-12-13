package ingestion

// Validator validates ingestion events.
type Validator struct{}

// NewValidator creates a new Validator.
func NewValidator() *Validator {
	return &Validator{}
}

// Validate validates a single ingestion event.
func (v *Validator) Validate(event *IngestEvent) error {
	// Validate event type
	if !IsValidEventType(event.Type) {
		return NewValidationError("type", "invalid event type", ErrInvalidEventType)
	}

	// Validate project ID
	if event.ProjectID == "" {
		return NewValidationError("project_id", "project ID is required", ErrMissingProjectID)
	}

	// Validate payload
	if event.Payload == nil || len(event.Payload) == 0 {
		return NewValidationError("payload", "payload is required", ErrMissingPayload)
	}

	// Type-specific validation
	switch event.Type {
	case EventTypeTrace:
		return v.validateTrace(event)
	case EventTypeObservation:
		return v.validateObservation(event)
	case EventTypeScore:
		return v.validateScore(event)
	case EventTypeGraph:
		return v.validateGraph(event)
	}

	return nil
}

// validateTrace validates trace-specific fields.
func (v *Validator) validateTrace(event *IngestEvent) error {
	// Name is required for traces
	if _, ok := event.Payload["name"]; !ok {
		return NewValidationError("payload.name", "name is required", ErrMissingName)
	}
	return nil
}

// validateObservation validates observation-specific fields.
func (v *Validator) validateObservation(event *IngestEvent) error {
	// Trace ID is required
	if event.TraceID == "" {
		return NewValidationError("trace_id", "trace ID is required", ErrMissingTraceID)
	}

	// Name is required
	if _, ok := event.Payload["name"]; !ok {
		return NewValidationError("payload.name", "name is required", ErrMissingName)
	}

	return nil
}

// validateScore validates score-specific fields.
func (v *Validator) validateScore(event *IngestEvent) error {
	// Trace ID is required
	if event.TraceID == "" {
		return NewValidationError("trace_id", "trace ID is required", ErrMissingTraceID)
	}

	// Name is required
	if _, ok := event.Payload["name"]; !ok {
		return NewValidationError("payload.name", "name is required", ErrMissingName)
	}

	return nil
}

// validateGraph validates graph execution-specific fields.
func (v *Validator) validateGraph(event *IngestEvent) error {
	// Trace ID is required
	if event.TraceID == "" {
		return NewValidationError("trace_id", "trace ID is required", ErrMissingTraceID)
	}

	return nil
}

// ValidateBatch validates a batch of events and returns validation results.
// Each result corresponds to the event at the same index.
func (v *Validator) ValidateBatch(events []*IngestEvent) []error {
	if events == nil {
		return []error{}
	}

	results := make([]error, len(events))
	for i, event := range events {
		results[i] = v.Validate(event)
	}
	return results
}
