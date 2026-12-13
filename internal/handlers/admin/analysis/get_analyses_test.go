package analysis_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/analysis"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetAnalyses(t *testing.T) {
	testutils.SetupTestContext()

	mockAnalysis := testmodels.CreateMockAnalysis()
	mockResponse := mockAnalysis.ToResponse("en")

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			FindAllFunc: func(ctx context.Context, userID uuid.UUID,
				filter dtos.AnalysisFilter, offset int, language string) (
				[]models.AnalysisResponse, int, error) {
				return []models.AnalysisResponse{mockResponse}, 1, nil
			},
		}

		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/analysis", "", nil, nil,
		)
		handler.GetAnalyses(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data":        []models.AnalysisResponse{mockResponse},
				"total_pages": 1,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			FindAllFunc: func(ctx context.Context, userID uuid.UUID,
				filter dtos.AnalysisFilter, offset int, language string) (
				[]models.AnalysisResponse, int, error) {
				return nil, 0, apperrors.ErrInternal
			},
		}

		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/analysis", "", nil, nil,
		)
		handler.GetAnalyses(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid Page", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{}

		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/analysis?page=0", "", nil, nil,
		)
		handler.GetAnalyses(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Invalid query parameters.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - With page", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			FindAllFunc: func(ctx context.Context, userID uuid.UUID,
				filter dtos.AnalysisFilter, offset int, language string) (
				[]models.AnalysisResponse, int, error) {
				assert.Equal(t, 100, offset)
				return []models.AnalysisResponse{mockResponse}, 5, nil
			},
		}

		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/analysis?page=2", "", nil, nil,
		)
		handler.GetAnalyses(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data":        []models.AnalysisResponse{mockResponse},
				"total_pages": 5,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

}
