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
	"github.com/stretchr/testify/assert"
)

const countriesMigrationsDir = "../migrations"

func newCountryTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), countriesMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedCountry(t *testing.T, database db.Database, code string,
	names map[string]string) uint {
	t.Helper()

	if names == nil {
		names = map[string]string{}
	}

	namesJSON, err := json.Marshal(names)
	if err != nil {
		t.Fatalf("failed to marshal names: %v", err)
	}

	var id int64
	err = database.SQLDB().QueryRowContext(context.Background(),
		`INSERT INTO countries (code, names)
		 VALUES ($1, $2)
		 RETURNING id`,
		code, string(namesJSON)).Scan(&id)
	if err != nil {
		t.Fatalf("failed to seed country: %v", err)
	}

	return uint(id)
}

func dropCountriesTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS countries CASCADE")
	if err != nil {
		t.Fatalf("failed to drop countries table: %v", err)
	}
}

func TestNewCountryRepo(t *testing.T) {
	database := newCountryTestDB(t)
	countryRepo := repositories.NewCountryRepo(database)

	assert.NotEmpty(t, countryRepo)
}

func TestGetCountries(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	countryRepo := repositories.NewCountryRepo(database)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry2 := testmodels.NewCountry(
		"CYP", map[string]string{"pt": "Chipre", "en": "Cyprus", "es": "Chipre"})
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)
	mockCountry2.ID = seedCountry(t, database, mockCountry2.Code, mockCountry2.Names)

	t.Run("Success", func(t *testing.T) {
		countries, err := countryRepo.GetCountries(ctx)

		expected := []models.Country{mockCountry, mockCountry2}

		assert.NoError(t, err)
		assert.Equal(t, expected, countries)
	})

	t.Run("Error", func(t *testing.T) {
		dropCountriesTable(t, database)

		countries, err := countryRepo.GetCountries(ctx)

		assert.Empty(t, countries)
		assert.Error(t, err)
	})
}

func TestGetCountryByID(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	countryRepo := repositories.NewCountryRepo(database)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	t.Run("Success", func(t *testing.T) {
		country, err := countryRepo.GetCountryByID(ctx, mockCountry.ID)

		assert.NoError(t, err)
		assert.Equal(t, &mockCountry, country)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		country, err := countryRepo.GetCountryByID(ctx, mockCountry.ID+999)

		assert.Nil(t, country)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropCountriesTable(t, database)

		country, err := countryRepo.GetCountryByID(ctx, mockCountry.ID)

		assert.Nil(t, country)
		assert.Error(t, err)
	})
}

func TestGetCountryByCode(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	countryRepo := repositories.NewCountryRepo(database)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	t.Run("Success", func(t *testing.T) {
		country, err := countryRepo.GetCountryByCode(ctx, "BRA")

		assert.NoError(t, err)
		assert.Equal(t, &mockCountry, country)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		country, err := countryRepo.GetCountryByCode(ctx, "ARG")

		assert.Nil(t, country)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropCountriesTable(t, database)

		country, err := countryRepo.GetCountryByCode(ctx, "BRA")

		assert.Nil(t, country)
		assert.Error(t, err)
	})
}

func TestGetCountriesByName(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	repo := repositories.NewCountryRepo(database)

	country := testmodels.NewCountry("", nil)
	country.ID = seedCountry(t, database, country.Code, country.Names)

	expected := []models.Country{country}

	t.Run("Success - Pt", func(t *testing.T) {
		countries, err := repo.GetCountriesByName(ctx, "brasil", "pt")

		assert.NoError(t, err)
		assert.Equal(t, expected, countries)
	})

	t.Run("Success - En", func(t *testing.T) {
		countries, err := repo.GetCountriesByName(ctx, "brazil", "en")

		assert.NoError(t, err)
		assert.Equal(t, expected, countries)
	})

	t.Run("Success - Es", func(t *testing.T) {
		countries, err := repo.GetCountriesByName(ctx, "brazil", "es")

		assert.NoError(t, err)
		assert.Equal(t, expected, countries)
	})

	t.Run("Error", func(t *testing.T) {
		dropCountriesTable(t, database)

		countries, err := repo.GetCountriesByName(ctx, "bra", "pt")

		assert.Error(t, err)
		assert.Empty(t, countries)
	})
}

func TestGetCountryDuplicate(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	repo := repositories.NewCountryRepo(database)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	t.Run("Success - With Code", func(t *testing.T) {
		country, err := repo.GetCountryDuplicate(
			ctx, mockCountry.Names, "ARG",
		)

		assert.NoError(t, err)
		assert.Equal(t, mockCountry, *country)
	})

	t.Run("Success - Without Code", func(t *testing.T) {
		country, err := repo.GetCountryDuplicate(
			ctx, mockCountry.Names, "",
		)

		assert.NoError(t, err)
		assert.Equal(t, mockCountry, *country)
	})

	t.Run("Success - Own Code excluded", func(t *testing.T) {
		country, err := repo.GetCountryDuplicate(
			ctx, mockCountry.Names, mockCountry.Code,
		)

		assert.Nil(t, country)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		names := map[string]string{
			"pt": "Espanha",
			"en": "Spain",
			"es": "España",
		}
		country, err := repo.GetCountryDuplicate(ctx, names, "")

		assert.Nil(t, country)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropCountriesTable(t, database)

		country, err := repo.GetCountryDuplicate(ctx, mockCountry.Names, "")

		assert.Nil(t, country)
		assert.Error(t, err)
	})
}

func TestCreateCountry(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	repo := repositories.NewCountryRepo(database)

	t.Run("Success", func(t *testing.T) {
		country := testmodels.NewCountry("", nil)

		err := repo.CreateCountry(ctx, &country)
		assert.NoError(t, err)
		assert.NotZero(t, country.ID, "ID should be generated by the database")

		result, err := repo.GetCountryByID(ctx, country.ID)

		assert.NoError(t, err)
		assert.Equal(t, &country, result)
	})

	t.Run("Error", func(t *testing.T) {
		dropCountriesTable(t, database)

		err := repo.CreateCountry(ctx, &models.Country{})

		assert.Error(t, err)
	})
}

func TestUpdateCountry(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	repo := repositories.NewCountryRepo(database)

	country := testmodels.NewCountry(
		"SPN",
		map[string]string{
			"pt": "Espaha",
			"en": "Spain",
			"es": "España",
		},
	)
	country.ID = seedCountry(t, database, country.Code, country.Names)

	t.Run("Success", func(t *testing.T) {
		countryToUpdate := models.Country{
			ID:   country.ID,
			Code: country.Code,
			Names: models.JSONMap{
				"pt": "Espanha",
				"en": "Spain",
				"es": "España",
			},
		}

		err := repo.UpdateCountry(ctx, &countryToUpdate)
		assert.NoError(t, err)

		result, err := repo.GetCountryByID(ctx, country.ID)

		assert.NoError(t, err)
		assert.Equal(t, &countryToUpdate, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		countryToUpdate := models.Country{
			ID:   country.ID + 999,
			Code: "ARG",
			Names: models.JSONMap{
				"pt": "Argentina",
				"en": "Argentina",
				"es": "Argentina",
			},
		}

		err := repo.UpdateCountry(ctx, &countryToUpdate)

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropCountriesTable(t, database)

		err := repo.UpdateCountry(ctx, &models.Country{ID: country.ID})

		assert.Error(t, err)
	})
}

func TestDeleteCountry(t *testing.T) {
	ctx := context.Background()
	database := newCountryTestDB(t)
	repo := repositories.NewCountryRepo(database)

	country := testmodels.NewCountry("", nil)
	country.ID = seedCountry(t, database, country.Code, country.Names)

	t.Run("Success", func(t *testing.T) {
		err := repo.DeleteCountry(ctx, &country)
		assert.NoError(t, err)

		result, err := repo.GetCountryByCode(ctx, country.Code)

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		err := repo.DeleteCountry(ctx, &models.Country{ID: country.ID + 999})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropCountriesTable(t, database)

		err := repo.DeleteCountry(ctx, &country)

		assert.Error(t, err)
	})
}
