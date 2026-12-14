package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToHealthServiceAdminTableResponse(t *testing.T) {
	mockCountry := testmodels.NewCountry("", nil)

	city := "Rio de Janeiro"
	contactant := "John Doe"
	contactEmail := "jonh@mail.com"
	contactPhone := "123456789"

	healthService := models.HealthService{
		ID:           uuid.New(),
		Name:         "Laboratorio Central do Rio de Janeiro",
		Type:         "Public",
		CountryID:    mockCountry.ID,
		Country:      mockCountry,
		City:         &city,
		Contactant:   &contactant,
		ContactEmail: &contactEmail,
		ContactPhone: &contactPhone,
		IsActive:     true,
	}

	expected := presenters.HealthServiceAdminTableResponse{
		ID:           healthService.ID,
		Name:         healthService.Name,
		Type:         healthService.Type,
		Country:      healthService.Country.Code,
		City:         healthService.City,
		Contactant:   healthService.Contactant,
		ContactEmail: healthService.ContactEmail,
		ContactPhone: healthService.ContactPhone,
		IsActive:     healthService.IsActive,
	}

	result := presenters.ToHealthServiceAdminTableResponse(&healthService)

	assert.Equal(t, expected, result)
}
