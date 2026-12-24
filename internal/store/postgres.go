package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pgUniqueViolation = "23505"

// PostgresStore persists URL mappings in PostgreSQL using a connection pool.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// Compile-time check that *PostgresStore satisfies Store.
var _ Store = (*PostgresStore)(nil)

// NewPostgresStore returns a PostgresStore backed by the given pgxpool.Pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// Save implements Store.
func (p *PostgresStore) Save(ctx context.Context, code, longURL string) error {
	const query = `
		INSERT INTO urls (short_code, long_url)
		VALUES ($1, $2)
	`
	if _, err := p.pool.Exec(ctx, query, code, longURL); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return ErrCodeExists
		}
		return fmt.Errorf("postgres store: save: %w", err)
	}
	return nil
}

// Get implements Store.
func (p *PostgresStore) Get(ctx context.Context, code string) (string, error) {
	const query = `
		SELECT long_url
		FROM urls
		WHERE short_code = $1
	`
	var longURL string
	if err := p.pool.QueryRow(ctx, query, code).Scan(&longURL); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("postgres store: get: %w", err)
	}
	return longURL, nil
}
