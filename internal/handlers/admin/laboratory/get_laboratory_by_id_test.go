package laboratory_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/laboratory"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetLaboratoryByID(t *testing.T) {
	testutils.SetupTestContext()

	lab := testmodels.NewLaboratory(
		uuid.NewString(),
		"Laboratory 1",
		"LAB1",
		true,
	)

	adminResponse := presenters.ToLaboratoryAdminTableResponse(&lab)

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockLaboratoryService{
			FindByIDFunc: func(
				ctx context.Context,
				ID uuid.UUID,
			) (*models.Laboratory, error) {
				return &lab, nil
			},
		}
		handler := laboratory.NewAdminLaboratoryHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/laboratory",
			"",
			nil,
			gin.Params{{Key: "laboratoryId", Value: lab.ID.String()}},
		)
		handler.GetLaboratoryByID(c)

		expected := testutils.ToJSON(
			map[string]presenters.LaboratoryAdminTableResponse{
				"data": adminResponse,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockLaboratoryService{}
		handler := laboratory.NewAdminLaboratoryHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/laboratory",
			"",
			nil,
			nil,
		)
		handler.GetLaboratoryByID(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "The URL ID is invalid.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockLaboratoryService{
			FindByIDFunc: func(
				ctx context.Context,
				ID uuid.UUID,
			) (*models.Laboratory, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := laboratory.NewAdminLaboratoryHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/laboratory",
			"",
			nil,
			gin.Params{{Key: "laboratoryId", Value: uuid.NewString()}},
		)
		handler.GetLaboratoryByID(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Laboratory not found.",
			},
		)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockLaboratoryService{
			FindByIDFunc: func(
				ctx context.Context,
				ID uuid.UUID,
			) (*models.Laboratory, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := laboratory.NewAdminLaboratoryHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/laboratory",
			"",
			nil,
			gin.Params{{Key: "laboratoryId", Value: lab.ID.String()}},
		)
		handler.GetLaboratoryByID(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
