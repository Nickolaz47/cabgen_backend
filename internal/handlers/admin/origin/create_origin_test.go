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
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/data"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateOrigin(t *testing.T) {
	testutils.SetupTestContext()

	names := map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"}
	isActive := true

	createInput := dtos.OriginCreateInput{
		Names:    names,
		IsActive: isActive,
	}

	mockOrigin := testmodels.NewOrigin(
		uuid.NewString(),
		names,
		isActive,
	)

	mockResponse := presenters.ToOriginAdminDetailResponse(&mockOrigin)

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockOriginService{
			CreateFunc: func(ctx context.Context, input dtos.OriginCreateInput) (*models.Origin, error) {
				return &mockOrigin, nil
			},
		}

		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/origin",
			testutils.ToJSON(createInput),
			nil,
			nil,
		)

		handler.CreateOrigin(c)

		expected := testutils.ToJSON(
			map[string]any{
				"message": "Origin created successfully.",
				"data":    mockResponse,
			},
		)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	for _, tt := range data.CreateOriginTests {
		t.Run(tt.Name, func(t *testing.T) {
			svc := &mocks.MockOriginService{}
			handler := origin.NewAdminOriginHandler(svc)

			c, w := testutils.SetupGinContext(
				http.MethodPost,
				"/api/admin/origin",
				tt.Body,
				nil,
				nil,
			)

			handler.CreateOrigin(c)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, tt.Expected, w.Body.String())
		})
	}

	t.Run("Error - Conflict", func(t *testing.T) {
		svc := &mocks.MockOriginService{
			CreateFunc: func(ctx context.Context, input dtos.OriginCreateInput) (*models.Origin, error) {
				return nil, apperrors.ErrConflict
			},
		}

		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/origin",
			testutils.ToJSON(createInput),
			nil,
			nil,
		)

		handler.CreateOrigin(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Origin already exists.",
			},
		)

		assert.Equal(t, http.StatusConflict, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockOriginService{
			CreateFunc: func(ctx context.Context, input dtos.OriginCreateInput) (*models.Origin, error) {
				return nil, errors.New("database error")
			},
		}

		handler := origin.NewAdminOriginHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/origin",
			testutils.ToJSON(createInput),
			nil,
			nil,
		)

		handler.CreateOrigin(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
