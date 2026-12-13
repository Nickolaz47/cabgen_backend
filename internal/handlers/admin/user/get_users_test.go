package user_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/user"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/stretchr/testify/assert"
)

func TestGetUsers(t *testing.T) {
	testutils.SetupTestContext()
	lang := "en"

	mockUser := testmodels.NewLoginUser()
	mockUser2 := testmodels.NewAdminLoginUser()

	userResponse := mockUser.ToAdminResponse(lang)
	userResponse2 := mockUser2.ToAdminResponse(lang)

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockAdminUserService{
			FindFunc: func(ctx context.Context,
				filter dtos.AdminUserFilter, offset int,
				language string) ([]models.AdminUserResponse, int, error) {
				return []models.AdminUserResponse{userResponse, userResponse2}, 1, nil
			},
		}
		handler := user.NewAdminUserHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/users",
			"", nil, nil,
		)
		handler.GetUsers(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data":        []models.AdminUserResponse{userResponse, userResponse2},
				"total_pages": 1,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - With filter", func(t *testing.T) {
		svc := &mocks.MockAdminUserService{
			FindFunc: func(ctx context.Context,
				filter dtos.AdminUserFilter, offset int,
				language string) ([]models.AdminUserResponse, int, error) {
				assert.Equal(t, models.Admin, filter.UserRole)
				return []models.AdminUserResponse{userResponse2}, 1, nil
			},
		}
		handler := user.NewAdminUserHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/users?userRole="+string(models.Admin),
			"", nil, nil,
		)
		handler.GetUsers(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data":        []models.AdminUserResponse{userResponse2},
				"total_pages": 1,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Query Param", func(t *testing.T) {
		svc := &mocks.MockAdminUserService{}
		handler := user.NewAdminUserHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/users?active=maybe",
			"", nil, nil,
		)
		handler.GetUsers(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Invalid query parameters.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error", func(t *testing.T) {
		svc := &mocks.MockAdminUserService{
			FindFunc: func(ctx context.Context,
				filter dtos.AdminUserFilter, offset int,
				language string) ([]models.AdminUserResponse, int, error) {
				return nil, 0, apperrors.ErrInternal
			},
		}
		handler := user.NewAdminUserHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/users",
			"", nil, nil,
		)
		handler.GetUsers(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Page", func(t *testing.T) {
		svc := &mocks.MockAdminUserService{}
		handler := user.NewAdminUserHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/users?page=abc",
			"", nil, nil,
		)
		handler.GetUsers(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Invalid query parameters.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - With page", func(t *testing.T) {
		svc := &mocks.MockAdminUserService{
			FindFunc: func(ctx context.Context,
				filter dtos.AdminUserFilter, offset int,
				language string) ([]models.AdminUserResponse, int, error) {
				assert.Equal(t, 100, offset)
				return []models.AdminUserResponse{userResponse2}, 5, nil
			},
		}
		handler := user.NewAdminUserHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/users?page=2",
			"", nil, nil,
		)
		handler.GetUsers(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data":        []models.AdminUserResponse{userResponse2},
				"total_pages": 5,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

}
