package presenters_test

import (
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToTicketResponse(t *testing.T) {
	admin := testmodels.NewAdminLoginUser()
	ticket := models.Ticket{
		ID:          uuid.New(),
		Name:        "Jão",
		Email:       "jão@mail.com",
		Institution: "Fiocruz",
		Subject:     "Wrong password",
		Message:     "Cannot access my account.",
		Status:      models.TicketStatusOpen,
		CreatedAt:   time.Date(2025, 12, 31, 1, 30, 00, 00, time.UTC),
		AdminID:     &admin.ID,
		Admin:       &admin,
	}

	expected := presenters.TicketResponse{
		ID:          ticket.ID,
		Name:        ticket.Name,
		Email:       ticket.Email,
		Institution: ticket.Institution,
		Subject:     ticket.Subject,
		Message:     ticket.Message,
		Status:      ticket.Status,
		CreatedAt:   ticket.CreatedAt.Format(time.RFC3339),
		AdminID:     &admin.ID,
		Admin:       admin.Username,
	}
	result := presenters.ToTicketResponse(&ticket)

	assert.Equal(t, expected, result)
}

func TestToTicketMessageResponses(t *testing.T) {
	admin := testmodels.NewAdminLoginUser()
	now := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)

	msg := models.TicketMessage{
		ID:         uuid.New(),
		TicketID:   uuid.New(),
		SenderType: models.TicketMessageSenderAdmin,
		AdminID:    &admin.ID,
		Admin:      &admin,
		Message:    "We fixed your issue.",
		CreatedAt:  now,
	}

	result := presenters.ToTicketMessageResponses([]models.TicketMessage{msg})
	expected := []presenters.TicketMessageResponse{
		{
			ID:         msg.ID,
			SenderType: models.TicketMessageSenderAdmin,
			Message:    msg.Message,
			CreatedAt:  now.Format(time.RFC3339),
			AdminID:    &admin.ID,
			Admin:      admin.Username,
		},
	}

	assert.Equal(t, expected, result)
}

func TestToPublicTicketResponse(t *testing.T) {
	translation.LoadTranslation()

	admin := testmodels.NewAdminLoginUser()
	now := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)

	ticket := models.Ticket{
		ID:        uuid.New(),
		Name:      "Maria",
		Email:     "maria@mail.com",
		Subject:   "Login error",
		Message:   "Cannot login.",
		Status:    models.TicketStatusInProgress,
		CreatedAt: now,
		AdminID:   &admin.ID,
		Admin:     &admin,
		Messages: []models.TicketMessage{
			{
				ID:         uuid.New(),
				SenderType: models.TicketMessageSenderAdmin,
				AdminID:    &admin.ID,
				Admin:      &admin,
				Message:    "Try resetting password.",
				CreatedAt:  now.Add(time.Minute),
			},
			{
				ID:         uuid.New(),
				SenderType: models.TicketMessageSenderCollaborator,
				Message:    "Worked, thanks!",
				CreatedAt:  now.Add(2 * time.Minute),
			},
		},
	}

	ptResp := presenters.ToPublicTicketResponse(&ticket, "pt")
	assert.Equal(t, ticket.Subject, ptResp.Subject)
	assert.Equal(t, ticket.Message, ptResp.Message)
	assert.Equal(t, ticket.Status, ptResp.Status)
	assert.Equal(t, now.Format(time.RFC3339), ptResp.CreatedAt)
	if assert.Len(t, ptResp.Messages, 2) {
		assert.Equal(t, "Equipe CABGen", ptResp.Messages[0].SenderName)
		assert.Equal(t, models.TicketMessageSenderAdmin, ptResp.Messages[0].SenderType)
		assert.Equal(t, "Maria", ptResp.Messages[1].SenderName)
		assert.Equal(t, models.TicketMessageSenderCollaborator, ptResp.Messages[1].SenderType)
	}

	enResp := presenters.ToPublicTicketResponse(&ticket, "en")
	assert.Equal(t, "CABGen Team", enResp.Messages[0].SenderName)
}
