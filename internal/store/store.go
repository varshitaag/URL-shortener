// Store interface + errNOtFound
// Package store defines how the application saves and loads URL mappings.
//
// The rest of the app (handlers) depends only on the Store interface, never
// on a concrete implementation. Today we have an in-memory store; in Week 1
// (Postgres) and Week 2 (Redis cache) we add new implementations without
// touching the handlers.
package store

import (
	"context"
	"errors"
)

// Sentinel errors. Callers compare with errors.Is(err, store.ErrNotFound)
// instead of matching error strings, which would break the moment someone
// rewords a message. Every implementation (memory, Postgres, ...) must
// return these same values so callers can handle them uniformly.
var (
	// ErrNotFound is returned by Get when the short code does not exist.
	ErrNotFound = errors.New("store: code not found")

	// ErrCodeExists is returned by Save when the short code is already taken.
	// Postgres will enforce the same rule with a PRIMARY KEY / UNIQUE
	// constraint, so the behaviour stays identical after we swap stores.
	ErrCodeExists = errors.New("store: code already exists")
)

// Store is the persistence contract for URL mappings.
//
// Every method takes a context.Context as its first argument. The memory
// store barely needs it, but a database call must be cancellable (client
// disconnects, request timeouts, shutdown), so the interface is designed
// for the real implementation from day one.
type Store interface {
	// Save stores code -> longURL. It must not overwrite an existing code;
	// it returns ErrCodeExists instead.
	Save(ctx context.Context, code, longURL string) error

	// Get returns the long URL for code, or ErrNotFound.
	Get(ctx context.Context, code string) (string, error)
}
