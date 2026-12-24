package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/varshitaag/URL-shortener/internal/handler"
	"github.com/varshitaag/URL-shortener/internal/store"
)

func main() {
	// Cancel ctx when the process receives Ctrl+C (Interrupt) or SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var s store.Store
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			log.Fatalf("connect postgres: %v", err)
		}
		defer pool.Close()

		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err != nil {
			pool.Close()
			log.Fatalf("ping postgres: %v", err)
		}

		s = store.NewPostgresStore(pool)
		log.Println("using postgres store")
	} else {
		s = store.NewMemoryStore()
		log.Println("DATABASE_URL not set; using in-memory store")
	}

	h := handler.New(s, "http://localhost:8080")

	srv := &http.Server{
		Addr:    ":8080",
		Handler: h.Routes(),
	}

	// Start the server in a goroutine so main can wait for a shutdown signal.
	errCh := make(chan error, 1)
	go func() {
		log.Println("server listening on :8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("server error: %v", err)
		}
		return
	case <-ctx.Done():
		stop()
	}

	log.Println("shutting down gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
