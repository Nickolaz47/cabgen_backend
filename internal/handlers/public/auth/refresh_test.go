package auth_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/auth"
	authHandler "github.com/CABGenOrg/cabgen_backend/internal/handlers/public/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/stretchr/testify/assert"
)

func TestRefresh(t *testing.T) {
	testutils.SetupTestContext()

	accessCookie := &http.Cookie{
		Name:     auth.Access,
		Value:    "accessToken",
		Path:     "/",
		Expires:  time.Now(),
		HttpOnly: true,
	}
	refreshCookie := &http.Cookie{
		Name:     auth.Refresh,
		Value:    "refreshToken",
		Path:     "/",
		Expires:  time.Now().Add(15 * time.Minute),
		HttpOnly: true,
	}

	t.Run("Success", func(t *testing.T) {
		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/auth/refresh",
			"", nil, nil,
		)
		c.Request.AddCookie(accessCookie)
		c.Request.AddCookie(refreshCookie)

		svc := &mocks.MockAuthService{
			RefreshFunc: func(ctx context.Context, tokenStr string) (*http.Cookie, models.UserRole, error) {
				newCookie := accessCookie
				newCookie.Expires = time.Now().Add(15 * time.Minute)
				return newCookie, models.Admin, nil
			},
		}
		handler := authHandler.NewAuthHandler(svc, authHandler.Config{})
		handler.Refresh(c)

		cookies := w.Result().Cookies()
		for _, cookie := range cookies {
			if cookie.Name == auth.Access {
				accessCookie = cookie
			}
		}

		expected := testutils.ToJSON(
			map[string]string{"message": "Access token renewed successfully."})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())

		assert.NotEmpty(t, accessCookie.Value)
		assert.Greater(t, accessCookie.Expires, time.Now())
	})

	t.Run("Error - Missing Refresh Token", func(t *testing.T) {
		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/auth/refresh",
			"", nil, nil,
		)

		svc := &mocks.MockAuthService{}
		handler := authHandler.NewAuthHandler(svc, authHandler.Config{})
		handler.Refresh(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Unauthorized. Please log in to continue."},
		)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/auth/refresh",
			"", nil, nil,
		)

		svc := &mocks.MockAuthService{
			RefreshFunc: func(ctx context.Context, tokenStr string) (*http.Cookie, models.UserRole, error) {
				return nil, "", apperrors.ErrUnauthorized
			},
		}
		handler := authHandler.NewAuthHandler(svc, authHandler.Config{})
		handler.Refresh(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Unauthorized. Please log in to continue."},
		)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/auth/refresh",
			"", nil, nil,
		)
		c.Request.AddCookie(accessCookie)
		c.Request.AddCookie(refreshCookie)

		svc := &mocks.MockAuthService{
			RefreshFunc: func(ctx context.Context, tokenStr string) (*http.Cookie, models.UserRole, error) {
				return nil, "", apperrors.ErrInternal
			},
		}
		handler := authHandler.NewAuthHandler(svc, authHandler.Config{})
		handler.Refresh(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("AdminOnly - blocks non-admin", func(t *testing.T) {
		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/auth/refresh",
			"", nil, nil,
		)
		c.Request.AddCookie(accessCookie)
		c.Request.AddCookie(refreshCookie)

		svc := &mocks.MockAuthService{
			RefreshFunc: func(ctx context.Context, tokenStr string) (*http.Cookie, models.UserRole, error) {
				return accessCookie, models.Collaborator, nil
			},
		}
		handler := authHandler.NewAuthHandler(svc, authHandler.Config{
			PlatformStatus: models.PlatformStatusAdminOnly,
		})
		handler.Refresh(c)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		assert.NotEmpty(t, w.Header().Get("Set-Cookie"))
	})
}
