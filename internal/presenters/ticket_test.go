package presenters_test

import (
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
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
