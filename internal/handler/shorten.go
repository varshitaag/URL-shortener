package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/varshitaag/URL-shortener/internal/store"
)

const (
	maxBodyBytes    = 1 << 20 // 1 MiB: far more than any legitimate request
	maxURLLength    = 2048    // common practical limit for URLs
	maxSaveAttempts = 1000    // cap retries after a restart resets the in-memory counter
)

// shortenRequest is the JSON body of POST /shorten.
// The struct tag maps the JSON key "url" to the Go field URL.
type shortenRequest struct {
	URL string `json:"url"`
}

// shortenResponse is the JSON body returned on success.
type shortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
}

// Shorten handles POST /shorten.
func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	// Cap the body size BEFORE reading. Without this, a client could stream
	// gigabytes at us and exhaust memory. Reading past the limit produces a
	// *http.MaxBytesError.
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) { // errors.As: "is this error (or one it wraps) of this type?"
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	longURL := strings.TrimSpace(req.URL)
	if err := validateURL(longURL); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// r.Context() is cancelled if the client disconnects, so a slow
	// database call is abandoned instead of wasting work.
	code, err := h.saveUniqueCode(r.Context(), longURL)
	if err != nil {
		// Log the real error for us; give the client a generic message so
		// we never leak internals.
		log.Printf("shorten: save: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create short link")
		return
	}

	writeJSON(w, http.StatusCreated, shortenResponse{
		ShortCode: code,
		ShortURL:  h.baseURL + "/" + code,
	})
}

// saveUniqueCode generates short codes and advances past collisions (ErrCodeExists),
// e.g. when the in-memory counter restarts at 1 against an existing database.
func (h *Handler) saveUniqueCode(ctx context.Context, longURL string) (string, error) {
	for range maxSaveAttempts {
		code := h.nextCode()
		err := h.store.Save(ctx, code, longURL)
		if err == nil {
			return code, nil
		}
		if !errors.Is(err, store.ErrCodeExists) {
			return "", err
		}
	}
	return "", errors.New("exhausted short code retries")
}

// validateURL decides whether we are willing to redirect people to raw.
//
// Never trust input. url.Parse is very lenient (it accepts many odd strings),
// so we check the pieces ourselves. The scheme check is a security control:
// without it, someone could shorten "javascript:alert(1)" and turn our domain
// into a vehicle for script injection and phishing.
func validateURL(raw string) error {
	if raw == "" {
		return errors.New("url is required")
	}
	if len(raw) > maxURLLength {
		return errors.New("url is too long (max 2048 characters)")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("url is malformed")
	}

	// url.Parse lowercases the scheme, so "HTTP://" is handled too.
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}

	// Hostname() strips the port, so "http://:8080" is correctly rejected.
	if u.Hostname() == "" {
		return errors.New("url must include a host")
	}
	return nil
}
