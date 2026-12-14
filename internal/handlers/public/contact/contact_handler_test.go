package contact_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/contact"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/data"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateTicket(t *testing.T) {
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
			CreateFunc: func(ctx context.Context, input dtos.CreateTicketInput, language string) (
				*models.Ticket, error) {
				return &mockTicket, nil
			},
		}

		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact",
			testutils.ToJSON(dtos.CreateTicketInput{
				Name:        "Jão",
				Email:       "jao@mail.com",
				Institution: "Fiocruz",
				Subject:     "Wrong password",
				Message:     "Cannot access my account.",
			}),
			nil, nil,
		)

		handler.CreateTicket(c)

		expected := testutils.ToJSON(map[string]any{
			"message": "Contact ticket created successfully.",
			"data":    mockResponse,
		})

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	for _, tt := range data.CreateTicketValidationTests {
		t.Run(tt.Name, func(t *testing.T) {
			svc := &mocks.MockTicketService{}
			handler := contact.NewTicketHandler(svc)
			c, w := testutils.SetupGinContext(
				http.MethodPost, "/api/contact",
				tt.Body, nil, nil,
			)

			handler.CreateTicket(c)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, tt.Expected, w.Body.String())
		})
	}

	t.Run("Error - Internal Server Error", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			CreateFunc: func(ctx context.Context, input dtos.CreateTicketInput, language string) (
				*models.Ticket, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact",
			testutils.ToJSON(dtos.CreateTicketInput{
				Name:        "Jão",
				Email:       "jao@mail.com",
				Institution: "Fiocruz",
				Subject:     "Wrong password",
				Message:     "Cannot access my account.",
			}),
			nil, nil,
		)

		handler.CreateTicket(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestGetTicketByToken(t *testing.T) {
	testutils.SetupTestContext()

	admin := testmodels.NewAdminLoginUser()
	mockTicket := testmodels.NewTicket(
		uuid.NewString(),
		"Jão",
		"jao@mail.com",
		"Fiocruz",
		"Wrong password",
		"Cannot access my account.",
		&admin,
	)
	mockTicket.Messages = []models.TicketMessage{
		{
			ID:         uuid.New(),
			TicketID:   mockTicket.ID,
			SenderType: models.TicketMessageSenderAdmin,
			AdminID:    &admin.ID,
			Admin:      &admin,
			Message:    "Try resetting your password.",
		},
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindByTokenFunc: func(ctx context.Context, rawToken string) (
				*models.Ticket, error) {
				assert.Equal(t, "secret-token", rawToken)
				return &mockTicket, nil
			},
		}

		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/contact/tickets/secret-token",
			"", nil, gin.Params{{Key: "token", Value: "secret-token"}},
		)
		audit := &dtos.AuditInput{}
		c.Set(validations.AuditKey, audit)

		handler.GetTicketByToken(c)

		expected := testutils.ToJSON(map[string]any{
			"data": presenters.ToPublicTicketResponse(&mockTicket, "en"),
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventContactTicketGet, audit.Event)
	})

	t.Run("Error - Empty Token", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/contact/tickets/",
			"", nil, gin.Params{{Key: "token", Value: "   "}},
		)

		handler.GetTicketByToken(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		}), w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindByTokenFunc: func(ctx context.Context, rawToken string) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/contact/tickets/missing",
			"", nil, gin.Params{{Key: "token", Value: "missing"}},
		)

		handler.GetTicketByToken(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "Ticket not found.",
		}), w.Body.String())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			FindByTokenFunc: func(ctx context.Context, rawToken string) (
				*models.Ticket, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/contact/tickets/secret",
			"", nil, gin.Params{{Key: "token", Value: "secret"}},
		)

		handler.GetTicketByToken(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		}), w.Body.String())
	})
}

func TestReplyTicket(t *testing.T) {
	testutils.SetupTestContext()

	ticketID := uuid.New()
	msg := models.TicketMessage{
		ID:         uuid.New(),
		TicketID:   ticketID,
		SenderType: models.TicketMessageSenderCollaborator,
		Message:    "Still unable to sign in.",
	}
	validBody := testutils.ToJSON(dtos.CreateTicketMessageInput{
		Message: "Still unable to sign in.",
	})

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsUserFunc: func(ctx context.Context, rawToken string,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				string, error) {
				assert.Equal(t, "secret-token", rawToken)
				assert.Equal(t, "Still unable to sign in.", input.Message)
				return &msg, "Jão", nil
			},
		}

		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact/tickets/secret-token/messages",
			validBody, nil, gin.Params{{Key: "token", Value: "secret-token"}},
		)
		audit := &dtos.AuditInput{}
		c.Set(validations.AuditKey, audit)

		handler.ReplyTicket(c)

		expected := testutils.ToJSON(map[string]any{
			"message": "Ticket reply sent successfully.",
			"data": presenters.ToPublicTicketMessageResponse(&msg, "Jão",
				"en"),
		})

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventContactTicketReply, audit.Event)
	})

	t.Run("Error - Empty Token", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact/tickets//messages",
			validBody, nil, gin.Params{{Key: "token", Value: ""}},
		)

		handler.ReplyTicket(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		}), w.Body.String())
	})

	t.Run("Error - Validation Required", func(t *testing.T) {
		svc := &mocks.MockTicketService{}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact/tickets/secret-token/messages",
			testutils.ToJSON(map[string]string{}), nil,
			gin.Params{{Key: "token", Value: "secret-token"}},
		)

		handler.ReplyTicket(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "Message is required.",
		}), w.Body.String())
	})

	t.Run("Error - Ticket Resolved", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsUserFunc: func(ctx context.Context, rawToken string,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				string, error) {
				return nil, "", apperrors.ErrTicketResolvedReply
			},
		}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact/tickets/secret-token/messages",
			validBody, nil, gin.Params{{Key: "token", Value: "secret-token"}},
		)

		handler.ReplyTicket(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "This ticket has already been resolved and no longer accepts new messages.",
		}), w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsUserFunc: func(ctx context.Context, rawToken string,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				string, error) {
				return nil, "", apperrors.ErrNotFound
			},
		}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact/tickets/missing/messages",
			validBody, nil, gin.Params{{Key: "token", Value: "missing"}},
		)

		handler.ReplyTicket(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "Ticket not found.",
		}), w.Body.String())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		svc := &mocks.MockTicketService{
			ReplyAsUserFunc: func(ctx context.Context, rawToken string,
				input dtos.CreateTicketMessageInput) (*models.TicketMessage,
				string, error) {
				return nil, "", apperrors.ErrInternal
			},
		}
		handler := contact.NewTicketHandler(svc)
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/contact/tickets/secret/messages",
			validBody, nil, gin.Params{{Key: "token", Value: "secret"}},
		)

		handler.ReplyTicket(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		}), w.Body.String())
	})
}
