package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type OriginAdminDetailResponse struct {
	ID       uuid.UUID         `json:"id"`
	Names    map[string]string `json:"names"`
	IsActive bool              `json:"is_active"`
}

type OriginAdminTableResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	IsActive bool      `json:"is_active"`
}

func ToOriginAdminDetailResponse(o *models.Origin) OriginAdminDetailResponse {
	return OriginAdminDetailResponse{
		ID:       o.ID,
		Names:    o.Names,
		IsActive: o.IsActive,
	}
}

func ToOriginAdminTableResponse(o *models.Origin, language string) OriginAdminTableResponse {
	if language == "" {
		language = "en"
	}

	return OriginAdminTableResponse{
		ID:       o.ID,
		Name:     o.Names[language],
		IsActive: o.IsActive,
	}
}

func ToOriginAdminTableResponses(items []models.Origin, language string) []OriginAdminTableResponse {
	responses := make([]OriginAdminTableResponse, len(items))
	for i := range items {
		responses[i] = ToOriginAdminTableResponse(&items[i], language)
	}
	return responses
}
