package repositories_test

import (
	"context"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const healthServicesMigrationsDir = "../migrations"

func newHealthServiceTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), healthServicesMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedHealthService(t *testing.T, database db.Database,
	hs models.HealthService) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO health_services (
			id, name, type, country_id, city, contactant,
			contact_email, contact_phone, is_active
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		hs.ID, hs.Name, string(hs.Type), int64(hs.CountryID),
		hs.City, hs.Contactant, hs.ContactEmail, hs.ContactPhone, hs.IsActive)
	if err != nil {
		t.Fatalf("failed to seed health service: %v", err)
	}
}

func dropHealthServicesTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS health_services CASCADE")
	if err != nil {
		t.Fatalf("failed to drop health_services table: %v", err)
	}
}

func TestNewHealthServiceRepo(t *testing.T) {
	database := newHealthServiceTestDB(t)
	healthServiceRepo := repositories.NewHealthServiceRepo(database)

	assert.NotEmpty(t, healthServiceRepo)
}

func TestGetHealthServices(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	hServ := testmodels.NewHealthService(
		uuid.NewString(),
		"Laboratorio Central do Rio de Janeiro",
		models.Public,
		mockCountry,
		"Rio de Janeiro",
		"",
		"",
		"",
		true,
	)
	seedHealthService(t, database, hServ)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success", func(t *testing.T) {
		servs, err := hServicesRepo.GetHealthServices(ctx)
		expected := []models.HealthService{hServ}

		assert.NoError(t, err)
		assert.Equal(t, expected, servs)
	})

	t.Run("Error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		labs, err := hServicesRepo.GetHealthServices(ctx)

		assert.Empty(t, labs)
		assert.Error(t, err)
	})
}

func TestGetActiveHealthServices(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	hServ := testmodels.NewHealthService(uuid.NewString(), "HS 1",
		models.Public, mockCountry, "RJ", "", "", "", true)
	hServ2 := testmodels.NewHealthService(uuid.NewString(), "HS 2",
		models.Private, mockCountry, "SP", "", "", "", false)
	seedHealthService(t, database, hServ)
	seedHealthService(t, database, hServ2)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success", func(t *testing.T) {
		servs, err := hServicesRepo.GetActiveHealthServices(ctx)

		expected := []models.HealthService{hServ}

		assert.NoError(t, err)
		assert.Equal(t, expected, servs)
	})

	t.Run("Error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		servs, err := hServicesRepo.GetActiveHealthServices(ctx)

		assert.Empty(t, servs)
		assert.Error(t, err)
	})
}

func TestGetHealthServiceByID(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	hServ := testmodels.NewHealthService(uuid.NewString(), "HS 1",
		models.Public, mockCountry, "RJ", "", "", "", true)
	seedHealthService(t, database, hServ)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success", func(t *testing.T) {
		result, err := hServicesRepo.GetHealthServiceByID(ctx, hServ.ID)

		assert.NoError(t, err)
		assert.Equal(t, hServ, *result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		result, err := hServicesRepo.GetHealthServiceByID(ctx, uuid.New())

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		result, err := hServicesRepo.GetHealthServiceByID(ctx, hServ.ID)

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}

func TestGetHealthServicesByName(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	hServ1 := testmodels.NewHealthService(uuid.NewString(),
		"Hospital de Clinicas", models.Public, mockCountry, "RJ", "", "", "",
		true)
	hServ2 := testmodels.NewHealthService(uuid.NewString(),
		"Clinica Sao Jose", models.Private, mockCountry, "SP", "", "", "",
		true)
	seedHealthService(t, database, hServ1)
	seedHealthService(t, database, hServ2)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success", func(t *testing.T) {
		servs, err := hServicesRepo.GetHealthServicesByName(ctx, "clinica")

		expected := []models.HealthService{hServ2, hServ1}

		assert.NoError(t, err)
		assert.Equal(t, expected, servs)
	})

	t.Run("Error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		servs, err := hServicesRepo.GetHealthServicesByName(ctx, "Serv")

		assert.Empty(t, servs)
		assert.Error(t, err)
	})
}

func TestGetHealthServiceDuplicate(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	mockHServ := testmodels.NewHealthService(uuid.NewString(),
		"Hospital Central", models.Public, mockCountry, "RJ", "", "", "", true)
	seedHealthService(t, database, mockHServ)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success - With ID", func(t *testing.T) {
		serv, err := hServicesRepo.GetHealthServiceDuplicate(
			ctx, mockHServ.Name, uuid.New())

		assert.NoError(t, err)
		assert.Equal(t, &mockHServ, serv)
	})

	t.Run("Success - Without ID", func(t *testing.T) {
		serv, err := hServicesRepo.GetHealthServiceDuplicate(
			ctx, mockHServ.Name, uuid.UUID{})

		assert.NoError(t, err)
		assert.Equal(t, &mockHServ, serv)
	})

	t.Run("Success - Own ID excluded", func(t *testing.T) {
		serv, err := hServicesRepo.GetHealthServiceDuplicate(
			ctx, mockHServ.Name, mockHServ.ID)

		assert.Nil(t, serv)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		name := "Hospital Falso"
		serv, err := hServicesRepo.GetHealthServiceDuplicate(
			ctx, name, uuid.UUID{})

		assert.Nil(t, serv)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("DB error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		serv, err := hServicesRepo.GetHealthServiceDuplicate(
			ctx, mockHServ.Name, uuid.New())

		assert.Nil(t, serv)
		assert.Error(t, err)
	})
}

func TestCreateHealthService(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success", func(t *testing.T) {
		city := "RJ"
		hServ := models.HealthService{
			Name:      "HS 1",
			Type:      models.Public,
			CountryID: mockCountry.ID,
			Country:   mockCountry,
			City:      &city,
			IsActive:  true,
		}

		err := hServicesRepo.CreateHealthService(ctx, &hServ)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, hServ.ID,
			"ID should be generated by the database")

		result, err := hServicesRepo.GetHealthServiceByID(ctx, hServ.ID)

		assert.NoError(t, err)
		assert.Equal(t, &hServ, result)
	})

	t.Run("Error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		err := hServicesRepo.CreateHealthService(ctx, &models.HealthService{})

		assert.Error(t, err)
	})
}

func TestUpdateHealthService(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	hServ := testmodels.NewHealthService(uuid.NewString(), "HS 1",
		models.Public, mockCountry, "RJ", "", "", "", true)
	seedHealthService(t, database, hServ)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success", func(t *testing.T) {
		city := "Sao Paulo"
		contactant := "Jose"
		contactEmail := "jose@email.com"
		contactPhone := "11999999999"
		hServToUpdate := models.HealthService{
			ID:           hServ.ID,
			Name:         "HS Updated",
			Type:         models.Private,
			CountryID:    mockCountry.ID,
			Country:      mockCountry,
			City:         &city,
			Contactant:   &contactant,
			ContactEmail: &contactEmail,
			ContactPhone: &contactPhone,
			IsActive:     true,
		}

		err := hServicesRepo.UpdateHealthService(ctx, &hServToUpdate)
		assert.NoError(t, err)

		result, err := hServicesRepo.GetHealthServiceByID(ctx, hServ.ID)

		assert.NoError(t, err)
		assert.Equal(t, &hServToUpdate, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		hServToUpdate := models.HealthService{
			ID:        uuid.New(),
			Name:      "HS Missing",
			Type:      models.Private,
			CountryID: mockCountry.ID,
		}

		err := hServicesRepo.UpdateHealthService(ctx, &hServToUpdate)

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		err := hServicesRepo.UpdateHealthService(ctx, &hServ)

		assert.Error(t, err)
	})
}

func TestDeleteHealthService(t *testing.T) {
	ctx := context.Background()
	database := newHealthServiceTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code, mockCountry.Names)

	hServ := testmodels.NewHealthService(uuid.NewString(), "HS 1",
		models.Public, mockCountry, "RJ", "", "", "", true)
	seedHealthService(t, database, hServ)

	hServicesRepo := repositories.NewHealthServiceRepo(database)

	t.Run("Success", func(t *testing.T) {
		err := hServicesRepo.DeleteHealthService(ctx, &hServ)
		assert.NoError(t, err)

		result, err := hServicesRepo.GetHealthServiceByID(ctx, hServ.ID)

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		err := hServicesRepo.DeleteHealthService(ctx,
			&models.HealthService{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropHealthServicesTable(t, database)

		err := hServicesRepo.DeleteHealthService(ctx, &hServ)

		assert.Error(t, err)
	})
}
