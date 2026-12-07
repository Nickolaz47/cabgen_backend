package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const passwordResetMigrationsDir = "../migrations"

func newPasswordResetTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), passwordResetMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedPasswordReset(t *testing.T, database db.Database,
	reset models.PasswordReset) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO password_reset (
			id, email, token, expires_at
		) VALUES ($1, $2, $3, $4)`,
		reset.ID, reset.Email, reset.Token, reset.ExpiresAt)
	if err != nil {
		t.Fatalf("failed to seed password reset: %v", err)
	}
}

func dropPasswordResetTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS password_reset CASCADE")
	if err != nil {
		t.Fatalf("failed to drop password_reset table: %v", err)
	}
}

func TestNewPasswordResetRepo(t *testing.T) {
	database := newPasswordResetTestDB(t)
	repo := repositories.NewPasswordResetRepo(database)

	assert.NotEmpty(t, repo)
}

func TestPasswordResetRepositoryCreateToken(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Pre-set ID", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)

		reset := testmodels.NewPasswordReset("user@example.com",
			"token-create-success", time.Now().UTC().Add(1*time.Hour))
		reset.ID = uuid.Must(uuid.NewV7())
		expectedID := reset.ID

		err := repo.CreateToken(ctx, &reset)
		assert.NoError(t, err)
		assert.Equal(t, expectedID, reset.ID)
		assert.False(t, reset.CreatedAt.IsZero())

		var dbReset models.PasswordReset
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT id, email, token, expires_at
			 FROM password_reset WHERE token = $1`,
			"token-create-success").Scan(
			&dbReset.ID, &dbReset.Email, &dbReset.Token, &dbReset.ExpiresAt)
		assert.NoError(t, err)
		assert.Equal(t, expectedID, dbReset.ID)
		assert.Equal(t, reset.Email, dbReset.Email)
		assert.Equal(t, reset.Token, dbReset.Token)
		assert.WithinDuration(t, reset.ExpiresAt, dbReset.ExpiresAt,
			time.Microsecond)
	})

	t.Run("Success - Auto-Generated UUIDv7", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)

		reset := models.PasswordReset{
			Email:     "user@example.com",
			Token:     "token-create-auto",
			ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
		}

		err := repo.CreateToken(ctx, &reset)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, reset.ID)
		assert.False(t, reset.CreatedAt.IsZero())
	})

	t.Run("Error", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)
		dropPasswordResetTable(t, database)

		reset := testmodels.NewPasswordReset("user@example.com",
			"token-fail", time.Now().UTC().Add(1*time.Hour))

		err := repo.CreateToken(ctx, &reset)
		assert.Error(t, err)
	})
}

func TestPasswordResetRepositoryGetByToken(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)

		reset := testmodels.NewPasswordReset("user@example.com", "token-get-test",
			time.Now().UTC().Add(1*time.Hour).Truncate(time.Microsecond))
		reset.ID = uuid.Must(uuid.NewV7())
		seedPasswordReset(t, database, reset)

		res, err := repo.GetByToken(ctx, "token-get-test")
		assert.NoError(t, err)
		if assert.NotNil(t, res) {
			assert.Equal(t, reset.ID, res.ID)
			assert.Equal(t, reset.Email, res.Email)
			assert.Equal(t, reset.Token, res.Token)
			assert.WithinDuration(t, reset.ExpiresAt, res.ExpiresAt, time.Second)
		}
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)

		res, err := repo.GetByToken(ctx, "non-existent-token")
		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Error", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)
		dropPasswordResetTable(t, database)

		res, err := repo.GetByToken(ctx, "token-get-test")
		assert.Error(t, err)
		assert.Nil(t, res)
	})
}

func TestPasswordResetRepositoryDeleteTokensByEmail(t *testing.T) {
	ctx := context.Background()
	email := "delete-me@example.com"

	t.Run("Success - Multiple Tokens", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)

		reset1 := testmodels.NewPasswordReset(email, "token-del-1",
			time.Now().UTC().Add(1*time.Hour))
		reset1.ID = uuid.Must(uuid.NewV7())
		reset2 := testmodels.NewPasswordReset(email, "token-del-2",
			time.Now().UTC().Add(1*time.Hour))
		reset2.ID = uuid.Must(uuid.NewV7())
		reset3 := testmodels.NewPasswordReset("keep-me@example.com", "token-keep",
			time.Now().UTC().Add(1*time.Hour))
		reset3.ID = uuid.Must(uuid.NewV7())

		seedPasswordReset(t, database, reset1)
		seedPasswordReset(t, database, reset2)
		seedPasswordReset(t, database, reset3)

		err := repo.DeleteTokensByEmail(ctx, email)
		assert.NoError(t, err)

		var count int64
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM password_reset WHERE email = $1`,
			email).Scan(&count)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), count)

		var keepCount int64
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM password_reset WHERE email = $1`,
			"keep-me@example.com").Scan(&keepCount)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), keepCount)
	})

	t.Run("Success - No Existing Tokens", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)

		err := repo.DeleteTokensByEmail(ctx, email)
		assert.NoError(t, err)
	})

	t.Run("Error", func(t *testing.T) {
		database := newPasswordResetTestDB(t)
		repo := repositories.NewPasswordResetRepo(database)
		dropPasswordResetTable(t, database)

		err := repo.DeleteTokensByEmail(ctx, email)
		assert.Error(t, err)
	})
}
