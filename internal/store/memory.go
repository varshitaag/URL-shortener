package store

import (
	"context"
	"sync"
)

// MemoryStore keeps mappings in a Go map. Data is lost on restart, which is
// fine for development and tests.
//
// Every HTTP request runs in its own goroutine, so many goroutines will touch
// this map at once. A plain map is NOT safe for that (concurrent read+write
// can even crash the program), hence the mutex.
type MemoryStore struct {
	// sync.RWMutex allows many concurrent readers OR one writer. Redirects
	// (reads) outnumber creations (writes) roughly 100:1, so readers should
	// not block each other. A plain sync.Mutex would serialize every lookup.
	mu   sync.RWMutex
	data map[string]string
}

// Compile-time check that *MemoryStore satisfies Store. If a method is
// missing or has the wrong signature, the build fails here with a clear
// message instead of somewhere far away in main.go.
var _ Store = (*MemoryStore)(nil)

// NewMemoryStore is a constructor. The map must be initialised: writing to a
// nil map panics.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]string)}
}

// Save implements Store.
func (m *MemoryStore) Save(ctx context.Context, code, longURL string) error {
	// Honour cancellation even though we do no I/O, so the behaviour matches
	// what the Postgres implementation will do.
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()         // exclusive lock: we are writing
	defer m.mu.Unlock() // defer guarantees unlock on every return path

	// The existence check and the write must happen under the SAME lock.
	// If we checked under a read lock and wrote under a second lock, two
	// goroutines could both pass the check and overwrite each other.
	if _, exists := m.data[code]; exists {
		return ErrCodeExists
	}
	m.data[code] = longURL
	return nil
}

// Get implements Store.
func (m *MemoryStore) Get(ctx context.Context, code string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	m.mu.RLock() // shared lock: many readers can hold it simultaneously
	defer m.mu.RUnlock()

	longURL, ok := m.data[code]
	if !ok {
		return "", ErrNotFound
	}
	return longURL, nil
}
