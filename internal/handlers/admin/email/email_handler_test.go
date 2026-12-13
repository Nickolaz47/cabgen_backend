package email_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/email"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func newMockAdminEmailService(
	sendToUser func(ctx context.Context, userID uuid.UUID,
		input models.AdminSendEmailInput) error,
	sendToAll func(ctx context.Context,
		input models.AdminSendEmailInput) error,
	sendDirect func(ctx context.Context,
		input models.AdminDirectEmailInput, language string) error,
) *mocks.MockAdminEmailService {
	return &mocks.MockAdminEmailService{
		SendToUserFunc:     sendToUser,
		SendToAllUsersFunc: sendToAll,
		SendDirectFunc:     sendDirect,
	}
}

func TestAdminEmailSendToUser(t *testing.T) {
	testutils.SetupTestContext()

	userID := uuid.New()
	validInput := map[string]any{
		"subject": "Maintenance",
		"body":    "The system will be down tonight.",
	}
	params := gin.Params{{Key: "userId", Value: userID.String()}}

	t.Run("Success", func(t *testing.T) {
		svc := newMockAdminEmailService(
			func(ctx context.Context, id uuid.UUID,
				input models.AdminSendEmailInput) error {
				assert.Equal(t, userID, id)
				assert.Equal(t, "Maintenance", input.Subject)
				return nil
			}, nil, nil)
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/users/"+userID.String(),
			testutils.ToJSON(validInput),
			nil,
			params,
		)

		handler.SendToUser(c)

		expected := testutils.ToJSON(map[string]string{
			"message": "Email queued successfully.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid UUID", func(t *testing.T) {
		svc := newMockAdminEmailService(nil, nil, nil)
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/users/not-a-uuid",
			testutils.ToJSON(validInput),
			nil,
			gin.Params{{Key: "userId", Value: "not-a-uuid"}},
		)

		handler.SendToUser(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Invalid query parameters.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Input", func(t *testing.T) {
		svc := newMockAdminEmailService(nil, nil, nil)
		handler := email.NewAdminEmailHandler(svc)

		invalidInput := testutils.CopyMap(validInput)
		delete(invalidInput, "body")

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/users/"+userID.String(),
			testutils.ToJSON(invalidInput),
			nil,
			params,
		)

		handler.SendToUser(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "error")
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		svc := newMockAdminEmailService(
			func(ctx context.Context, id uuid.UUID,
				input models.AdminSendEmailInput) error {
				return apperrors.ErrUserNotFound
			}, nil, nil)
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/users/"+userID.String(),
			testutils.ToJSON(validInput),
			nil,
			params,
		)

		handler.SendToUser(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "User not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := newMockAdminEmailService(
			func(ctx context.Context, id uuid.UUID,
				input models.AdminSendEmailInput) error {
				return apperrors.ErrInternal
			}, nil, nil)
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/users/"+userID.String(),
			testutils.ToJSON(validInput),
			nil,
			params,
		)

		handler.SendToUser(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestAdminEmailBroadcast(t *testing.T) {
	testutils.SetupTestContext()

	validInput := map[string]any{
		"subject": "Maintenance",
		"body":    "The system will be down tonight.",
	}

	t.Run("Success", func(t *testing.T) {
		svc := newMockAdminEmailService(nil,
			func(ctx context.Context,
				input models.AdminSendEmailInput) error {
				assert.Equal(t, "Maintenance", input.Subject)
				return nil
			}, nil)
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/broadcast",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)

		handler.BroadcastEmail(c)

		expected := testutils.ToJSON(map[string]string{
			"message": "Email queued for all active users.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Input", func(t *testing.T) {
		svc := newMockAdminEmailService(nil, nil, nil)
		handler := email.NewAdminEmailHandler(svc)

		invalidInput := testutils.CopyMap(validInput)
		delete(invalidInput, "subject")

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/broadcast",
			testutils.ToJSON(invalidInput),
			nil,
			nil,
		)

		handler.BroadcastEmail(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "error")
	})

	t.Run("Error - No Active Users", func(t *testing.T) {
		svc := newMockAdminEmailService(nil,
			func(ctx context.Context,
				input models.AdminSendEmailInput) error {
				return apperrors.ErrNotFound
			}, nil)
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/broadcast",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)

		handler.BroadcastEmail(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "User not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := newMockAdminEmailService(nil,
			func(ctx context.Context,
				input models.AdminSendEmailInput) error {
				return apperrors.ErrInternal
			}, nil)
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails/broadcast",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)

		handler.BroadcastEmail(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestAdminEmailSendDirect(t *testing.T) {
	testutils.SetupTestContext()

	validInput := map[string]any{
		"email":   "someone@example.com",
		"subject": "Hello",
		"body":    "Message.",
	}

	t.Run("Success", func(t *testing.T) {
		svc := newMockAdminEmailService(nil, nil,
			func(ctx context.Context,
				input models.AdminDirectEmailInput, language string) error {
				assert.Equal(t, "someone@example.com", input.Email)
				assert.Equal(t, "en", language)
				return nil
			})
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)

		handler.SendDirect(c)

		expected := testutils.ToJSON(map[string]string{
			"message": "Email queued successfully.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Email", func(t *testing.T) {
		svc := newMockAdminEmailService(nil, nil, nil)
		handler := email.NewAdminEmailHandler(svc)

		invalidInput := testutils.CopyMap(validInput)
		invalidInput["email"] = "not-an-email"

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails",
			testutils.ToJSON(invalidInput),
			nil,
			nil,
		)

		handler.SendDirect(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "error")
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := newMockAdminEmailService(nil, nil,
			func(ctx context.Context,
				input models.AdminDirectEmailInput, language string) error {
				return apperrors.ErrInternal
			})
		handler := email.NewAdminEmailHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/emails",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)

		handler.SendDirect(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
