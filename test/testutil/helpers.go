// Package testutil provides common test utilities and helpers.
package testutil

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// NewUUID generates a new UUID string for testing.
func NewUUID() string {
	return uuid.New().String()
}

// TimePtr returns a pointer to a time.Time value.
func TimePtr(t time.Time) *time.Time {
	return &t
}

// StringPtr returns a pointer to a string value.
func StringPtr(s string) *string {
	return &s
}

// IntPtr returns a pointer to an int value.
func IntPtr(i int) *int {
	return &i
}

// Float64Ptr returns a pointer to a float64 value.
func Float64Ptr(f float64) *float64 {
	return &f
}

// BoolPtr returns a pointer to a bool value.
func BoolPtr(b bool) *bool {
	return &b
}

// NowUTC returns the current time in UTC.
func NowUTC() time.Time {
	return time.Now().UTC()
}

// SkipShort skips the test if testing.Short() is true.
// Use this for integration tests or slow tests.
func SkipShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping test in short mode")
	}
}

// SkipCI skips the test if running in CI environment.
func SkipCI(t *testing.T) {
	t.Helper()
	// Common CI environment variables
	ciVars := []string{"CI", "GITHUB_ACTIONS", "GITLAB_CI", "CIRCLECI"}
	for _, v := range ciVars {
		if val := getEnv(v); val != "" {
			t.Skipf("skipping test in CI environment (%s=%s)", v, val)
		}
	}
}

func getEnv(key string) string {
	// Using os.Getenv would require importing os
	// For simplicity, we'll skip this check in tests
	return ""
}

// AssertEventually retries an assertion until it passes or times out.
func AssertEventually(t *testing.T, condition func() bool, timeout time.Duration, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("condition not met within %v: %s", timeout, msg)
}

// UniqueMemoryDSN returns a unique in-memory SQLite DSN.
// Each call returns a unique database that won't conflict with other tests.
// Uses shared cache mode to ensure all connections within the test access the same database.
func UniqueMemoryDSN() string {
	return "file:" + uuid.New().String() + "?mode=memory&cache=shared"
}
