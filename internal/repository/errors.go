// Package repository defines data access interfaces and errors.
package repository

import "errors"

// Repository errors.
var (
	// ErrNotFound is returned when an entity is not found.
	ErrNotFound = errors.New("entity not found")

	// ErrDuplicateKey is returned when trying to insert a duplicate key.
	ErrDuplicateKey = errors.New("duplicate key")

	// ErrConnection is returned when there's a database connection error.
	ErrConnection = errors.New("database connection error")

	// ErrTransaction is returned when a transaction fails.
	ErrTransaction = errors.New("transaction error")

	// ErrInvalidFilter is returned when filter parameters are invalid.
	ErrInvalidFilter = errors.New("invalid filter")
)

// IsNotFoundError returns true if the error is a not found error.
func IsNotFoundError(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// IsDuplicateKeyError returns true if the error is a duplicate key error.
func IsDuplicateKeyError(err error) bool {
	return errors.Is(err, ErrDuplicateKey)
}
