package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

// preload fills a store with initial data so each table case starts from a
// known state.
func preload(t *testing.T, s *MemoryStore, data map[string]string) {
	t.Helper() // makes failures point at the calling test, not at this helper
	for code, u := range data {
		if err := s.Save(context.Background(), code, u); err != nil {
			t.Fatalf("preload %q: %v", code, err)
		}
	}
}

func TestMemoryStore_Get(t *testing.T) {
	// Table-driven test: each row is one scenario. Adding a case later
	// means adding one row, not writing a new function.
	tests := []struct {
		name    string
		preload map[string]string
		code    string
		wantURL string
		wantErr error
	}{
		{
			name:    "existing code",
			preload: map[string]string{"abc": "https://example.com"},
			code:    "abc",
			wantURL: "https://example.com",
		},
		{
			name:    "missing code",
			preload: map[string]string{},
			code:    "zzz",
			wantErr: ErrNotFound,
		},
		{
			// base62 codes are case-sensitive: "abc" and "ABC" are
			// different codes. Worth pinning down in a test.
			name:    "lookup is case sensitive",
			preload: map[string]string{"abc": "https://example.com"},
			code:    "ABC",
			wantErr: ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewMemoryStore()
			preload(t, s, tc.preload)

			got, err := s.Get(context.Background(), tc.code)

			// errors.Is works with wrapped errors too; == would not.
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Get error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.wantURL {
				t.Errorf("Get url = %q, want %q", got, tc.wantURL)
			}
		})
	}
}

func TestMemoryStore_Save(t *testing.T) {
	tests := []struct {
		name       string
		preload    map[string]string
		code       string
		url        string
		wantErr    error
		wantStored string // what Get should return afterwards
	}{
		{
			name:       "new code is saved",
			preload:    map[string]string{},
			code:       "abc",
			url:        "https://example.com",
			wantStored: "https://example.com",
		},
		{
			// The original mapping must survive: a duplicate Save must not
			// silently hijack an existing short link.
			name:       "duplicate code is rejected and original kept",
			preload:    map[string]string{"abc": "https://original.com"},
			code:       "abc",
			url:        "https://attacker.com",
			wantErr:    ErrCodeExists,
			wantStored: "https://original.com",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewMemoryStore()
			preload(t, s, tc.preload)

			err := s.Save(context.Background(), tc.code, tc.url)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Save error = %v, want %v", err, tc.wantErr)
			}

			got, err := s.Get(context.Background(), tc.code)
			if err != nil {
				t.Fatalf("Get after Save: %v", err)
			}
			if got != tc.wantStored {
				t.Errorf("stored url = %q, want %q", got, tc.wantStored)
			}
		})
	}
}

func TestMemoryStore_CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancelled before we even call the store

	s := NewMemoryStore()
	if err := s.Save(ctx, "abc", "https://example.com"); !errors.Is(err, context.Canceled) {
		t.Errorf("Save with cancelled ctx = %v, want context.Canceled", err)
	}
}

// TestMemoryStore_Concurrent hammers the store from many goroutines.
// Run with `go test -race`. To SEE the race detector work, temporarily
// comment out the Lock/Unlock calls in memory.go and run this again.
func TestMemoryStore_Concurrent(t *testing.T) {
	s := NewMemoryStore()
	ctx := context.Background()

	const n = 100
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(2) // two goroutines per iteration: one writer, one reader

		// Writer: saves a unique code.
		go func(i int) {
			defer wg.Done()
			code := fmt.Sprintf("code-%d", i)
			if err := s.Save(ctx, code, "https://example.com/"+code); err != nil {
				// t.Errorf is safe to call from goroutines (t.Fatalf is not).
				t.Errorf("Save(%q): %v", code, err)
			}
		}(i)

		// Reader: reads the same key at the same time. It may or may not
		// be there yet; both outcomes are fine. We only care that there is
		// no data race.
		go func(i int) {
			defer wg.Done()
			_, _ = s.Get(ctx, fmt.Sprintf("code-%d", i))
		}(i)
	}

	wg.Wait() // block until every goroutine has finished

	// Every write must be visible afterwards.
	for i := 0; i < n; i++ {
		code := fmt.Sprintf("code-%d", i)
		want := "https://example.com/" + code
		if got, err := s.Get(ctx, code); err != nil || got != want {
			t.Errorf("Get(%q) = %q, %v; want %q, nil", code, got, err, want)
		}
	}
}
