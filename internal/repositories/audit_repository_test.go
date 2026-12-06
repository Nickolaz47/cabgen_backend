package repositories_test

import (
	"context"
	"database/sql"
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

const auditMigrationsDir = "../migrations"

func newAuditTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), auditMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedAuditAdmin(t *testing.T, database db.Database) models.User {
	t.Helper()

	countryID := seedCountry(t, database, "BR", map[string]string{"en": "Brazil"})
	admin := testmodels.NewAdminLoginUser()
	admin.CountryID = countryID
	seedUser(t, database, admin)

	return admin
}

func seedAudit(t *testing.T, database db.Database, audit models.Audit) {
	t.Helper()

	var metadata any
	if audit.Metadata != nil {
		metadata = *audit.Metadata
	}

	var userID any
	if audit.UserID != nil {
		userID = *audit.UserID
	}

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO audit (
			id, event, source, status, metadata, user_id, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $7
		)`,
		audit.ID, audit.Event, audit.Source, audit.Status,
		metadata, userID, audit.CreatedAt)
	if err != nil {
		t.Fatalf("failed to seed audit: %v", err)
	}
}

func dropAuditTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS audit CASCADE")
	if err != nil {
		t.Fatalf("failed to drop audit table: %v", err)
	}
}

func TestNewAuditRepo(t *testing.T) {
	database := newAuditTestDB(t)
	auditRepo := repositories.NewAuditRepository(database)

	assert.NotEmpty(t, auditRepo)
}

func TestGetAuditLogs(t *testing.T) {
	ctx := context.Background()

	setupAudits := func(t *testing.T) (db.Database, repositories.AuditRepository,
		models.User, models.Audit, models.Audit, models.Audit) {
		t.Helper()

		database := newAuditTestDB(t)
		auditRepo := repositories.NewAuditRepository(database)
		admin := seedAuditAdmin(t, database)

		loginAudit := testmodels.NewAudit(models.AuditEventLogin, "10.0.0.1",
			"{}", 200)
		loginAudit.ID = uuid.Must(uuid.NewV7())
		loginAudit.CreatedAt = time.Date(2026, 1, 2, 10, 30, 0, 0, time.UTC)

		failedAudit := testmodels.NewAudit(models.AuditEventLoginFailed,
			"10.0.0.99", "{}", 401)
		failedAudit.ID = uuid.Must(uuid.NewV7())
		failedAudit.CreatedAt = time.Date(2026, 1, 2, 0, 0, 30, 0, time.UTC)
		failedAudit.UserID = nil
		failedAudit.User = nil

		deleteAudit := testmodels.NewAudit(models.AuditEventAdminUsersDelete,
			"192.168.0.1", "{}", 200)
		deleteAudit.ID = uuid.Must(uuid.NewV7())
		deleteAudit.CreatedAt = time.Date(2026, 1, 3, 8, 0, 0, 0, time.UTC)

		seedAudit(t, database, loginAudit)
		seedAudit(t, database, failedAudit)
		seedAudit(t, database, deleteAudit)

		return database, auditRepo, admin, loginAudit, failedAudit, deleteAudit
	}

	t.Run("Success - Without Filter", func(t *testing.T) {
		_, auditRepo, admin, loginAudit, failedAudit, deleteAudit := setupAudits(t)

		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{})

		assert.NoError(t, err)
		assert.Len(t, auditLogs, 3)
		assert.Equal(t, deleteAudit.ID, auditLogs[0].ID)
		assert.Equal(t, loginAudit.ID, auditLogs[1].ID)
		assert.Equal(t, failedAudit.ID, auditLogs[2].ID)
		assert.NotZero(t, auditLogs[0].CreatedAt)

		if assert.NotNil(t, auditLogs[0].User) {
			assert.Equal(t, admin.ID, auditLogs[0].User.ID)
			assert.Equal(t, admin.Username, auditLogs[0].User.Username)
		}
		assert.Nil(t, auditLogs[2].UserID)
		assert.Nil(t, auditLogs[2].User)
	})

	t.Run("Success - Filter by Event", func(t *testing.T) {
		_, auditRepo, _, loginAudit, _, _ := setupAudits(t)

		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{
			Event: models.AuditEventLogin,
		})

		assert.NoError(t, err)
		assert.Len(t, auditLogs, 1)
		assert.Equal(t, loginAudit.ID, auditLogs[0].ID)
		assert.Equal(t, models.AuditEventLogin, auditLogs[0].Event)
	})

	t.Run("Success - Filter by Source Partial IP", func(t *testing.T) {
		_, auditRepo, _, loginAudit, failedAudit, _ := setupAudits(t)

		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{
			Source: "10.0.",
		})

		assert.NoError(t, err)
		assert.Len(t, auditLogs, 2)

		ids := []string{auditLogs[0].ID.String(), auditLogs[1].ID.String()}
		assert.Contains(t, ids, loginAudit.ID.String())
		assert.Contains(t, ids, failedAudit.ID.String())
	})

	t.Run("Success - Filter by Status", func(t *testing.T) {
		_, auditRepo, _, _, failedAudit, _ := setupAudits(t)

		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{
			Status: 401,
		})

		assert.NoError(t, err)
		assert.Len(t, auditLogs, 1)
		assert.Equal(t, failedAudit.ID, auditLogs[0].ID)
		assert.Equal(t, 401, auditLogs[0].Status)
	})

	t.Run("Success - Filter by Date", func(t *testing.T) {
		_, auditRepo, _, loginAudit, failedAudit, deleteAudit := setupAudits(t)

		date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{
			Date: &date,
		})

		assert.NoError(t, err)
		assert.Len(t, auditLogs, 2)

		ids := []string{auditLogs[0].ID.String(), auditLogs[1].ID.String()}
		assert.Contains(t, ids, loginAudit.ID.String())
		assert.Contains(t, ids, failedAudit.ID.String())
		assert.NotContains(t, ids, deleteAudit.ID.String())
	})

	t.Run("Success - Filter by User ID", func(t *testing.T) {
		_, auditRepo, admin, loginAudit, _, deleteAudit := setupAudits(t)

		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{
			UserID: &admin.ID,
		})

		assert.NoError(t, err)
		assert.Len(t, auditLogs, 2)

		ids := []string{auditLogs[0].ID.String(), auditLogs[1].ID.String()}
		assert.Contains(t, ids, loginAudit.ID.String())
		assert.Contains(t, ids, deleteAudit.ID.String())
	})

	t.Run("Success - Combined Filters", func(t *testing.T) {
		_, auditRepo, _, loginAudit, _, _ := setupAudits(t)

		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{
			Event:  models.AuditEventLogin,
			Status: 200,
		})

		assert.NoError(t, err)
		assert.Len(t, auditLogs, 1)
		assert.Equal(t, loginAudit.ID, auditLogs[0].ID)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAuditTestDB(t)
		auditRepo := repositories.NewAuditRepository(database)
		dropAuditTable(t, database)

		auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{})

		assert.Empty(t, auditLogs)
		assert.Error(t, err)
	})
}

func TestCreateAudit(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newAuditTestDB(t)
		auditRepo := repositories.NewAuditRepository(database)
		seedAuditAdmin(t, database)

		preID := uuid.Must(uuid.NewV7())
		audit := testmodels.NewAudit(models.AuditEventLogin, "10.0.0.1", `{"ok":true}`, 200)
		audit.ID = preID
		audit.CreatedAt = time.Time{}

		err := auditRepo.CreateAudit(ctx, &audit)
		assert.NoError(t, err)
		assert.Equal(t, preID, audit.ID)
		assert.False(t, audit.CreatedAt.IsZero())

		var event, source, metadata string
		var status int
		var userID uuid.UUID
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT event, source, status, metadata::text, user_id
			 FROM audit WHERE id = $1`,
			audit.ID).Scan(&event, &source, &status, &metadata, &userID)

		assert.NoError(t, err)
		assert.Equal(t, audit.Event, event)
		assert.Equal(t, audit.Source, source)
		assert.Equal(t, audit.Status, status)
		assert.JSONEq(t, *audit.Metadata, metadata)
		assert.Equal(t, *audit.UserID, userID)
	})

	t.Run("Success - Without User", func(t *testing.T) {
		database := newAuditTestDB(t)
		auditRepo := repositories.NewAuditRepository(database)

		auditWithoutUser := models.Audit{
			Event:  models.AuditEventLoginFailed,
			Source: "10.0.0.1",
			Status: 401,
		}

		err := auditRepo.CreateAudit(ctx, &auditWithoutUser)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, auditWithoutUser.ID)
		assert.False(t, auditWithoutUser.CreatedAt.IsZero())

		var userID sql.NullString
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT user_id::text FROM audit WHERE id = $1`,
			auditWithoutUser.ID).Scan(&userID)

		assert.NoError(t, err)
		assert.False(t, userID.Valid)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAuditTestDB(t)
		auditRepo := repositories.NewAuditRepository(database)
		dropAuditTable(t, database)

		err := auditRepo.CreateAudit(ctx, &models.Audit{})

		assert.Error(t, err)
	})
}

func TestAuditUserDeletionKeepsAuditLog(t *testing.T) {
	ctx := context.Background()

	database := newAuditTestDB(t)
	auditRepo := repositories.NewAuditRepository(database)
	userRepo := repositories.NewUserRepo(database)

	admin := seedAuditAdmin(t, database)
	audit := testmodels.NewAudit(models.AuditEventLogin, "10.0.0.1", "{}", 200)
	audit.ID = uuid.Must(uuid.NewV7())
	seedAudit(t, database, audit)

	err := userRepo.DeleteUser(ctx, &admin)
	assert.NoError(t, err)

	auditLogs, err := auditRepo.GetAuditLogs(ctx, models.AuditFilter{})

	assert.NoError(t, err)
	assert.Len(t, auditLogs, 1)
	assert.Equal(t, audit.ID, auditLogs[0].ID)
	assert.Nil(t, auditLogs[0].UserID)
	assert.Nil(t, auditLogs[0].User)
}
