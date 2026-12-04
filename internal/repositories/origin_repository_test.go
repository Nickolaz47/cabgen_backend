package repositories_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const originsMigrationsDir = "../migrations"

func newOriginTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), originsMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedOrigin(t *testing.T, database db.Database, ID uuid.UUID,
	names map[string]string, isActive bool) {
	t.Helper()

	namesJSON, err := json.Marshal(names)
	if err != nil {
		t.Fatalf("failed to marshal names: %v", err)
	}

	_, err = database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO origins (id, names, is_active)
         VALUES ($1, $2, $3)`,
		ID, string(namesJSON), isActive)
	if err != nil {
		t.Fatalf("failed to seed origin: %v", err)
	}
}

func dropOriginsTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS origins CASCADE")
	if err != nil {
		t.Fatalf("failed to drop origins table: %v", err)
	}
}

func TestNewOriginRepo(t *testing.T) {
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	assert.NotEmpty(t, originRepo)
}

func TestGetOrigins(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	origin := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"}, true)
	seedOrigin(t, database, origin.ID, origin.Names, origin.IsActive)

	t.Run("Success", func(t *testing.T) {
		origins, err := originRepo.GetOrigins(ctx)

		expected := []models.Origin{origin}

		assert.NoError(t, err)
		assert.Equal(t, expected, origins)
	})

	t.Run("Error", func(t *testing.T) {
		dropOriginsTable(t, database)

		origins, err := originRepo.GetOrigins(ctx)

		assert.Empty(t, origins)
		assert.Error(t, err)
	})
}

func TestGetActiveOrigins(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	origin := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"}, true)
	origin2 := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Alimentar", "en": "Food", "es": "Alimentaria"}, false)
	seedOrigin(t, database, origin.ID, origin.Names, origin.IsActive)
	seedOrigin(t, database, origin2.ID, origin2.Names, origin2.IsActive)

	t.Run("Success", func(t *testing.T) {
		origins, err := originRepo.GetActiveOrigins(ctx)

		expected := []models.Origin{origin}

		assert.NoError(t, err)
		assert.Equal(t, expected, origins)
	})

	t.Run("Error", func(t *testing.T) {
		dropOriginsTable(t, database)

		origins, err := originRepo.GetActiveOrigins(ctx)

		assert.Empty(t, origins)
		assert.Error(t, err)
	})
}

func TestGetOriginByID(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	origin := testmodels.NewOrigin(uuid.NewString(),
		map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"}, true)
	seedOrigin(t, database, origin.ID, origin.Names, origin.IsActive)

	t.Run("Success", func(t *testing.T) {
		resultOrigin, err := originRepo.GetOriginByID(ctx, origin.ID)

		assert.NoError(t, err)
		assert.Equal(t, origin, *resultOrigin)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		resultOrigin, err := originRepo.GetOriginByID(ctx, uuid.New())

		assert.Empty(t, resultOrigin)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropOriginsTable(t, database)

		resultOrigin, err := originRepo.GetOriginByID(ctx, origin.ID)

		assert.Empty(t, resultOrigin)
		assert.Error(t, err)
	})
}

func TestGetOriginsByName(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	origin := testmodels.NewOrigin(
		uuid.New().String(),
		map[string]string{"pt": "Alimentar", "en": "Food", "es": "Alimentaria"},
		true,
	)
	seedOrigin(t, database, origin.ID, origin.Names, origin.IsActive)

	expected := []models.Origin{origin}

	t.Run("Success - Pt", func(t *testing.T) {
		lang := "pt"
		resultOrigins, err := originRepo.GetOriginsByName(ctx, "Alimentar", lang)

		assert.NoError(t, err)
		assert.Equal(t, expected, resultOrigins)
	})

	t.Run("Success - En", func(t *testing.T) {
		lang := "en"
		resultOrigins, err := originRepo.GetOriginsByName(ctx, "Food", lang)

		assert.NoError(t, err)
		assert.Equal(t, expected, resultOrigins)
	})

	t.Run("Success - Es", func(t *testing.T) {
		lang := "es"
		resultOrigins, err := originRepo.GetOriginsByName(ctx, "Alimentaria", lang)

		assert.NoError(t, err)
		assert.Equal(t, expected, resultOrigins)
	})

	t.Run("Error", func(t *testing.T) {
		dropOriginsTable(t, database)

		resultOrigins, err := originRepo.GetOriginsByName(ctx, "", "")

		assert.Empty(t, resultOrigins)
		assert.Error(t, err)
	})
}

func TestGetOriginDuplicate(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	mockOrigin := testmodels.NewOrigin(
		uuid.New().String(),
		map[string]string{"pt": "Alimentar", "en": "Food", "es": "Alimentaria"},
		true,
	)
	seedOrigin(t, database, mockOrigin.ID, mockOrigin.Names, mockOrigin.IsActive)

	t.Run("Success - With ID", func(t *testing.T) {
		origin, err := originRepo.GetOriginDuplicate(ctx, mockOrigin.Names, uuid.New())

		assert.NoError(t, err)
		assert.Equal(t, mockOrigin, *origin)
	})

	t.Run("Success - Without ID", func(t *testing.T) {
		origin, err := originRepo.GetOriginDuplicate(ctx, mockOrigin.Names, uuid.UUID{})

		assert.NoError(t, err)
		assert.Equal(t, mockOrigin, *origin)
	})

	t.Run("Success - Own ID excluded", func(t *testing.T) {
		origin, err := originRepo.GetOriginDuplicate(ctx, mockOrigin.Names, mockOrigin.ID)

		assert.Nil(t, origin)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		names := map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"}
		origin, err := originRepo.GetOriginDuplicate(ctx, names, uuid.UUID{})

		assert.Error(t, err)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Empty(t, origin)
	})

	t.Run("DB error", func(t *testing.T) {
		dropOriginsTable(t, database)

		origin, err := originRepo.GetOriginDuplicate(ctx, mockOrigin.Names, uuid.New())

		assert.Empty(t, origin)
		assert.Error(t, err)
	})
}

func TestCreateOrigin(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	t.Run("Success", func(t *testing.T) {
		origin := models.Origin{
			Names:    models.JSONMap{"pt": "Humano", "en": "Human", "es": "Humano"},
			IsActive: true,
		}

		err := originRepo.CreateOrigin(ctx, &origin)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, origin.ID,
			"ID should be generated by the database")

		var result models.Origin
		err = database.DB().WithContext(ctx).
			Where("id = ?", origin.ID).First(&result).Error

		assert.NoError(t, err)
		assert.Equal(t, origin, result)
	})

	t.Run("Error", func(t *testing.T) {
		dropOriginsTable(t, database)

		err := originRepo.CreateOrigin(ctx, &models.Origin{})

		assert.Error(t, err)
	})
}

func TestUpdateOrigin(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	origin := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Hum", "en": "Human", "es": "Humanio"}, true)
	seedOrigin(t, database, origin.ID, origin.Names, origin.IsActive)

	t.Run("Success", func(t *testing.T) {
		originToUpdate := models.Origin{
			ID:       origin.ID,
			Names:    map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"},
			IsActive: true,
		}

		err := originRepo.UpdateOrigin(ctx, &originToUpdate)
		assert.NoError(t, err)

		result, err := originRepo.GetOriginByID(ctx, origin.ID)

		assert.NoError(t, err)
		assert.Equal(t, originToUpdate, *result)
	})

	t.Run("Error", func(t *testing.T) {
		dropOriginsTable(t, database)

		err := originRepo.UpdateOrigin(ctx, &models.Origin{})

		assert.Error(t, err)
	})
}

func TestDeleteOrigin(t *testing.T) {
	ctx := context.Background()
	database := newOriginTestDB(t)
	originRepo := repositories.NewOriginRepo(database)

	origin := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"}, true)
	seedOrigin(t, database, origin.ID, origin.Names, origin.IsActive)

	t.Run("Success", func(t *testing.T) {
		err := originRepo.DeleteOrigin(ctx, &origin)
		assert.NoError(t, err)

		result, err := originRepo.GetOriginByID(ctx, origin.ID)

		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Empty(t, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		err := originRepo.DeleteOrigin(ctx, &models.Origin{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		dropOriginsTable(t, database)

		err := originRepo.DeleteOrigin(ctx, &models.Origin{})

		assert.Error(t, err)
	})
}
