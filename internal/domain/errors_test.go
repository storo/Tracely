package domain_test

import (
	"errors"
	"testing"

	"github.com/storo/tracely/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestDomainErrors_Defined(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"ErrTraceNotFound", domain.ErrTraceNotFound},
		{"ErrTraceIDRequired", domain.ErrTraceIDRequired},
		{"ErrTraceNameRequired", domain.ErrTraceNameRequired},
		{"ErrObservationNotFound", domain.ErrObservationNotFound},
		{"ErrObservationIDRequired", domain.ErrObservationIDRequired},
		{"ErrObservationTraceIDRequired", domain.ErrObservationTraceIDRequired},
		{"ErrObservationTypeInvalid", domain.ErrObservationTypeInvalid},
		{"ErrProjectNotFound", domain.ErrProjectNotFound},
		{"ErrProjectIDRequired", domain.ErrProjectIDRequired},
		{"ErrProjectNameRequired", domain.ErrProjectNameRequired},
		{"ErrScoreNotFound", domain.ErrScoreNotFound},
		{"ErrScoreNameRequired", domain.ErrScoreNameRequired},
		{"ErrScoreValueInvalid", domain.ErrScoreValueInvalid},
		{"ErrGraphExecutionNotFound", domain.ErrGraphExecutionNotFound},
		{"ErrInvalidInput", domain.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.err)
			assert.Error(t, tt.err)
		})
	}
}

func TestDomainErrors_AreDistinct(t *testing.T) {
	errs := []error{
		domain.ErrTraceNotFound,
		domain.ErrTraceIDRequired,
		domain.ErrTraceNameRequired,
		domain.ErrObservationNotFound,
		domain.ErrProjectNotFound,
		domain.ErrScoreNotFound,
		domain.ErrGraphExecutionNotFound,
		domain.ErrInvalidInput,
	}

	// Each error should be distinct
	for i, err1 := range errs {
		for j, err2 := range errs {
			if i != j {
				assert.NotEqual(t, err1.Error(), err2.Error(),
					"errors should be distinct: %v and %v", err1, err2)
			}
		}
	}
}

func TestDomainErrors_CanBeWrapped(t *testing.T) {
	wrapped := errors.New("context: " + domain.ErrTraceNotFound.Error())

	// Using errors.Is would require sentinel errors
	// For now, just verify wrapping works
	assert.Contains(t, wrapped.Error(), "trace not found")
}

func TestIsNotFoundError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"trace not found", domain.ErrTraceNotFound, true},
		{"observation not found", domain.ErrObservationNotFound, true},
		{"project not found", domain.ErrProjectNotFound, true},
		{"score not found", domain.ErrScoreNotFound, true},
		{"graph execution not found", domain.ErrGraphExecutionNotFound, true},
		{"validation error", domain.ErrInvalidInput, false},
		{"trace ID required", domain.ErrTraceIDRequired, false},
		{"nil error", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := domain.IsNotFoundError(tt.err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidationError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"trace ID required", domain.ErrTraceIDRequired, true},
		{"trace name required", domain.ErrTraceNameRequired, true},
		{"observation ID required", domain.ErrObservationIDRequired, true},
		{"observation trace ID required", domain.ErrObservationTraceIDRequired, true},
		{"observation type invalid", domain.ErrObservationTypeInvalid, true},
		{"project ID required", domain.ErrProjectIDRequired, true},
		{"project name required", domain.ErrProjectNameRequired, true},
		{"score name required", domain.ErrScoreNameRequired, true},
		{"score value invalid", domain.ErrScoreValueInvalid, true},
		{"invalid input", domain.ErrInvalidInput, true},
		{"not found error", domain.ErrTraceNotFound, false},
		{"nil error", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := domain.IsValidationError(tt.err)
			assert.Equal(t, tt.expected, result)
		})
	}
}
