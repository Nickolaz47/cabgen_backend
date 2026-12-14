package presenters

import (
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type TicketResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Institution string    `json:"institution"`
	Subject     string    `json:"subject"`
	Message     string    `json:"message"`
	Status      string    `json:"status"`
	CreatedAt   string    `json:"created_at"`

	AdminID *uuid.UUID `json:"admin_id,omitempty"`
	Admin   string     `json:"admin,omitempty"`
}

func ToTicketResponse(t *models.Ticket) TicketResponse {
	response := TicketResponse{
		ID:          t.ID,
		Name:        t.Name,
		Email:       t.Email,
		Institution: t.Institution,
		Subject:     t.Subject,
		Message:     t.Message,
		Status:      t.Status,
		CreatedAt:   t.CreatedAt.Format(time.RFC3339),
	}

	if t.AdminID != nil {
		response.AdminID = t.AdminID
	}

	if t.Admin != nil {
		response.Admin = t.Admin.Username
	}

	return response
}

func ToTicketResponses(items []models.Ticket) []TicketResponse {
	responses := make([]TicketResponse, len(items))
	for i := range items {
		responses[i] = ToTicketResponse(&items[i])
	}
	return responses
}
