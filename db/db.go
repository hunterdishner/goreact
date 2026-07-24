package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB wraps a PostgreSQL connection pool.
type DB struct {
	conn *pgxpool.Pool
}

// New connects to PostgreSQL with retry until the database is reachable.
func New(ctx context.Context, url string) (*DB, error) {
	conn, err := connectWithRetry(ctx, url)
	if err != nil {
		return nil, err
	}
	return &DB{conn: conn}, nil
}

func connectWithRetry(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	for i := 0; i < 10; i++ {
		if err := pool.Ping(ctx); err == nil {
			return pool, nil
		}
		if i < 9 {
			time.Sleep(time.Second)
		}
	}

	pool.Close()
	return nil, fmt.Errorf("connect to database after 10 attempts")
}

// Close releases the connection pool.
func (d *DB) Close() {
	if d.conn != nil {
		d.conn.Close()
	}
}

// Conn returns the underlying pgx pool.
func (d *DB) Conn() *pgxpool.Pool {
	return d.conn
}

// Ping checks database connectivity.
func (d *DB) Ping(ctx context.Context) error {
	return d.conn.Ping(ctx)
}
