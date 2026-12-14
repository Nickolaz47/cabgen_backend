package ticket_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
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

func TestGetTicketMessages(t *testing.T) {
	testutils.SetupTestContext()

	admin := testmodels.NewAdminLoginUser()
	ticketID := uuid.New()
	now := time.Now().UTC()
	mockMsgs := []models.TicketMessage{
		{
			ID:         uuid.New(),
			TicketID:   ticketID,
			SenderType: models.TicketMessageSenderCollaborator,
			Message:    "Hello team",
			CreatedAt:  now,
		},
		{
			ID:         uuid.New(),
			TicketID:   ticketID,
			SenderType: models.TicketMessageSenderAdmin,
			AdminID:    &admin.ID,
			Admin:      &admin,
			Message:    "Hi, looking into this.",
			CreatedAt:  now.Add(time.Minute),
		},
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindMessagesByTicketIDFunc: func(ctx context.Context,
				id uuid.UUID) ([]models.TicketMessage, error) {
				assert.Equal(t, ticketID, id)
				return mockMsgs, nil
			},
		}

		handler := ticket.NewAdminTicketHandler(svc)
		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/tickets/"+ticketID.String()+"/messages", "", nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		audit := &dtos.AuditInput{}
		c.Set(validations.AuditKey, audit)

		handler.GetMessages(c)

		expected := testutils.ToJSON(map[string]any{
			"data": presenters.ToTicketMessageResponses(mockMsgs),
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventAdminTicketsGetMessages, audit.Event)
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/tickets/invalid/messages", "", nil,
			gin.Params{{Key: "ticketId", Value: "invalid"}})
		handler.GetMessages(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		}), w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindMessagesByTicketIDFunc: func(ctx context.Context,
				id uuid.UUID) ([]models.TicketMessage, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/tickets/"+ticketID.String()+"/messages", "", nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		handler.GetMessages(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "Ticket not found.",
		}), w.Body.String())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindMessagesByTicketIDFunc: func(ctx context.Context,
				id uuid.UUID) ([]models.TicketMessage, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodGet,
			"/api/admin/tickets/"+ticketID.String()+"/messages", "", nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		handler.GetMessages(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		}), w.Body.String())
	})
}

func TestReplyAdminTicket(t *testing.T) {
	testutils.SetupTestContext()

	admin := testmodels.NewAdminLoginUser()
	mockUserToken := models.UserToken{
		ID:       admin.ID,
		Username: admin.Username,
		UserRole: admin.UserRole,
	}
	ticketID := uuid.New()
	mockMsg := models.TicketMessage{
		ID:         uuid.New(),
		TicketID:   ticketID,
		SenderType: models.TicketMessageSenderAdmin,
		AdminID:    &admin.ID,
		Admin:      &admin,
		Message:    "Please retry uploading your sample.",
		CreatedAt:  time.Now().UTC(),
	}
	validBody := testutils.ToJSON(dtos.CreateTicketMessageInput{
		Message: "Please retry uploading your sample.",
	})

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsAdminFunc: func(ctx context.Context, tID, aID uuid.UUID,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				error) {
				assert.Equal(t, ticketID, tID)
				assert.Equal(t, admin.ID, aID)
				assert.Equal(t, "Please retry uploading your sample.",
					input.Message)
				return &mockMsg, nil
			},
		}

		handler := ticket.NewAdminTicketHandler(svc)
		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/tickets/"+ticketID.String()+"/messages", validBody, nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)
		audit := &dtos.AuditInput{}
		c.Set(validations.AuditKey, audit)

		handler.Reply(c)

		expected := testutils.ToJSON(map[string]any{
			"message": "Ticket reply sent successfully.",
			"data":    presenters.ToTicketMessageResponse(&mockMsg),
		})

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventAdminTicketsReply, audit.Event)
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/tickets/invalid/messages", validBody, nil,
			gin.Params{{Key: "ticketId", Value: "invalid"}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Reply(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		}), w.Body.String())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/tickets/"+ticketID.String()+"/messages", validBody, nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})

		handler.Reply(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Error - Validation", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/tickets/"+ticketID.String()+"/messages",
			testutils.ToJSON(map[string]string{}), nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Reply(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "Message is required.",
		}), w.Body.String())
	})

	t.Run("Error - Ticket Resolved", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsAdminFunc: func(ctx context.Context, tID, aID uuid.UUID,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				error) {
				return nil, apperrors.ErrTicketResolvedReply
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/tickets/"+ticketID.String()+"/messages", validBody, nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Reply(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "This ticket has already been resolved and no longer accepts new messages.",
		}), w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsAdminFunc: func(ctx context.Context, tID, aID uuid.UUID,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/tickets/"+ticketID.String()+"/messages", validBody, nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Reply(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "Ticket not found.",
		}), w.Body.String())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsAdminFunc: func(ctx context.Context, tID, aID uuid.UUID,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := ticket.NewAdminTicketHandler(svc)

		c, w := testutils.SetupGinContext(http.MethodPost,
			"/api/admin/tickets/"+ticketID.String()+"/messages", validBody, nil,
			gin.Params{{Key: "ticketId", Value: ticketID.String()}})
		c.Set(validations.UserTokenKey, &mockUserToken)

		handler.Reply(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		}), w.Body.String())
	})
}
