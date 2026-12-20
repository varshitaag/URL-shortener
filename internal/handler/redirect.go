package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/varshitaag/URL-shortener/internal/store"
)

// Redirect handles GET /{code}. This is the hot path: roughly 99% of all
// traffic lands here, so keep it small and fast.
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	// PathValue returns what matched {code} in the route pattern.
	code := r.PathValue("code")

	longURL, err := h.store.Get(r.Context(), code)
	if err != nil {
		// errors.Is, not string comparison (see store.ErrNotFound).
		if errors.Is(err, store.ErrNotFound) {

			writeError(w, http.StatusNotFound, "short link not found")
			return
		}
		log.Printf("redirect: get %q: %v", code, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// 302 Found, not 301: browsers do not cache it, so every click reaches us
	// (needed for analytics and expiry). See ADR 0004.
	http.Redirect(w, r, longURL, http.StatusFound)
}
