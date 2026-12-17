package elapsedtime_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/elapsedtime"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/stretchr/testify/assert"
)

func TestGetElapsedTimeStatsByStep(t *testing.T) {
	testutils.SetupTestContext()

	stat := models.StepElapsedTime{
		Step:            models.StepKraken2,
		TotalRuns:       4,
		AverageDuration: 45,
		MinDuration:     20,
		MaxDuration:     80,
		P50Duration:     40,
		P95Duration:     75,
		P99Duration:     79,
	}

	t.Run("Success - All steps", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetStatsByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.StepElapsedTime, error) {
				assert.Empty(t, step)
				return []models.StepElapsedTime{stat}, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/stats", "", nil, nil)
		handler.GetElapsedTimeStatsByStep(c)

		expected := testutils.ToJSON(map[string]any{
			"data": []presenters.StepElapsedTimeResponse{
				presenters.ToStepElapsedTimeResponse(&stat),
			},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - Specific step", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetStatsByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.StepElapsedTime, error) {
				assert.Equal(t, models.StepKraken2, step)
				return []models.StepElapsedTime{stat}, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/stats?step=Kraken2",
			"", nil, nil)
		handler.GetElapsedTimeStatsByStep(c)

		expected := testutils.ToJSON(map[string]any{
			"data": []presenters.StepElapsedTimeResponse{
				presenters.ToStepElapsedTimeResponse(&stat),
			},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid step", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetStatsByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.StepElapsedTime, error) {
				return nil, apperrors.ErrInvalidValue
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/stats?step=Unknown",
			"", nil, nil)
		handler.GetElapsedTimeStatsByStep(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "Invalid analysis step.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetStatsByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.StepElapsedTime, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/stats", "", nil, nil)
		handler.GetElapsedTimeStatsByStep(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
