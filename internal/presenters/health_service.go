package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type HealthServiceAdminTableResponse struct {
	ID           uuid.UUID                `json:"id"`
	Name         string                   `json:"name"`
	Type         models.HealthServiceType `json:"type"`
	Country      string                   `json:"country"`
	City         *string                  `json:"city,omitempty"`
	Contactant   *string                  `json:"contactant,omitempty"`
	ContactEmail *string                  `json:"contact_email,omitempty"`
	ContactPhone *string                  `json:"contact_phone,omitempty"`
	IsActive     bool                     `json:"is_active"`
}

func ToHealthServiceAdminTableResponse(h *models.HealthService) HealthServiceAdminTableResponse {
	return HealthServiceAdminTableResponse{
		ID:           h.ID,
		Name:         h.Name,
		Type:         h.Type,
		Country:      h.Country.Code,
		City:         h.City,
		Contactant:   h.Contactant,
		ContactEmail: h.ContactEmail,
		ContactPhone: h.ContactPhone,
		IsActive:     h.IsActive,
	}
}

func ToHealthServiceAdminTableResponses(items []models.HealthService) []HealthServiceAdminTableResponse {
	responses := make([]HealthServiceAdminTableResponse, len(items))
	for i := range items {
		responses[i] = ToHealthServiceAdminTableResponse(&items[i])
	}
	return responses
}
