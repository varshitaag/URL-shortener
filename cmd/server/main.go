package main

import (
	"fmt"
	"log"
	"net/http"
)

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	// TODO 1: set status 200 and write the body "ok"
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

func main() {
	// TODO 2: register healthzHandler for the path "/healthz"
	http.HandleFunc("/healthz", healthzHandler)

	// TODO 3: start the server on :8080; if it returns an error, log.Fatal it
	log.Println("server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
