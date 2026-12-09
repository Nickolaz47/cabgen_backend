package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

var (
	MaxConnectionRetries = 10
	ConnectionRetryDelay = 2 * time.Second
)

type Database interface {
	DB() *sql.DB
	Queries() *sqlc.Queries
	WithTx(ctx context.Context, fn func(q *sqlc.Queries) error) error
	Close() error
}

type database struct {
	db      *sql.DB
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewDatabase(ctx context.Context, driver, dsn string) (Database, error) {
	var (
		sqlDB   *sql.DB
		pool    *pgxpool.Pool
		queries *sqlc.Queries
		err     error
	)

	switch driver {
	case "postgres":
		for attempt := range MaxConnectionRetries {
			pool, err = pgxpool.New(ctx, dsn)
			if err == nil {
				if err = pool.Ping(ctx); err == nil {
					break
				}
			}

			if pool != nil {
				pool.Close()
				pool = nil
			}

			if attempt < MaxConnectionRetries-1 {
				log.Printf(
					"failed to connect to database (attempt %d/%d): %v;"+
						" retrying in %s",
					attempt+1, MaxConnectionRetries, err,
					ConnectionRetryDelay)
				time.Sleep(ConnectionRetryDelay)
			}
		}

		if err != nil {
			return nil, err
		}

		sqlDB = stdlib.OpenDBFromPool(pool)
		queries = sqlc.New(pool)
	default:
		return nil, fmt.Errorf("unknown driver: %s", driver)
	}

	return &database{
		db:      sqlDB,
		pool:    pool,
		queries: queries,
	}, nil
}

func (d *database) DB() *sql.DB {
	return d.db
}

func (d *database) Queries() *sqlc.Queries {
	return d.queries
}

func (d *database) Close() error {
	if d.pool != nil {
		defer d.pool.Close()
	}

	if d.db != nil {
		return d.db.Close()
	}

	return nil
}

func (d *database) WithTx(ctx context.Context,
	fn func(q *sqlc.Queries) error) error {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(d.queries.WithTx(tx)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
