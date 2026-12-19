package main

import (
	"log"
	"net/http"

	"github.com/varshitaag/URL-shortener/internal/handler"
	"github.com/varshitaag/URL-shortener/internal/store"
)

func main() {
	s := store.NewMemoryStore()
	h := handler.New(s, "http://localhost:8080")

	// TODO 3: start the server on :8080; if it returns an error, log.Fatal it
	log.Println("server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", h.Routes()))
}
