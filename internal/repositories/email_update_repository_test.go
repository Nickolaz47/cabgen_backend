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

const emailUpdateMigrationsDir = "../migrations"

func newEmailUpdateTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), emailUpdateMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedEmailUpdateRequest(t *testing.T, database db.Database,
	req models.EmailUpdateRequest) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO email_update (
			id, user_id, old_email, new_email, token, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6)`,
		req.ID, req.UserID, req.OldEmail, req.NewEmail,
		req.Token, req.ExpiresAt)
	if err != nil {
		t.Fatalf("failed to seed email update request: %v", err)
	}
}

func dropEmailUpdateTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS email_update CASCADE")
	if err != nil {
		t.Fatalf("failed to drop email_update table: %v", err)
	}
}

func TestNewEmailUpdateRepo(t *testing.T) {
	database := newEmailUpdateTestDB(t)
	repo := repositories.NewEmailUpdateRepo(database)

	assert.NotEmpty(t, repo)
}

func TestEmailUpdateRepositoryCreateRequest(t *testing.T) {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())

	t.Run("Success - Pre-set ID", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)

		req := testmodels.NewEmailUpdateRequest(userID,
			"old@example.com", "new@example.com",
			"token-create-success", time.Now().UTC().Add(1*time.Hour))
		req.ID = uuid.Must(uuid.NewV7())
		expectedID := req.ID

		err := repo.CreateRequest(ctx, &req)
		assert.NoError(t, err)
		assert.Equal(t, expectedID, req.ID)
		assert.False(t, req.CreatedAt.IsZero())

		var dbReq models.EmailUpdateRequest
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT id, user_id, old_email, new_email, token, expires_at
			 FROM email_update WHERE token = $1`,
			"token-create-success").Scan(
			&dbReq.ID, &dbReq.UserID, &dbReq.OldEmail, &dbReq.NewEmail,
			&dbReq.Token, &dbReq.ExpiresAt)
		assert.NoError(t, err)
		assert.Equal(t, expectedID, dbReq.ID)
		assert.Equal(t, req.OldEmail, dbReq.OldEmail)
		assert.Equal(t, req.NewEmail, dbReq.NewEmail)
		assert.Equal(t, userID, dbReq.UserID)
		assert.WithinDuration(t, req.ExpiresAt, dbReq.ExpiresAt, time.Microsecond)
	})

	t.Run("Success - Auto-Generated UUIDv7", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)

		req := models.EmailUpdateRequest{
			UserID:    userID,
			OldEmail:  "old@example.com",
			NewEmail:  "new@example.com",
			Token:     "token-create-auto",
			ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
		}

		err := repo.CreateRequest(ctx, &req)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, req.ID)
		assert.False(t, req.CreatedAt.IsZero())
	})

	t.Run("Error", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)
		dropEmailUpdateTable(t, database)

		req := testmodels.NewEmailUpdateRequest(userID,
			"old@example.com", "new@example.com",
			"token-fail", time.Now().UTC().Add(1*time.Hour))

		err := repo.CreateRequest(ctx, &req)
		assert.Error(t, err)
	})
}

func TestEmailUpdateRepositoryGetByToken(t *testing.T) {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())

	t.Run("Success", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)

		req := testmodels.NewEmailUpdateRequest(userID,
			"old@example.com", "new@example.com",
			"token-get-test",
			time.Now().UTC().Add(1*time.Hour).Truncate(time.Microsecond))
		req.ID = uuid.Must(uuid.NewV7())
		seedEmailUpdateRequest(t, database, req)

		res, err := repo.GetByToken(ctx, "token-get-test")
		assert.NoError(t, err)
		if assert.NotNil(t, res) {
			assert.Equal(t, req.ID, res.ID)
			assert.Equal(t, req.UserID, res.UserID)
			assert.Equal(t, req.OldEmail, res.OldEmail)
			assert.Equal(t, req.NewEmail, res.NewEmail)
			assert.Equal(t, req.Token, res.Token)
			assert.WithinDuration(t, req.ExpiresAt, res.ExpiresAt, time.Second)
		}
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)

		res, err := repo.GetByToken(ctx, "non-existent-token")
		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Error", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)
		dropEmailUpdateTable(t, database)

		res, err := repo.GetByToken(ctx, "token-get-test")
		assert.Error(t, err)
		assert.Nil(t, res)
	})
}

func TestEmailUpdateRepositoryDeleteRequestsByUserID(t *testing.T) {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	otherUserID := uuid.Must(uuid.NewV7())

	t.Run("Success - Multiple Requests", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)

		req1 := testmodels.NewEmailUpdateRequest(userID,
			"old1@example.com", "new1@example.com",
			"token-del-1", time.Now().UTC().Add(1*time.Hour))
		req1.ID = uuid.Must(uuid.NewV7())
		req2 := testmodels.NewEmailUpdateRequest(userID,
			"old2@example.com", "new2@example.com",
			"token-del-2", time.Now().UTC().Add(1*time.Hour))
		req2.ID = uuid.Must(uuid.NewV7())
		req3 := testmodels.NewEmailUpdateRequest(otherUserID,
			"old3@example.com", "new3@example.com",
			"token-keep", time.Now().UTC().Add(1*time.Hour))
		req3.ID = uuid.Must(uuid.NewV7())

		seedEmailUpdateRequest(t, database, req1)
		seedEmailUpdateRequest(t, database, req2)
		seedEmailUpdateRequest(t, database, req3)

		err := repo.DeleteRequestsByUserID(ctx, userID)
		assert.NoError(t, err)

		var count int64
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM email_update WHERE user_id = $1`,
			userID).Scan(&count)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), count)

		var keepCount int64
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM email_update WHERE user_id = $1`,
			otherUserID).Scan(&keepCount)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), keepCount)
	})

	t.Run("Success - No Existing Requests", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)

		err := repo.DeleteRequestsByUserID(ctx, userID)
		assert.NoError(t, err)
	})

	t.Run("Error", func(t *testing.T) {
		database := newEmailUpdateTestDB(t)
		repo := repositories.NewEmailUpdateRepo(database)
		dropEmailUpdateTable(t, database)

		err := repo.DeleteRequestsByUserID(ctx, userID)
		assert.Error(t, err)
	})
}
