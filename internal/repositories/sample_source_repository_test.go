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

const sampleSourcesMigrationsDir = "../migrations"

func newSampleSourceTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), sampleSourcesMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedSampleSource(t *testing.T, database db.Database, ID uuid.UUID,
	names, groups map[string]string, isActive bool) {
	t.Helper()

	if names == nil {
		names = map[string]string{}
	}
	if groups == nil {
		groups = map[string]string{}
	}

	namesJSON, err := json.Marshal(names)
	if err != nil {
		t.Fatalf("failed to marshal names: %v", err)
	}

	groupsJSON, err := json.Marshal(groups)
	if err != nil {
		t.Fatalf("failed to marshal groups: %v", err)
	}

	_, err = database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO sample_sources (id, names, groups, is_active)
		 VALUES ($1, $2, $3, $4)`,
		ID, string(namesJSON), string(groupsJSON), isActive)
	if err != nil {
		t.Fatalf("failed to seed sample source: %v", err)
	}
}

func dropSampleSourcesTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS sample_sources CASCADE")
	if err != nil {
		t.Fatalf("failed to drop sample_sources table: %v", err)
	}
}

func TestNewSampleSourceRepo(t *testing.T) {
	database := newSampleSourceTestDB(t)
	result := repositories.NewSampleSourceRepo(database)

	assert.NotEmpty(t, result)
}

func TestGetSampleSources(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	repo := repositories.NewSampleSourceRepo(database)

	sampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Aspirado", "en": "Aspirated", "es": "Aspirado"},
		map[string]string{"pt": "Trato respiratório", "en": "Respiratory tract", "es": "Vías respiratorias"},
		true,
	)
	seedSampleSource(t, database, sampleSource.ID, sampleSource.Names,
		sampleSource.Groups, sampleSource.IsActive)

	t.Run("Success", func(t *testing.T) {
		sampleSources, err := repo.GetSampleSources(ctx)

		expected := []models.SampleSource{sampleSource}

		assert.NoError(t, err)
		assert.Equal(t, expected, sampleSources)
	})

	t.Run("Error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		sampleSources, err := repo.GetSampleSources(ctx)

		assert.Empty(t, sampleSources)
		assert.Error(t, err)
	})
}

func TestGetActiveSampleSources(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	repo := repositories.NewSampleSourceRepo(database)

	sampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Aspirado", "en": "Aspirated", "es": "Aspirado"},
		map[string]string{"pt": "Trato respiratório", "en": "Respiratory tract", "es": "Vías respiratorias"},
		true,
	)
	sampleSource2 := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Plasma", "en": "Plasma", "es": "Plasma"},
		map[string]string{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
		false,
	)
	seedSampleSource(t, database, sampleSource.ID, sampleSource.Names,
		sampleSource.Groups, sampleSource.IsActive)
	seedSampleSource(t, database, sampleSource2.ID, sampleSource2.Names,
		sampleSource2.Groups, sampleSource2.IsActive)

	t.Run("Success", func(t *testing.T) {
		sampleSources, err := repo.GetActiveSampleSources(ctx)

		expected := []models.SampleSource{sampleSource}

		assert.NoError(t, err)
		assert.Equal(t, expected, sampleSources)
	})

	t.Run("Error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		sampleSources, err := repo.GetActiveSampleSources(ctx)

		assert.Empty(t, sampleSources)
		assert.Error(t, err)
	})
}

func TestGetSampleSourceByID(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	repo := repositories.NewSampleSourceRepo(database)

	sampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Aspirado", "en": "Aspirated", "es": "Aspirado"},
		map[string]string{"pt": "Trato respiratório", "en": "Respiratory tract", "es": "Vías respiratorias"},
		true,
	)
	seedSampleSource(t, database, sampleSource.ID, sampleSource.Names,
		sampleSource.Groups, sampleSource.IsActive)

	t.Run("Success", func(t *testing.T) {
		result, err := repo.GetSampleSourceByID(ctx, sampleSource.ID)

		assert.NoError(t, err)
		assert.Equal(t, &sampleSource, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		result, err := repo.GetSampleSourceByID(ctx, uuid.New())

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		result, err := repo.GetSampleSourceByID(ctx, sampleSource.ID)

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}

func TestGetSampleSourcesByNameOrGroup(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	repo := repositories.NewSampleSourceRepo(database)

	sampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Plasma", "en": "Plasma", "es": "Plasma"},
		map[string]string{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
		false,
	)
	sampleSource2 := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Coágulo sanguíneo", "en": "Blood clot", "es": "Coágulo de sangre"},
		map[string]string{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
		false,
	)
	seedSampleSource(t, database, sampleSource.ID, sampleSource.Names,
		sampleSource.Groups, sampleSource.IsActive)
	seedSampleSource(t, database, sampleSource2.ID, sampleSource2.Names,
		sampleSource2.Groups, sampleSource2.IsActive)

	t.Run("Success - Name", func(t *testing.T) {
		sampleSources, err := repo.GetSampleSourcesByNameOrGroup(ctx, "plas", "en")

		expected := []models.SampleSource{sampleSource}

		assert.NoError(t, err)
		assert.Equal(t, expected, sampleSources)
	})

	t.Run("Success - Group", func(t *testing.T) {
		sampleSources, err := repo.GetSampleSourcesByNameOrGroup(ctx, "blo", "en")

		expected := []models.SampleSource{sampleSource2, sampleSource}

		assert.NoError(t, err)
		assert.Equal(t, expected, sampleSources)
	})

	t.Run("Error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		sampleSources, err := repo.GetSampleSourcesByNameOrGroup(ctx, "resp", "en")

		assert.Empty(t, sampleSources)
		assert.Error(t, err)
	})
}

func TestGetSampleSourceDuplicate(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	sampleSourceRepo := repositories.NewSampleSourceRepo(database)

	mockSampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Plasma", "en": "Plasma", "es": "Plasma"},
		map[string]string{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
		false,
	)
	seedSampleSource(t, database, mockSampleSource.ID, mockSampleSource.Names,
		mockSampleSource.Groups, mockSampleSource.IsActive)

	t.Run("Success - With ID", func(t *testing.T) {
		sampleSource, err := sampleSourceRepo.GetSampleSourceDuplicate(
			ctx, mockSampleSource.Names, uuid.New(),
		)

		assert.NoError(t, err)
		assert.Equal(t, mockSampleSource, *sampleSource)
	})

	t.Run("Success - Without ID", func(t *testing.T) {
		sampleSource, err := sampleSourceRepo.GetSampleSourceDuplicate(
			ctx, mockSampleSource.Names, uuid.UUID{},
		)

		assert.NoError(t, err)
		assert.Equal(t, mockSampleSource, *sampleSource)
	})

	t.Run("Success - Own ID excluded", func(t *testing.T) {
		sampleSource, err := sampleSourceRepo.GetSampleSourceDuplicate(
			ctx, mockSampleSource.Names, mockSampleSource.ID,
		)

		assert.Nil(t, sampleSource)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		names := map[string]string{
			"pt": "Coágulo sanguíneo",
			"en": "Blood clot",
			"es": "Coágulo de sangre",
		}
		sampleSource, err := sampleSourceRepo.GetSampleSourceDuplicate(
			ctx, names, uuid.UUID{},
		)

		assert.Nil(t, sampleSource)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("DB Error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		sampleSource, err := sampleSourceRepo.GetSampleSourceDuplicate(
			ctx, mockSampleSource.Names, uuid.New(),
		)

		assert.Nil(t, sampleSource)
		assert.Error(t, err)
	})
}

func TestCreateSampleSource(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	repo := repositories.NewSampleSourceRepo(database)

	t.Run("Success", func(t *testing.T) {
		sampleSource := models.SampleSource{
			Names:    models.JSONMap{"pt": "Plasma", "en": "Plasma", "es": "Plasma"},
			Groups:   models.JSONMap{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
			IsActive: false,
		}

		err := repo.CreateSampleSource(ctx, &sampleSource)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, sampleSource.ID,
			"ID should be generated by the database")

		result, err := repo.GetSampleSourceByID(ctx, sampleSource.ID)

		assert.NoError(t, err)
		assert.Equal(t, &sampleSource, result)
	})

	t.Run("Error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		err := repo.CreateSampleSource(ctx, &models.SampleSource{})

		assert.Error(t, err)
	})
}

func TestUpdateSampleSource(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	repo := repositories.NewSampleSourceRepo(database)

	sampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Plasma", "en": "Plasm", "es": "Plasme"},
		map[string]string{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
		false,
	)
	seedSampleSource(t, database, sampleSource.ID, sampleSource.Names,
		sampleSource.Groups, sampleSource.IsActive)

	t.Run("Success", func(t *testing.T) {
		sampleSourceToUpdate := models.SampleSource{
			ID: sampleSource.ID,
			Names: models.JSONMap{
				"pt": "Plasma", "en": "Plasma", "es": "Plasma",
			},
			Groups:   sampleSource.Groups,
			IsActive: sampleSource.IsActive,
		}

		err := repo.UpdateSampleSource(ctx, &sampleSourceToUpdate)
		assert.NoError(t, err)

		result, err := repo.GetSampleSourceByID(ctx, sampleSource.ID)

		assert.NoError(t, err)
		assert.Equal(t, &sampleSourceToUpdate, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		sampleSourceToUpdate := models.SampleSource{
			ID:     uuid.New(),
			Names:  models.JSONMap{"pt": "Plasma", "en": "Plasma", "es": "Plasma"},
			Groups: models.JSONMap{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
		}

		err := repo.UpdateSampleSource(ctx, &sampleSourceToUpdate)

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		err := repo.UpdateSampleSource(ctx, &models.SampleSource{ID: sampleSource.ID})

		assert.Error(t, err)
	})
}

func TestDeleteSampleSource(t *testing.T) {
	ctx := context.Background()
	database := newSampleSourceTestDB(t)
	repo := repositories.NewSampleSourceRepo(database)

	sampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Plasma", "en": "Plasm", "es": "Plasme"},
		map[string]string{"pt": "Sangue", "en": "Blood", "es": "Sangre"},
		false,
	)
	seedSampleSource(t, database, sampleSource.ID, sampleSource.Names,
		sampleSource.Groups, sampleSource.IsActive)

	t.Run("Success", func(t *testing.T) {
		err := repo.DeleteSampleSource(ctx, &sampleSource)
		assert.NoError(t, err)

		result, err := repo.GetSampleSourceByID(ctx, sampleSource.ID)

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		err := repo.DeleteSampleSource(ctx, &models.SampleSource{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropSampleSourcesTable(t, database)

		err := repo.DeleteSampleSource(ctx, &sampleSource)

		assert.Error(t, err)
	})
}
