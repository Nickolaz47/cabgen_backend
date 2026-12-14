package presenters

import (
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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

type TicketMessageResponse struct {
	ID         uuid.UUID  `json:"id"`
	SenderType string     `json:"sender_type"`
	Message    string     `json:"message"`
	CreatedAt  string     `json:"created_at"`
	AdminID    *uuid.UUID `json:"admin_id,omitempty"`
	Admin      string     `json:"admin,omitempty"`
}

func ToTicketMessageResponse(m *models.TicketMessage) TicketMessageResponse {
	resp := TicketMessageResponse{
		ID:         m.ID,
		SenderType: m.SenderType,
		Message:    m.Message,
		CreatedAt:  m.CreatedAt.Format(time.RFC3339),
	}

	if m.AdminID != nil {
		resp.AdminID = m.AdminID
	}

	if m.Admin != nil {
		resp.Admin = m.Admin.Username
	}

	return resp
}

func ToTicketMessageResponses(items []models.TicketMessage) []TicketMessageResponse {
	responses := make([]TicketMessageResponse, len(items))
	for i := range items {
		responses[i] = ToTicketMessageResponse(&items[i])
	}
	return responses
}

type PublicTicketMessageResponse struct {
	ID         uuid.UUID `json:"id"`
	SenderType string    `json:"sender_type"`
	SenderName string    `json:"sender_name"`
	Message    string    `json:"message"`
	CreatedAt  string    `json:"created_at"`
}

type PublicTicketResponse struct {
	Subject   string                        `json:"subject"`
	Message   string                        `json:"message"`
	Status    string                        `json:"status"`
	CreatedAt string                        `json:"created_at"`
	Messages  []PublicTicketMessageResponse `json:"messages"`
}

func getSupportTeamName(language string) string {
	if translation.Bundle != nil {
		localizer := i18n.NewLocalizer(translation.Bundle, language)
		if name, err := localizer.Localize(&i18n.LocalizeConfig{
			MessageID: "ticket.supportTeamName",
		}); err == nil {
			return name
		}
	}

	switch translation.ParseLanguage(language) {
	case "pt":
		return "Equipe CABGen"
	case "es":
		return "Equipo CABGen"
	default:
		return "CABGen Team"
	}
}

func ToPublicTicketMessageResponse(m *models.TicketMessage,
	ticketName, language string) PublicTicketMessageResponse {
	senderName := ticketName
	if m.SenderType == models.TicketMessageSenderAdmin {
		senderName = getSupportTeamName(language)
	}

	return PublicTicketMessageResponse{
		ID:         m.ID,
		SenderType: m.SenderType,
		SenderName: senderName,
		Message:    m.Message,
		CreatedAt:  m.CreatedAt.Format(time.RFC3339),
	}
}

func ToPublicTicketResponse(t *models.Ticket, language string) PublicTicketResponse {
	messages := make([]PublicTicketMessageResponse, len(t.Messages))
	for i := range t.Messages {
		messages[i] = ToPublicTicketMessageResponse(&t.Messages[i], t.Name,
			language)
	}

	return PublicTicketResponse{
		Subject:   t.Subject,
		Message:   t.Message,
		Status:    t.Status,
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
		Messages:  messages,
	}
}
