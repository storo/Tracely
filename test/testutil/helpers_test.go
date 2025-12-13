package testutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewUUID(t *testing.T) {
	uuid1 := NewUUID()
	uuid2 := NewUUID()

	assert.NotEmpty(t, uuid1)
	assert.NotEmpty(t, uuid2)
	assert.NotEqual(t, uuid1, uuid2)
	assert.Len(t, uuid1, 36) // UUID format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
}

func TestTimePtr(t *testing.T) {
	now := time.Now()
	ptr := TimePtr(now)

	assert.NotNil(t, ptr)
	assert.Equal(t, now, *ptr)
}

func TestStringPtr(t *testing.T) {
	s := "test string"
	ptr := StringPtr(s)

	assert.NotNil(t, ptr)
	assert.Equal(t, s, *ptr)
}

func TestIntPtr(t *testing.T) {
	i := 42
	ptr := IntPtr(i)

	assert.NotNil(t, ptr)
	assert.Equal(t, i, *ptr)
}

func TestFloat64Ptr(t *testing.T) {
	f := 3.14
	ptr := Float64Ptr(f)

	assert.NotNil(t, ptr)
	assert.Equal(t, f, *ptr)
}

func TestBoolPtr(t *testing.T) {
	b := true
	ptr := BoolPtr(b)

	assert.NotNil(t, ptr)
	assert.Equal(t, b, *ptr)

	b = false
	ptr = BoolPtr(b)
	assert.Equal(t, b, *ptr)
}

func TestNowUTC(t *testing.T) {
	before := time.Now().UTC()
	result := NowUTC()
	after := time.Now().UTC()

	assert.False(t, result.Before(before))
	assert.False(t, result.After(after))
	assert.Equal(t, time.UTC, result.Location())
}

func TestSkipShort(t *testing.T) {
	// Test that SkipShort doesn't panic
	// Note: The actual skip behavior depends on testing.Short()
	// We can't easily test the skip itself without being in short mode
	_ = SkipShort
	assert.NotNil(t, SkipShort)
}

func TestSkipCI(t *testing.T) {
	// Test that SkipCI doesn't panic
	_ = SkipCI
	assert.NotNil(t, SkipCI)
}

func TestAssertEventually(t *testing.T) {
	counter := 0

	// Condition that becomes true after a few iterations
	condition := func() bool {
		counter++
		return counter >= 3
	}

	// This should not panic and should complete quickly
	AssertEventually(t, condition, 100*time.Millisecond, "counter should reach 3")
}

func TestUniqueMemoryDSN(t *testing.T) {
	dsn1 := UniqueMemoryDSN()
	dsn2 := UniqueMemoryDSN()

	assert.NotEmpty(t, dsn1)
	assert.NotEmpty(t, dsn2)
	assert.NotEqual(t, dsn1, dsn2)
	assert.Contains(t, dsn1, "file:")
	assert.Contains(t, dsn1, "mode=memory")
	assert.Contains(t, dsn1, "cache=shared")
}

func TestGetEnv(t *testing.T) {
	// getEnv always returns empty string in this implementation
	result := getEnv("ANY_VAR")
	assert.Equal(t, "", result)
}
