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
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetElapsedTimes(t *testing.T) {
	testutils.SetupTestContext()

	analysisID := uuid.New()
	et := models.ElapsedTime{
		ID:         uuid.New(),
		Step:       models.StepFastQC,
		Duration:   24,
		AnalysisID: &analysisID,
	}
	etStep := models.ElapsedTime{
		ID:         uuid.New(),
		Step:       models.StepUnicycler,
		Duration:   150,
		AnalysisID: &analysisID,
	}

	t.Run("Success - All", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindAllFunc: func(ctx context.Context) ([]models.ElapsedTime, error) {
				return []models.ElapsedTime{et}, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times", "", nil, nil)
		handler.GetElapsedTimes(c)

		expected := testutils.ToJSON(map[string]any{
			"data": []presenters.ElapsedTimeResponse{
				presenters.ToElapsedTimeResponse(&et),
			},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - Filtered by step", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.ElapsedTime, error) {
				assert.Equal(t, models.StepUnicycler, step)
				return []models.ElapsedTime{etStep}, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times?step=Unicycler",
			"", nil, nil)
		handler.GetElapsedTimes(c)

		expected := testutils.ToJSON(map[string]any{
			"data": []presenters.ElapsedTimeResponse{
				presenters.ToElapsedTimeResponse(&etStep),
			},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid step", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.ElapsedTime, error) {
				return nil, apperrors.ErrInvalidValue
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times?step=Invalid",
			"", nil, nil)
		handler.GetElapsedTimes(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "Invalid analysis step.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error - FindAll", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindAllFunc: func(ctx context.Context) ([]models.ElapsedTime, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times", "", nil, nil)
		handler.GetElapsedTimes(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error - FindByStep", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.ElapsedTime, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times?step=Unicycler",
			"", nil, nil)
		handler.GetElapsedTimes(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
