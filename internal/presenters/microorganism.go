package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type MicroorganismAdminDetailResponse struct {
	ID       uuid.UUID         `json:"id"`
	Taxon    models.Taxon      `json:"taxon"`
	Species  string            `json:"species"`
	Variety  map[string]string `json:"variety"`
	IsActive bool              `json:"is_active"`
}

type MicroorganismAdminTableResponse struct {
	ID       uuid.UUID    `json:"id"`
	Taxon    models.Taxon `json:"taxon"`
	Species  string       `json:"species"`
	Variety  string       `json:"variety"`
	IsActive bool         `json:"is_active"`
}

func ToMicroorganismAdminDetailResponse(m *models.Microorganism) MicroorganismAdminDetailResponse {
	return MicroorganismAdminDetailResponse{
		ID:       m.ID,
		Taxon:    m.Taxon,
		Species:  m.Species,
		Variety:  m.Variety,
		IsActive: m.IsActive,
	}
}

func ToMicroorganismAdminTableResponse(m *models.Microorganism, language string) MicroorganismAdminTableResponse {
	if language == "" {
		language = "en"
	}

	return MicroorganismAdminTableResponse{
		ID:       m.ID,
		Taxon:    m.Taxon,
		Species:  m.Species,
		Variety:  m.Variety[language],
		IsActive: m.IsActive,
	}
}

func ToMicroorganismAdminTableResponses(items []models.Microorganism, language string) []MicroorganismAdminTableResponse {
	responses := make([]MicroorganismAdminTableResponse, len(items))
	for i := range items {
		responses[i] = ToMicroorganismAdminTableResponse(&items[i], language)
	}
	return responses
}
