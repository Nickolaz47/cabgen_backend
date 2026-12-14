package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToLaboratoryAdminTableResponse(t *testing.T) {
	lab := models.Laboratory{
		ID:           uuid.New(),
		Name:         "Laboratorio Central do Rio de Janeiro",
		Abbreviation: "LACEN/RJ",
		IsActive:     true,
	}

	expected := presenters.LaboratoryAdminTableResponse{
		ID:           lab.ID,
		Name:         lab.Name,
		Abbreviation: lab.Abbreviation,
		IsActive:     lab.IsActive,
	}
	result := presenters.ToLaboratoryAdminTableResponse(&lab)

	assert.Equal(t, expected, result)
}
