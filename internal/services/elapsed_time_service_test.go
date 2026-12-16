package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestElapsedTimeFindAll(t *testing.T) {
	analysisID := uuid.New()
	et := models.ElapsedTime{
		ID:         uuid.New(),
		Step:       models.StepFastQC,
		Duration:   42,
		AnalysisID: &analysisID,
	}

	t.Run("Success", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimesFunc: func(ctx context.Context) ([]models.ElapsedTime, error) {
				return []models.ElapsedTime{et}, nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		result, err := service.FindAll(context.Background())

		assert.NoError(t, err)
		assert.Equal(t, []models.ElapsedTime{et}, result)
	})

	t.Run("Error", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimesFunc: func(ctx context.Context) ([]models.ElapsedTime, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.FindAll(context.Background())

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestElapsedTimeFindByStep(t *testing.T) {
	analysisID := uuid.New()
	et := models.ElapsedTime{
		ID:         uuid.New(),
		Step:       models.StepUnicycler,
		Duration:   120,
		AnalysisID: &analysisID,
	}

	t.Run("Success", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimesByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.ElapsedTime, error) {
				assert.Equal(t, models.StepUnicycler, step)
				return []models.ElapsedTime{et}, nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		result, err := service.FindByStep(context.Background(), models.StepUnicycler)

		assert.NoError(t, err)
		assert.Equal(t, []models.ElapsedTime{et}, result)
	})

	t.Run("Error - Invalid step", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.FindByStep(context.Background(), models.AnalysisStep("Invalid"))

		assert.ErrorIs(t, err, apperrors.ErrInvalidValue)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimesByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.ElapsedTime, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.FindByStep(context.Background(), models.StepUnicycler)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestElapsedTimeFindByAnalysisID(t *testing.T) {
	analysisID := uuid.New()
	et := models.ElapsedTime{
		ID:         uuid.New(),
		Step:       models.StepBakta,
		Duration:   95,
		AnalysisID: &analysisID,
	}

	t.Run("Success", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimesByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) ([]models.ElapsedTime, error) {
				assert.Equal(t, analysisID, id)
				return []models.ElapsedTime{et}, nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		result, err := service.FindByAnalysisID(context.Background(), analysisID)

		assert.NoError(t, err)
		assert.Equal(t, []models.ElapsedTime{et}, result)
	})

	t.Run("Error", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimesByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) ([]models.ElapsedTime, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.FindByAnalysisID(context.Background(), analysisID)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestElapsedTimeFindByID(t *testing.T) {
	id := uuid.New()
	et := models.ElapsedTime{
		ID:       id,
		Step:     models.StepCheckM2,
		Duration: 30,
	}

	t.Run("Success", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				assert.Equal(t, id, targetID)
				return &et, nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		result, err := service.FindByID(context.Background(), id)

		assert.NoError(t, err)
		assert.Equal(t, &et, result)
	})

	t.Run("Error - Not found", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.FindByID(context.Background(), uuid.New())

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.FindByID(context.Background(), id)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestElapsedTimeGetTotalByAnalysisID(t *testing.T) {
	analysisID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetTotalElapsedTimeByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) (int64, error) {
				assert.Equal(t, analysisID, id)
				return 250, nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		total, err := service.GetTotalByAnalysisID(context.Background(), analysisID)

		assert.NoError(t, err)
		assert.Equal(t, int64(250), total)
	})

	t.Run("Error", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetTotalElapsedTimeByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) (int64, error) {
				return 0, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		total, err := service.GetTotalByAnalysisID(context.Background(), analysisID)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Zero(t, total)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestElapsedTimeGetStatsByStep(t *testing.T) {
	stat := models.StepElapsedTime{
		Step:            models.StepKraken2,
		TotalRuns:       3,
		AverageDuration: 40,
		MinDuration:     20,
		MaxDuration:     60,
		P50Duration:     40,
		P95Duration:     58,
		P99Duration:     59.6,
	}

	t.Run("Success - All steps", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeStatsByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.StepElapsedTime, error) {
				assert.Empty(t, step)
				return []models.StepElapsedTime{stat}, nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		result, err := service.GetStatsByStep(context.Background(), "")

		assert.NoError(t, err)
		assert.Equal(t, []models.StepElapsedTime{stat}, result)
	})

	t.Run("Success - Specific step", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeStatsByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.StepElapsedTime, error) {
				assert.Equal(t, models.StepKraken2, step)
				return []models.StepElapsedTime{stat}, nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		result, err := service.GetStatsByStep(context.Background(), models.StepKraken2)

		assert.NoError(t, err)
		assert.Equal(t, []models.StepElapsedTime{stat}, result)
	})

	t.Run("Error - Invalid step", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.GetStatsByStep(context.Background(), models.AnalysisStep("Unknown"))

		assert.ErrorIs(t, err, apperrors.ErrInvalidValue)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeStatsByStepFunc: func(
				ctx context.Context, step models.AnalysisStep,
			) ([]models.StepElapsedTime, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		result, err := service.GetStatsByStep(context.Background(), models.StepKraken2)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestElapsedTimeDelete(t *testing.T) {
	id := uuid.New()

	t.Run("Success", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return &models.ElapsedTime{ID: id}, nil
			},
			DeleteElapsedTimeFunc: func(
				ctx context.Context, elapsedTime *models.ElapsedTime,
			) error {
				assert.Equal(t, id, elapsedTime.ID)
				return nil
			},
		}
		service := services.NewElapsedTimeService(repo, nil)

		err := service.Delete(context.Background(), id)

		assert.NoError(t, err)
	})

	t.Run("Error - Not found on get", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		err := service.Delete(context.Background(), id)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal on get", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		err := service.Delete(context.Background(), id)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Not found on delete", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return &models.ElapsedTime{ID: id}, nil
			},
			DeleteElapsedTimeFunc: func(
				ctx context.Context, elapsedTime *models.ElapsedTime,
			) error {
				return apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		err := service.Delete(context.Background(), id)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal on delete", func(t *testing.T) {
		repo := &mocks.MockElapsedTimeRepository{
			GetElapsedTimeByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return &models.ElapsedTime{ID: id}, nil
			},
			DeleteElapsedTimeFunc: func(
				ctx context.Context, elapsedTime *models.ElapsedTime,
			) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewElapsedTimeService(repo, mockLogger)

		err := service.Delete(context.Background(), id)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}
