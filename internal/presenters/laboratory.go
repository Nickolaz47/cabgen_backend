package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type LaboratoryAdminTableResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Abbreviation string    `json:"abbreviation"`
	IsActive     bool      `json:"is_active"`
}

func ToLaboratoryAdminTableResponse(l *models.Laboratory) LaboratoryAdminTableResponse {
	return LaboratoryAdminTableResponse{
		ID:           l.ID,
		Name:         l.Name,
		Abbreviation: l.Abbreviation,
		IsActive:     l.IsActive,
	}
}

func ToLaboratoryAdminTableResponses(items []models.Laboratory) []LaboratoryAdminTableResponse {
	responses := make([]LaboratoryAdminTableResponse, len(items))
	for i := range items {
		responses[i] = ToLaboratoryAdminTableResponse(&items[i])
	}
	return responses
}
