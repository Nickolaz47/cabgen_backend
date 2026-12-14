package ticket_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/ticket"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetTickets(t *testing.T) {
	testutils.SetupTestContext()

	admin := testmodels.NewAdminLoginUser()
	mockTicket := testmodels.NewTicket(
		uuid.NewString(),
		"Jão",
		"jão@mail.com",
		"Fiocruz",
		"Wrong password",
		"Cannot access my account.",
		&admin,
	)
	mockResponse := presenters.ToTicketResponse(&mockTicket)

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindAllFunc: func(ctx context.Context, filter dtos.TicketFilter) (
				[]models.Ticket, error) {
				return []models.Ticket{mockTicket}, nil
			},
		}

		handler := ticket.NewAdminTicketHandler(svc)
		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/ticket", "", nil, nil)
		handler.GetTickets(c)

		expected := testutils.ToJSON(map[string][]presenters.TicketResponse{
			"data": {mockResponse},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - With Filter", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindAllFunc: func(ctx context.Context, filter dtos.TicketFilter) (
				[]models.Ticket, error) {
				assert.Equal(t, models.TicketStatusOpen, filter.Status)
				return []models.Ticket{mockTicket}, nil
			},
		}

		handler := ticket.NewAdminTicketHandler(svc)
		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/ticket?status="+models.TicketStatusOpen, "", nil, nil)
		handler.GetTickets(c)

		expected := testutils.ToJSON(map[string][]presenters.TicketResponse{
			"data": {mockResponse},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - With Admin Filter", func(t *testing.T) {
		adminID := uuid.New()
		svc := &mocks.MockTicketService{
			FindAllFunc: func(ctx context.Context, filter dtos.TicketFilter) (
				[]models.Ticket, error) {
				assert.Equal(t, &adminID, filter.AdminID)
				return []models.Ticket{mockTicket}, nil
			},
		}

		handler := ticket.NewAdminTicketHandler(svc)
		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/ticket?admin="+adminID.String(), "", nil, nil)
		handler.GetTickets(c)

		expected := testutils.ToJSON(map[string][]presenters.TicketResponse{
			"data": {mockResponse},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Query Param", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/ticket?admin=not-a-uuid", "", nil, nil)
		handler.GetTickets(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Invalid query parameters.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindAllFunc: func(ctx context.Context, filter dtos.TicketFilter) (
				[]models.Ticket, error) {
				return nil, apperrors.ErrInternal
			},
		}

		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/ticket", "", nil, nil,
		)
		handler.GetTickets(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
