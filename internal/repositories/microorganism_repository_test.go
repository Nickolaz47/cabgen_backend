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

const microorganismsMigrationsDir = "../migrations"

func newMicroorganismTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), microorganismsMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedMicroorganism(t *testing.T, database db.Database, ID uuid.UUID,
	taxon models.Taxon, species string, variety map[string]string,
	isActive bool) {
	t.Helper()

	if variety == nil {
		variety = map[string]string{}
	}

	varietyJSON, err := json.Marshal(variety)
	if err != nil {
		t.Fatalf("failed to marshal variety: %v", err)
	}

	_, err = database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO microorganisms (id, taxon, species, variety, is_active)
		 VALUES ($1, $2, $3, $4, $5)`,
		ID, string(taxon), species, string(varietyJSON), isActive)
	if err != nil {
		t.Fatalf("failed to seed microorganism: %v", err)
	}
}

func dropMicroorganismsTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS microorganisms CASCADE")
	if err != nil {
		t.Fatalf("failed to drop microorganisms table: %v", err)
	}
}

func TestNewMicroorganismRepository(t *testing.T) {
	database := newMicroorganismTestDB(t)
	result := repositories.NewMicroorganismRepository(database)

	assert.NotEmpty(t, result)
}

func TestGetMicroorganisms(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	micro := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo B",
			"en": "Serogroup B",
			"es": "Serogrupo B",
		},
		true,
	)
	seedMicroorganism(t, database, micro.ID, micro.Taxon, micro.Species,
		micro.Variety, micro.IsActive)

	t.Run("Success", func(t *testing.T) {
		microorganisms, err := repo.GetMicroorganisms(ctx)

		expected := []models.Microorganism{micro}

		assert.NoError(t, err)
		assert.Equal(t, expected, microorganisms)
	})

	t.Run("Error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		microorganisms, err := repo.GetMicroorganisms(ctx)

		assert.Empty(t, microorganisms)
		assert.Error(t, err)
	})
}

func TestGetActiveMicroorganisms(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	micro1 := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo B",
			"en": "Serogroup B",
			"es": "Serogrupo B",
		},
		true,
	)
	micro2 := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Escherichia coli",
		map[string]string{
			"pt": "Genérico",
			"en": "Generic",
			"es": "Genérico",
		},
		false,
	)
	seedMicroorganism(t, database, micro1.ID, micro1.Taxon, micro1.Species,
		micro1.Variety, micro1.IsActive)
	seedMicroorganism(t, database, micro2.ID, micro2.Taxon, micro2.Species,
		micro2.Variety, micro2.IsActive)

	t.Run("Success", func(t *testing.T) {
		microorganisms, err := repo.GetActiveMicroorganisms(ctx)

		expected := []models.Microorganism{micro1}

		assert.NoError(t, err)
		assert.Equal(t, expected, microorganisms)
	})

	t.Run("Error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		microorganisms, err := repo.GetActiveMicroorganisms(ctx)

		assert.Empty(t, microorganisms)
		assert.Error(t, err)
	})
}

func TestGetMicroorganismByID(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	micro := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo B",
			"en": "Serogroup B",
			"es": "Serogrupo B",
		},
		true,
	)
	seedMicroorganism(t, database, micro.ID, micro.Taxon, micro.Species,
		micro.Variety, micro.IsActive)

	t.Run("Success", func(t *testing.T) {
		result, err := repo.GetMicroorganismByID(ctx, micro.ID)

		assert.NoError(t, err)
		assert.Equal(t, &micro, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		result, err := repo.GetMicroorganismByID(ctx, uuid.New())

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		result, err := repo.GetMicroorganismByID(ctx, micro.ID)

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}

func TestGetMicroorganismsBySpecies(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	micro1 := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo B",
			"en": "Serogroup B",
			"es": "Serogrupo B",
		},
		true,
	)
	micro2 := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria gonorrhoeae",
		map[string]string{"pt": "Padrão", "en": "Standard", "es": "Estándar"},
		true,
	)
	seedMicroorganism(t, database, micro1.ID, micro1.Taxon, micro1.Species,
		micro1.Variety, micro1.IsActive)
	seedMicroorganism(t, database, micro2.ID, micro2.Taxon, micro2.Species,
		micro2.Variety, micro2.IsActive)

	t.Run("Success - Species", func(t *testing.T) {
		microorganisms, err := repo.GetMicroorganismsBySpecies(
			ctx, "meningitidis", "en")

		expected := []models.Microorganism{micro1}

		assert.NoError(t, err)
		assert.Equal(t, expected, microorganisms)
	})

	t.Run("Success - Variety", func(t *testing.T) {
		microorganisms, err := repo.GetMicroorganismsBySpecies(
			ctx, "stand", "en")

		expected := []models.Microorganism{micro2}

		assert.NoError(t, err)
		assert.Equal(t, expected, microorganisms)
	})

	t.Run("Error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		microorganisms, err := repo.GetMicroorganismsBySpecies(
			ctx, "neisseria", "en")

		assert.Empty(t, microorganisms)
		assert.Error(t, err)
	})
}

func TestGetMicroorganismDuplicate(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	mockMicro := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo B",
			"en": "Serogroup B",
			"es": "Serogrupo B",
		},
		true,
	)
	seedMicroorganism(t, database, mockMicro.ID, mockMicro.Taxon,
		mockMicro.Species, mockMicro.Variety, mockMicro.IsActive)

	mockSimpleMicro := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Escherichia coli",
		nil,
		true,
	)
	seedMicroorganism(t, database, mockSimpleMicro.ID, mockSimpleMicro.Taxon,
		mockSimpleMicro.Species, mockSimpleMicro.Variety,
		mockSimpleMicro.IsActive)

	t.Run("Success - With ID and Variety", func(t *testing.T) {
		micro, err := repo.GetMicroorganismDuplicate(
			ctx, mockMicro.Species, mockMicro.Variety, uuid.New(),
		)

		assert.NoError(t, err)
		assert.Equal(t, &mockMicro, micro)
	})

	t.Run("Success - Without ID and Variety", func(t *testing.T) {
		micro, err := repo.GetMicroorganismDuplicate(
			ctx, mockMicro.Species, mockMicro.Variety, uuid.UUID{},
		)

		assert.NoError(t, err)
		assert.Equal(t, &mockMicro, micro)
	})

	t.Run("Success - Variety Nil", func(t *testing.T) {
		micro, err := repo.GetMicroorganismDuplicate(
			ctx, "Escherichia coli", nil, uuid.New(),
		)

		assert.NoError(t, err)
		assert.Equal(t, mockSimpleMicro.ID, micro.ID)
	})

	t.Run("Success - Own ID excluded", func(t *testing.T) {
		micro, err := repo.GetMicroorganismDuplicate(
			ctx, mockMicro.Species, mockMicro.Variety, mockMicro.ID,
		)

		assert.Nil(t, micro)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		variety := map[string]string{
			"pt": "Outro", "en": "Other", "es": "Otro"}
		micro, err := repo.GetMicroorganismDuplicate(
			ctx, "Outra Specie", variety, uuid.UUID{},
		)

		assert.Nil(t, micro)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("DB Error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		micro, err := repo.GetMicroorganismDuplicate(
			ctx, mockMicro.Species, mockMicro.Variety, uuid.New(),
		)

		assert.Nil(t, micro)
		assert.Error(t, err)
	})
}

func TestCreateMicroorganism(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	t.Run("Success", func(t *testing.T) {
		micro := models.Microorganism{
			Taxon:   models.Bacteria,
			Species: "Neisseria meningitidis",
			Variety: models.JSONMap{
				"pt": "Sorogrupo B",
				"en": "Serogroup B",
				"es": "Serogrupo B",
			},
			IsActive: true,
		}

		err := repo.CreateMicroorganism(ctx, &micro)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, micro.ID,
			"ID should be generated by the database")

		result, err := repo.GetMicroorganismByID(ctx, micro.ID)

		assert.NoError(t, err)
		assert.Equal(t, &micro, result)
	})

	t.Run("Error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		err := repo.CreateMicroorganism(ctx, &models.Microorganism{})

		assert.Error(t, err)
	})
}

func TestUpdateMicroorganism(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	micro := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo A",
			"en": "Serogroup A",
			"es": "Serogrupo A",
		},
		true,
	)
	seedMicroorganism(t, database, micro.ID, micro.Taxon, micro.Species,
		micro.Variety, micro.IsActive)

	t.Run("Success", func(t *testing.T) {
		microToUpdate := models.Microorganism{
			ID:      micro.ID,
			Taxon:   micro.Taxon,
			Species: "Neisseria Updated",
			Variety: models.JSONMap{
				"pt": "Sorogrupo B",
				"en": "Serogroup B",
				"es": "Serogrupo B",
			},
			IsActive: false,
		}

		err := repo.UpdateMicroorganism(ctx, &microToUpdate)
		assert.NoError(t, err)

		result, err := repo.GetMicroorganismByID(ctx, micro.ID)

		assert.NoError(t, err)
		assert.Equal(t, &microToUpdate, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		microToUpdate := models.Microorganism{
			ID:      uuid.New(),
			Taxon:   models.Bacteria,
			Species: "Neisseria Updated",
		}

		err := repo.UpdateMicroorganism(ctx, &microToUpdate)

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		err := repo.UpdateMicroorganism(ctx, &models.Microorganism{ID: micro.ID})

		assert.Error(t, err)
	})
}

func TestDeleteMicroorganism(t *testing.T) {
	ctx := context.Background()
	database := newMicroorganismTestDB(t)
	repo := repositories.NewMicroorganismRepository(database)

	micro := testmodels.NewMicroorganism(
		uuid.NewString(),
		models.Bacteria,
		"Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo B",
			"en": "Serogroup B",
			"es": "Serogrupo B",
		},
		true,
	)
	seedMicroorganism(t, database, micro.ID, micro.Taxon, micro.Species,
		micro.Variety, micro.IsActive)

	t.Run("Success", func(t *testing.T) {
		err := repo.DeleteMicroorganism(ctx, &micro)
		assert.NoError(t, err)

		result, err := repo.GetMicroorganismByID(ctx, micro.ID)

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		err := repo.DeleteMicroorganism(ctx, &models.Microorganism{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropMicroorganismsTable(t, database)

		err := repo.DeleteMicroorganism(ctx, &micro)

		assert.Error(t, err)
	})
}
