package presenters

import (
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type AuditResponse struct {
	ID        uuid.UUID `json:"id"`
	Event     string    `json:"event"`
	Source    string    `json:"source"`
	Status    int       `json:"status"`
	Metadata  string    `json:"metadata"`
	CreatedAt string    `json:"created_at"`
	Username  string    `json:"username"`
}

func ToAuditResponse(a *models.Audit) AuditResponse {
	resp := AuditResponse{
		ID:        a.ID,
		Event:     a.Event,
		Source:    a.Source,
		Status:    a.Status,
		CreatedAt: a.CreatedAt.Format(time.RFC3339),
	}

	if a.User != nil {
		resp.Username = a.User.Username
	}

	if a.Metadata != nil {
		resp.Metadata = *a.Metadata
	}

	return resp
}

func ToAuditResponses(items []models.Audit) []AuditResponse {
	responses := make([]AuditResponse, len(items))
	for i := range items {
		responses[i] = ToAuditResponse(&items[i])
	}
	return responses
}
