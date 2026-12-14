package ticket_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/ticket"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAssignTicket(t *testing.T) {
	testutils.SetupTestContext()

	admin := testmodels.NewAdminLoginUser()
	mockUserToken := models.UserToken{
		ID:       admin.ID,
		Username: admin.Username,
		UserRole: admin.UserRole,
	}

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
			AssignFunc: func(ctx context.Context, ticketID, adminID uuid.UUID) (
				*models.Ticket, error) {
				return &mockTicket, nil
			},
		}

		handler := ticket.NewAdminTicketHandler(svc)
		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/ticket", "", nil,
			gin.Params{{Key: "ticketId", Value: mockTicket.ID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Assign(c)

		expected := testutils.ToJSON(map[string]presenters.TicketResponse{
			"data": mockResponse,
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/ticket", "", nil,
			gin.Params{{Key: "ticketId", Value: "abc123"}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Assign(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "The URL ID is invalid.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/ticket", "", nil,
			gin.Params{{Key: "ticketId", Value: mockTicket.ID.String()}})

		handler.Assign(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Unauthorized. Please log in to continue.",
			},
		)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Ticket Is Not Open", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			AssignFunc: func(ctx context.Context, ticketID, adminID uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrTicketIsNotOpen
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/ticket", "", nil,
			gin.Params{{Key: "ticketId", Value: mockTicket.ID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Assign(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Cannot assign a ticket that is in progress or already resolved to an admin.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			AssignFunc: func(ctx context.Context, ticketID, adminID uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/ticket", "", nil,
			gin.Params{{Key: "ticketId", Value: mockTicket.ID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Assign(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Ticket not found.",
			},
		)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server Error", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			AssignFunc: func(ctx context.Context, ticketID, adminID uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/ticket", "", nil,
			gin.Params{{Key: "ticketId", Value: mockTicket.ID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Assign(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
