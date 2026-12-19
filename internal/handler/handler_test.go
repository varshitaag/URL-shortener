package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/varshitaag/URL-shortener/internal/store"
)

const testBaseURL = "http://short.test"

// newTestServer builds a fresh handler with an empty in-memory store, so
// tests never share state.
func newTestServer() http.Handler {
	return New(store.NewMemoryStore(), testBaseURL).Routes()
}

// do sends one request through the router and returns the recorded response.
// No network and no real server: ServeHTTP is called directly.
func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var reader io.Reader // stays nil when there is no body
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	rec := do(newTestServer(), http.MethodGet, "/healthz", "")

	// If "/{code}" had won the routing, we would get a 404 JSON error here.
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "ok\n" {
		t.Errorf("body = %q, want %q", got, "ok\n")
	}
}

// TestShorten reads like a specification of POST /shorten.
func TestShorten(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid https url", `{"url":"https://example.com/path?q=1"}`, http.StatusCreated},
		{"valid http url", `{"url":"http://example.com"}`, http.StatusCreated},
		{"malformed json", `{"url":`, http.StatusBadRequest},
		{"not json at all", `hello`, http.StatusBadRequest},
		{"empty url", `{"url":""}`, http.StatusBadRequest},
		{"missing url field", `{}`, http.StatusBadRequest},
		{"whitespace only url", `{"url":"   "}`, http.StatusBadRequest},
		{"javascript scheme", `{"url":"javascript:alert(1)"}`, http.StatusBadRequest},
		{"ftp scheme", `{"url":"ftp://example.com/file"}`, http.StatusBadRequest},
		{"scheme but no host", `{"url":"http://"}`, http.StatusBadRequest},
		{"no scheme", `{"url":"example.com"}`, http.StatusBadRequest},
		{
			"url longer than 2048 chars",
			`{"url":"https://example.com/` + strings.Repeat("a", 2100) + `"}`,
			http.StatusBadRequest,
		},
		{
			"body larger than 1 MiB",
			`{"url":"https://example.com/` + strings.Repeat("a", 2<<20) + `"}`,
			http.StatusRequestEntityTooLarge,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(newTestServer(), http.MethodPost, "/shorten", tc.body)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body: %.200s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var resp map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("response is not valid JSON: %v", err)
			}

			if tc.wantStatus == http.StatusCreated {
				if resp["short_code"] == "" {
					t.Error("short_code is empty")
				}
				if !strings.HasPrefix(resp["short_url"], testBaseURL+"/") {
					t.Errorf("short_url = %q, want prefix %q", resp["short_url"], testBaseURL+"/")
				}
			} else if resp["error"] == "" {
				t.Error("error response has no \"error\" message")
			}
		})
	}
}

func TestShorten_WrongMethod(t *testing.T) {
	// The path exists but not for PUT, so the mux itself answers 405.
	rec := do(newTestServer(), http.MethodPut, "/shorten", `{"url":"https://example.com"}`)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestRedirect_UnknownCode(t *testing.T) {
	rec := do(newTestServer(), http.MethodGet, "/doesnotexist", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

// TestShortenThenRedirect is the end-to-end flow through the real router
// and a real (in-memory) store.
func TestShortenThenRedirect(t *testing.T) {
	srv := newTestServer()
	const target = "https://example.com/some/very/long/path?x=1"

	// 1. Create the short link.
	rec := do(srv, http.MethodPost, "/shorten", `{"url":"`+target+`"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("shorten status = %d, want %d", rec.Code, http.StatusCreated)
	}
	var created struct {
		ShortCode string `json:"short_code"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode shorten response: %v", err)
	}

	// 2. Follow it. httptest does not follow redirects, so we can inspect
	//    the 302 and its Location header directly.
	rec = do(srv, http.MethodGet, "/"+created.ShortCode, "")
	if rec.Code != http.StatusFound {
		t.Fatalf("redirect status = %d, want %d", rec.Code, http.StatusFound)
	}
	if loc := rec.Header().Get("Location"); loc != target {
		t.Errorf("Location = %q, want %q", loc, target)
	}
}

func TestShorten_GeneratesDistinctCodes(t *testing.T) {
	srv := newTestServer()
	seen := map[string]bool{}

	for i := 0; i < 20; i++ {
		rec := do(srv, http.MethodPost, "/shorten", `{"url":"https://example.com"}`)
		var resp shortenResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatal(err)
		}
		if seen[resp.ShortCode] {
			t.Fatalf("duplicate code generated: %q", resp.ShortCode)
		}
		seen[resp.ShortCode] = true
	}
}
