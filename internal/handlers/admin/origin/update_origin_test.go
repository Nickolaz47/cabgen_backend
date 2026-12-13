package origin_test

import (
	"context"
	"net/http"
	"testing"

	"errors"
	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/origin"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/data"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUpdateOrigin(t *testing.T) {
	testutils.SetupTestContext()

	names := map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"}
	isActive := true

	updateInput := dtos.OriginUpdateInput{
		Names:    names,
		IsActive: &isActive,
	}

	mockOrigin := testmodels.NewOrigin(
		uuid.New().String(),
		names,
		isActive,
	)

	mockResponse := mockOrigin.ToAdminDetailResponse()

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockOriginService{
			UpdateFunc: func(ctx context.Context, ID uuid.UUID, input dtos.OriginUpdateInput) (*models.OriginAdminDetailResponse, error) {
				return &mockResponse, nil
			},
		}

		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/origin",
			testutils.ToJSON(updateInput),
			nil,
			gin.Params{{Key: "originId", Value: uuid.NewString()}},
		)

		handler.UpdateOrigin(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data": mockResponse,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	for _, tt := range data.UpdateOriginTests {
		t.Run(tt.Name, func(t *testing.T) {
			svc := &mocks.MockOriginService{}
			handler := origin.NewAdminOriginHandler(svc)

			c, w := testutils.SetupGinContext(
				http.MethodPut,
				"/api/admin/origin",
				tt.Body,
				nil,
				gin.Params{{Key: "originId", Value: uuid.NewString()}},
			)

			handler.UpdateOrigin(c)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, tt.Expected, w.Body.String())
		})
	}

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockOriginService{}
		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/origin",
			"",
			nil,
			gin.Params{{Key: "originId", Value: "12"}},
		)

		handler.UpdateOrigin(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "The URL ID is invalid.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Not found", func(t *testing.T) {
		svc := &mocks.MockOriginService{
			UpdateFunc: func(ctx context.Context, ID uuid.UUID, input dtos.OriginUpdateInput) (*models.OriginAdminDetailResponse, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/origin",
			testutils.ToJSON(updateInput),
			nil,
			gin.Params{{Key: "originId", Value: uuid.NewString()}},
		)

		handler.UpdateOrigin(c)

		expected := testutils.ToJSON(
			map[string]string{"error": "Origin not found."},
		)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Conflict", func(t *testing.T) {
		svc := &mocks.MockOriginService{
			UpdateFunc: func(ctx context.Context, ID uuid.UUID, input dtos.OriginUpdateInput) (*models.OriginAdminDetailResponse, error) {
				return nil, apperrors.ErrConflict
			},
		}

		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/origin",
			testutils.ToJSON(updateInput),
			nil,
			gin.Params{{Key: "originId", Value: uuid.NewString()}},
		)

		handler.UpdateOrigin(c)

		expected := testutils.ToJSON(
			map[string]string{"error": "Origin already exists."},
		)

		assert.Equal(t, http.StatusConflict, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockOriginService{
			UpdateFunc: func(ctx context.Context, ID uuid.UUID, input dtos.OriginUpdateInput) (*models.OriginAdminDetailResponse, error) {
				return nil, errors.New("database error")
			},
		}

		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/origin",
			testutils.ToJSON(updateInput),
			nil,
			gin.Params{{Key: "originId", Value: uuid.NewString()}},
		)

		handler.UpdateOrigin(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
