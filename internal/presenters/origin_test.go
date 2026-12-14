package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToOriginAdminDetailResponse(t *testing.T) {
	mockOrigin := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"},
		true,
	)

	result := presenters.ToOriginAdminDetailResponse(&mockOrigin)
	expected := presenters.OriginAdminDetailResponse{
		ID:       mockOrigin.ID,
		Names:    mockOrigin.Names,
		IsActive: mockOrigin.IsActive,
	}

	assert.Equal(t, expected, result)
}

func TestToOriginAdminTableResponse(t *testing.T) {
	mockOrigin := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"},
		true,
	)
	lang := "en"

	result := presenters.ToOriginAdminTableResponse(&mockOrigin, lang)
	expected := presenters.OriginAdminTableResponse{
		ID:       mockOrigin.ID,
		Name:     mockOrigin.Names[lang],
		IsActive: mockOrigin.IsActive,
	}

	assert.Equal(t, expected, result)
}
