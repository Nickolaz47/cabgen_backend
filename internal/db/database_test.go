package db_test

import (
	"context"
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testPostgresDSN string

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx,
		"postgres:18-alpine",
		tcpostgres.WithDatabase("test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		log.Fatalf("failed to start postgres container: %v", err)
	}
	defer container.Terminate(ctx)

	testPostgresDSN, err = container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("failed to build connection string: %v", err)
	}

	database, err := db.NewDatabase(ctx, "postgres", testPostgresDSN)
	if err != nil {
		log.Fatalf("failed to connect to test postgres: %v", err)
	}

	if err := goose.Up(database.DB(), "../migrations"); err != nil {
		database.Close()
		log.Fatalf("failed to run migrations: %v", err)
	}
	database.Close()

	return m.Run()
}

func TestNewDatabase(t *testing.T) {
	ctx := context.Background()

	t.Run("Success with postgres", func(t *testing.T) {
		database, err := db.NewDatabase(ctx, "postgres", testPostgresDSN)

		assert.NoError(t, err)
		assert.NotNil(t, database)
		if database != nil {
			assert.NoError(t, database.Close())
		}
	})

	t.Run("Unknown driver", func(t *testing.T) {
		database, err := db.NewDatabase(ctx, "unknown", "dsn")

		assert.Error(t, err)
		assert.Nil(t, database)
		assert.Contains(t, err.Error(), "unknown driver")
	})

	t.Run("Postgres retries on unreachable DSN", func(t *testing.T) {
		originalRetries := db.MaxConnectionRetries
		originalDelay := db.ConnectionRetryDelay
		defer func() {
			db.MaxConnectionRetries = originalRetries
			db.ConnectionRetryDelay = originalDelay
		}()

		db.MaxConnectionRetries = 3
		db.ConnectionRetryDelay = time.Millisecond

		database, err := db.NewDatabase(ctx, "postgres",
			"host=localhost user=x password=x dbname=x port=1")

		assert.Error(t, err)
		assert.Nil(t, database)
	})
}

func TestDB(t *testing.T) {
	ctx := context.Background()

	database, err := db.NewDatabase(ctx, "postgres", testPostgresDSN)
	assert.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	sqlDB := database.DB()
	assert.NotNil(t, sqlDB)
	assert.NoError(t, sqlDB.PingContext(ctx))
}

func TestQueries(t *testing.T) {
	ctx := context.Background()

	database, err := db.NewDatabase(ctx, "postgres", testPostgresDSN)
	assert.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	assert.NotNil(t, database.Queries())
}

func TestWithTx(t *testing.T) {
	ctx := context.Background()

	database, err := db.NewDatabase(ctx, "postgres", testPostgresDSN)
	assert.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	t.Run("Commit", func(t *testing.T) {
		var createdID uuid.UUID

		err := database.WithTx(ctx, func(q *sqlc.Queries) error {
			lab, err := q.CreateLaboratory(ctx, sqlc.CreateLaboratoryParams{
				Name:         "Tx Commit Lab",
				Abbreviation: "TXCL",
				IsActive:     true,
			})
			if err != nil {
				return err
			}
			createdID = lab.ID
			return nil
		})
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, createdID)

		got, err := database.Queries().GetLaboratoryByID(ctx, createdID)
		assert.NoError(t, err)
		assert.Equal(t, "Tx Commit Lab", got.Name)
	})

	t.Run("Rollback", func(t *testing.T) {
		var attemptedID uuid.UUID
		txErr := errors.New("force rollback")

		err := database.WithTx(ctx, func(q *sqlc.Queries) error {
			lab, err := q.CreateLaboratory(ctx, sqlc.CreateLaboratoryParams{
				Name:         "Tx Rollback Lab",
				Abbreviation: "TXRL",
				IsActive:     true,
			})
			if err != nil {
				return err
			}
			attemptedID = lab.ID
			return txErr
		})
		assert.ErrorIs(t, err, txErr)
		assert.NotEqual(t, uuid.Nil, attemptedID)

		_, err = database.Queries().GetLaboratoryByID(ctx, attemptedID)
		assert.ErrorIs(t, err, pgx.ErrNoRows)
	})
}

func TestClose(t *testing.T) {
	ctx := context.Background()

	database, err := db.NewDatabase(ctx, "postgres", testPostgresDSN)
	assert.NoError(t, err)

	err = database.Close()
	assert.NoError(t, err)
	assert.Error(t, database.DB().Ping())
}
