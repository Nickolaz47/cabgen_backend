package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToMicroorganismAdminDetailResponse(t *testing.T) {
	id := uuid.NewString()
	taxon := models.Bacteria
	species := "Neisseria meningitidis"
	varietyMap := map[string]string{
		"pt": "Sorogrupo B",
		"en": "Serogroup B",
		"es": "Serogrupo B",
	}

	mockMicro := testmodels.NewMicroorganism(
		id, taxon, species, varietyMap, true,
	)

	expected := presenters.MicroorganismAdminDetailResponse{
		ID:       mockMicro.ID,
		Taxon:    mockMicro.Taxon,
		Species:  mockMicro.Species,
		Variety:  mockMicro.Variety,
		IsActive: mockMicro.IsActive,
	}
	result := presenters.ToMicroorganismAdminDetailResponse(&mockMicro)

	assert.Equal(t, expected, result)
}

func TestToMicroorganismAdminTableResponse(t *testing.T) {
	id := uuid.NewString()
	taxon := models.Bacteria
	species := "Neisseria meningitidis"
	varietyMap := map[string]string{
		"pt": "Sorogrupo B",
		"en": "Serogroup B",
		"es": "Serogrupo B",
	}

	mockMicro := testmodels.NewMicroorganism(
		id, taxon, species, varietyMap, true,
	)

	lang := "pt"

	expected := presenters.MicroorganismAdminTableResponse{
		ID:       mockMicro.ID,
		Taxon:    mockMicro.Taxon,
		Species:  mockMicro.Species,
		Variety:  mockMicro.Variety[lang],
		IsActive: mockMicro.IsActive,
	}
	result := presenters.ToMicroorganismAdminTableResponse(&mockMicro, lang)

	assert.Equal(t, expected, result)
}
