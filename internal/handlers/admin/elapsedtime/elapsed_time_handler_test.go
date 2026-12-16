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
	"github.com/gin-gonic/gin"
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

	t.Run("Success", func(t *testing.T) {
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

	t.Run("Error", func(t *testing.T) {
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
}

func TestGetElapsedTimesByStep(t *testing.T) {
	testutils.SetupTestContext()

	analysisID := uuid.New()
	et := models.ElapsedTime{
		ID:         uuid.New(),
		Step:       models.StepUnicycler,
		Duration:   150,
		AnalysisID: &analysisID,
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.ElapsedTime, error) {
				assert.Equal(t, models.StepUnicycler, step)
				return []models.ElapsedTime{et}, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/step?step=Unicycler",
			"", nil, nil)
		handler.GetElapsedTimesByStep(c)

		expected := testutils.ToJSON(map[string]any{
			"data": []presenters.ElapsedTimeResponse{
				presenters.ToElapsedTimeResponse(&et),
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
			http.MethodGet, "/api/admin/elapsed-times/step?step=Invalid",
			"", nil, nil)
		handler.GetElapsedTimesByStep(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "Invalid analysis step.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.ElapsedTime, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/step?step=Unicycler",
			"", nil, nil)
		handler.GetElapsedTimesByStep(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestGetElapsedTimesByAnalysisID(t *testing.T) {
	testutils.SetupTestContext()

	analysisID := uuid.New()
	et := models.ElapsedTime{
		ID:         uuid.New(),
		Step:       models.StepBakta,
		Duration:   90,
		AnalysisID: &analysisID,
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) ([]models.ElapsedTime, error) {
				assert.Equal(t, analysisID, id)
				return []models.ElapsedTime{et}, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/analysis/"+analysisID.String(),
			"", nil, gin.Params{{Key: "analysisId", Value: analysisID.String()}})
		handler.GetElapsedTimesByAnalysisID(c)

		expected := testutils.ToJSON(map[string]any{
			"data": []presenters.ElapsedTimeResponse{
				presenters.ToElapsedTimeResponse(&et),
			},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid ID", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/analysis/123",
			"", nil, gin.Params{{Key: "analysisId", Value: "123"}})
		handler.GetElapsedTimesByAnalysisID(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) ([]models.ElapsedTime, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/analysis/"+analysisID.String(),
			"", nil, gin.Params{{Key: "analysisId", Value: analysisID.String()}})
		handler.GetElapsedTimesByAnalysisID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestGetElapsedTimeByID(t *testing.T) {
	testutils.SetupTestContext()

	id := uuid.New()
	et := models.ElapsedTime{
		ID:       id,
		Step:     models.StepCheckM2,
		Duration: 35,
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				assert.Equal(t, id, targetID)
				return &et, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]any{
			"data": presenters.ToElapsedTimeResponse(&et),
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid ID", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/123",
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: "123"}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Not Found", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "Elapsed time record not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestGetTotalElapsedTimeByAnalysisID(t *testing.T) {
	testutils.SetupTestContext()

	analysisID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetTotalByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) (int64, error) {
				assert.Equal(t, analysisID, id)
				return 310, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/elapsed-times/analysis/"+analysisID.String()+"/total",
			"", nil, gin.Params{{Key: "analysisId", Value: analysisID.String()}})
		handler.GetTotalElapsedTimeByAnalysisID(c)

		expected := testutils.ToJSON(map[string]any{
			"data": presenters.ToTotalElapsedTimeResponse(analysisID, 310),
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid ID", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/analysis/123/total",
			"", nil, gin.Params{{Key: "analysisId", Value: "123"}})
		handler.GetTotalElapsedTimeByAnalysisID(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetTotalByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) (int64, error) {
				return 0, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/elapsed-times/analysis/"+analysisID.String()+"/total",
			"", nil, gin.Params{{Key: "analysisId", Value: analysisID.String()}})
		handler.GetTotalElapsedTimeByAnalysisID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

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

func TestDeleteElapsedTime(t *testing.T) {
	testutils.SetupTestContext()

	id := uuid.New()

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			DeleteFunc: func(ctx context.Context, targetID uuid.UUID) error {
				assert.Equal(t, id, targetID)
				return nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodDelete, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.DeleteElapsedTime(c)

		expected := testutils.ToJSON(map[string]any{
			"message": "Elapsed time record deleted successfully.",
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid ID", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodDelete, "/api/admin/elapsed-times/123",
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: "123"}})
		handler.DeleteElapsedTime(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Not Found", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			DeleteFunc: func(ctx context.Context, targetID uuid.UUID) error {
				return apperrors.ErrNotFound
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodDelete, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.DeleteElapsedTime(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "Elapsed time record not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			DeleteFunc: func(ctx context.Context, targetID uuid.UUID) error {
				return apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodDelete, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.DeleteElapsedTime(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
