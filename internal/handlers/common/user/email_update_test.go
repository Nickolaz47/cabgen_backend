package user_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/user"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/data"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestRequestEmailUpdate(t *testing.T) {
	testutils.SetupTestContext()

	mockLoginUser := testmodels.NewLoginUser()
	mockToken := mockLoginUser.ToToken()

	body := `{"new_email":"new@example.com","confirm_new_email":"new@example.com"}`

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockUserService{
			RequestEmailUpdateFunc: func(ctx context.Context, ID uuid.UUID,
				input models.RequestEmailUpdateInput) error {
				return nil
			},
		}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/request-email-update", body,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.RequestEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"message": "A confirmation link has been sent to your new email address. Please check your inbox.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Missing user in context", func(t *testing.T) {
		svc := &mocks.MockUserService{}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/request-email-update", body,
			nil, nil,
		)
		handler.RequestEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Unauthorized. Please log in to continue.",
		})

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	for _, tt := range data.RequestEmailUpdateTests {
		t.Run(tt.Name, func(t *testing.T) {
			svc := &mocks.MockUserService{}
			handler := user.NewUserHandler(svc, auth.Config{})

			c, w := testutils.SetupGinContext(
				http.MethodPost, "/api/users/me/request-email-update", tt.Body,
				nil, nil,
			)
			c.Set(validations.UserTokenKey, &mockToken)
			handler.RequestEmailUpdate(c)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, tt.Expected, w.Body.String())
		})
	}

	t.Run("Error - Emails do not match", func(t *testing.T) {
		svc := &mocks.MockUserService{}
		handler := user.NewUserHandler(svc, auth.Config{})

		invalidBody := `{"new_email":"new@example.com","confirm_new_email":"other@example.com"}`
		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/request-email-update", invalidBody,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.RequestEmailUpdate(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Error - Email same as current", func(t *testing.T) {
		svc := &mocks.MockUserService{
			RequestEmailUpdateFunc: func(ctx context.Context, ID uuid.UUID,
				input models.RequestEmailUpdateInput) error {
				return apperrors.ErrEmailSame
			},
		}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/request-email-update", body,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.RequestEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The new email is the same as your current email.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Duplicate Task", func(t *testing.T) {
		svc := &mocks.MockUserService{
			RequestEmailUpdateFunc: func(ctx context.Context, ID uuid.UUID,
				input models.RequestEmailUpdateInput) error {
				return apperrors.ErrDuplicateTask
			},
		}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/request-email-update", body,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.RequestEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "A request is already pending. Please try again later.",
		})

		assert.Equal(t, http.StatusConflict, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		svc := &mocks.MockUserService{
			RequestEmailUpdateFunc: func(ctx context.Context, ID uuid.UUID,
				input models.RequestEmailUpdateInput) error {
				return apperrors.ErrNotFound
			},
		}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/request-email-update", body,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.RequestEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "User not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestConfirmEmailUpdate(t *testing.T) {
	testutils.SetupTestContext()

	mockLoginUser := testmodels.NewLoginUser()
	mockToken := mockLoginUser.ToToken()

	body := `{"token":"valid-token"}`

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockUserService{
			ConfirmEmailUpdateFunc: func(ctx context.Context, ID uuid.UUID,
				input models.ConfirmEmailUpdateInput) error {
				return nil
			},
		}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/confirm-email-update", body,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.ConfirmEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"message": "Email updated successfully.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Missing user in context", func(t *testing.T) {
		svc := &mocks.MockUserService{}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/confirm-email-update", body,
			nil, nil,
		)
		handler.ConfirmEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Unauthorized. Please log in to continue.",
		})

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	for _, tt := range data.ConfirmEmailUpdateTests {
		t.Run(tt.Name, func(t *testing.T) {
			svc := &mocks.MockUserService{}
			handler := user.NewUserHandler(svc, auth.Config{})

			c, w := testutils.SetupGinContext(
				http.MethodPost, "/api/users/me/confirm-email-update", tt.Body,
				nil, nil,
			)
			c.Set(validations.UserTokenKey, &mockToken)
			handler.ConfirmEmailUpdate(c)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, tt.Expected, w.Body.String())
		})
	}

	t.Run("Error - Invalid Token", func(t *testing.T) {
		svc := &mocks.MockUserService{
			ConfirmEmailUpdateFunc: func(ctx context.Context, ID uuid.UUID,
				input models.ConfirmEmailUpdateInput) error {
				return apperrors.ErrInvalidEmailUpdateToken
			},
		}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/confirm-email-update", body,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.ConfirmEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Invalid email update link. Please request a new one.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Expired Token", func(t *testing.T) {
		svc := &mocks.MockUserService{
			ConfirmEmailUpdateFunc: func(ctx context.Context, ID uuid.UUID,
				input models.ConfirmEmailUpdateInput) error {
				return apperrors.ErrExpiredEmailUpdateToken
			},
		}
		handler := user.NewUserHandler(svc, auth.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost, "/api/users/me/confirm-email-update", body,
			nil, nil,
		)
		c.Set(validations.UserTokenKey, &mockToken)
		handler.ConfirmEmailUpdate(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Email update link expired. Please request a new one.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
