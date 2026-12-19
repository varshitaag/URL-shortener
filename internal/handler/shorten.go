package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
)

const (
	maxBodyBytes = 1 << 20 // 1 MiB: far more than any legitimate request
	maxURLLength = 2048    // common practical limit for URLs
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

	code := h.nextCode()

	// r.Context() is cancelled if the client disconnects, so a slow
	// database call is abandoned instead of wasting work.
	if err := h.store.Save(r.Context(), code, longURL); err != nil {
		// Log the real error for us; give the client a generic message so
		// we never leak internals.
		log.Printf("shorten: save %q: %v", code, err)
		writeError(w, http.StatusInternalServerError, "could not create short link")
		return
	}

	writeJSON(w, http.StatusCreated, shortenResponse{
		ShortCode: code,
		ShortURL:  h.baseURL + "/" + code,
	})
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
