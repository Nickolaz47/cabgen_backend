package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type SequencerAdminTableResponse struct {
	ID       uuid.UUID `json:"id"`
	Model    string    `json:"model"`
	Brand    string    `json:"brand"`
	IsActive bool      `json:"is_active"`
}

func ToSequencerAdminTableResponse(s *models.Sequencer) SequencerAdminTableResponse {
	return SequencerAdminTableResponse{
		ID:       s.ID,
		Model:    s.Model,
		Brand:    s.Brand,
		IsActive: s.IsActive,
	}
}

func ToSequencerAdminTableResponses(items []models.Sequencer) []SequencerAdminTableResponse {
	responses := make([]SequencerAdminTableResponse, len(items))
	for i := range items {
		responses[i] = ToSequencerAdminTableResponse(&items[i])
	}
	return responses
}
