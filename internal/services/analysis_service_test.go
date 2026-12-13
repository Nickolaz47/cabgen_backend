package services_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestAnalysisFindAll(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()

	t.Run("Success", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysesFunc: func(ctx context.Context, userID uuid.UUID, filter dtos.AnalysisFilter, limit, offset int) ([]models.Analysis, int64, error) {
				assert.Equal(t, services.ListPageLimit, limit)
				assert.Equal(t, 50, offset)
				return []models.Analysis{mock}, 120, nil
			},
		}

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, nil, t.TempDir())
		result, pages, err := svc.FindAll(ctx, uuid.Nil, dtos.AnalysisFilter{}, 50, "en")

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, mock.ToResponse("en"), result[0])
		assert.Equal(t, 2, pages)
	})

	t.Run("Error", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysesFunc: func(ctx context.Context, userID uuid.UUID, filter dtos.AnalysisFilter, limit, offset int) ([]models.Analysis, int64, error) {
				return nil, 0, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, _, err := svc.FindAll(ctx, uuid.Nil, dtos.AnalysisFilter{}, 0, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAnalysisFindManyByIDs(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()

	t.Run("Success", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysesByIDsFunc: func(ctx context.Context,
				analysisIDs []uuid.UUID, userID uuid.UUID) (
				[]models.Analysis, error) {
				return []models.Analysis{mock}, nil
			},
		}

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, nil, t.TempDir())
		result, err := svc.FindManyByIDs(ctx, []uuid.UUID{mock.ID},
			mock.User.ID, "en")

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, mock.ToResponse("en"), result[0])
	})

	t.Run("Success - Empty Analysis IDs", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, nil, t.TempDir())
		result, err := svc.FindManyByIDs(ctx, []uuid.UUID{},
			mock.User.ID, "en")

		assert.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("Error - Exceeded Limit", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}

		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, err := svc.FindManyByIDs(ctx, make([]uuid.UUID,
			models.AnalysesByBatch+1), mock.User.ID, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrExceededDownloadLimit)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysesByIDsFunc: func(ctx context.Context,
				analysisIDs []uuid.UUID, userID uuid.UUID) (
				[]models.Analysis, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, err := svc.FindManyByIDs(ctx, []uuid.UUID{mock.ID},
			mock.User.ID, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAnalysisFindByID(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()

	t.Run("Success", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
		}

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, nil, t.TempDir())
		result, err := svc.FindByID(ctx, mock.ID, mock.UserID, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)

		expected := mock.ToResponse("en")
		assert.Equal(t, expected, *result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, err := svc.FindByID(ctx, mock.ID, mock.UserID, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())

		var loggedAnalysisID string
		for _, entry := range logs.All() {
			for _, field := range entry.Context {
				if field.Key == "analysis_id" {
					loggedAnalysisID = field.String
				}
			}
		}
		assert.Equal(t, mock.ID.String(), loggedAnalysisID)
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, err := svc.FindByID(ctx, mock.ID, uuid.New(), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrUnauthorized)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return nil, apperrors.ErrInternal
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, err := svc.FindByID(ctx, mock.ID, mock.UserID, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAnalysisCreate(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()
	input := testmodels.NewAnalysisCreateDTO(mock)

	t.Run("Success", func(t *testing.T) {
		createOrder, enqueueOrder := 0, 0
		analysisRepo := &mocks.MockAnalysisRepository{
			CreateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				createOrder = enqueueOrder + 1
				return nil
			},
		}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &mock.User, nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueueOrder = createOrder + 1
				return &asynq.TaskInfo{ID: "mock-task-id"}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		expected := models.AnalysisResponse{
			Type:     input.Type,
			Status:   models.AnalysisStatusPending,
			Sample:   mock.Sample.OriginCode,
			SampleID: mock.Sample.ID,
			User:     mock.User.Username,
			UserID:   mock.User.ID,
		}

		assert.NoError(t, err)
		assert.NotNil(t, result)
		expected.ID = result.ID
		assert.Equal(t, expected, *result)
		assert.NotEqual(t, uuid.Nil, result.ID,
			"analysis ID must be pre-generated, not from the DB write")
		assert.Less(t, enqueueOrder, createOrder,
			"task must be enqueued before the analysis is created")
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Persists TaskID", func(t *testing.T) {
		var capturedAnalysis *models.Analysis
		analysisRepo := &mocks.MockAnalysisRepository{
			CreateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				capturedAnalysis = analysis
				return nil
			},
		}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &mock.User, nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.NotNil(t, capturedAnalysis)
		assert.NotNil(t, capturedAnalysis.TaskID,
			"TaskID must be set in the same write as the analysis insert")
		assert.Equal(t, "mock-task-id", *capturedAnalysis.TaskID)
		assert.NotEqual(t, uuid.Nil, capturedAnalysis.ID)
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		created := false
		analysisRepo := &mocks.MockAnalysisRepository{
			CreateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				created = true
				return nil
			},
		}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &mock.User, nil
			},
		}

		failingEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis timeout")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, failingEnqueuer, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.False(t, created,
			"analysis must not be created when enqueue fails")
		assert.False(t, failingEnqueuer.DeleteCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sample Not Found", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrSampleNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sample Database", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - No Files At All", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &models.Sample{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())

		result, err := svc.Create(ctx, dtos.AnalysisCreateDTO{
			Type:     models.AnalysisTypeComplete,
			SampleID: input.SampleID,
			UserID:   input.UserID,
		}, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrMissingFiles)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sample Missing Fastq1 in FASTQC analysis",
		func(t *testing.T) {
			analysisRepo := &mocks.MockAnalysisRepository{}
			sampleRepo := &mocks.MockSampleRepository{
				GetSampleByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Sample, error) {
					fasta := "assembly.fasta"
					sample := &models.Sample{Fasta: &fasta}
					return sample, nil
				},
			}

			mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

			svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())

			errorInput := dtos.AnalysisCreateDTO{
				Type:     models.AnalysisTypeFastQC,
				SampleID: input.SampleID,
				UserID:   input.UserID,
			}
			result, err := svc.Create(ctx, errorInput, "en")

			assert.Error(t, err)
			assert.ErrorIs(t, err, apperrors.ErrMissingFastq1)
			assert.Nil(t, result)
			assert.Equal(t, 1, logs.Len())
		})

	t.Run("Error - Sample Missing Fastq2 in FASTQC analysis",
		func(t *testing.T) {
			analysisRepo := &mocks.MockAnalysisRepository{}
			sampleRepo := &mocks.MockSampleRepository{
				GetSampleByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Sample, error) {
					fastq1 := "reads1.fastq"
					fasta := "assembly.fasta"
					sample := &models.Sample{Fastq1: &fastq1, Fasta: &fasta}
					return sample, nil
				},
			}

			mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

			svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())

			errorInput := dtos.AnalysisCreateDTO{
				Type:     models.AnalysisTypeFastQC,
				SampleID: input.SampleID,
				UserID:   input.UserID,
			}
			result, err := svc.Create(ctx, errorInput, "en")

			assert.Error(t, err)
			assert.ErrorIs(t, err, apperrors.ErrMissingFastq2)
			assert.Nil(t, result)
			assert.Equal(t, 1, logs.Len())
		})

	t.Run("Error - Complete With Only Fasta",
		func(t *testing.T) {
			analysisRepo := &mocks.MockAnalysisRepository{}
			sampleRepo := &mocks.MockSampleRepository{
				GetSampleByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Sample, error) {
					fasta := "assembly.fasta"
					sample := &models.Sample{
						ID:         mock.Sample.ID,
						OriginCode: mock.Sample.OriginCode,
						Fasta:      &fasta,
					}
					return sample, nil
				},
			}

			mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

			svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())

			result, err := svc.Create(ctx, input, "en")

			assert.Error(t, err)
			assert.ErrorIs(t, err, apperrors.ErrMissingFastq1)
			assert.Nil(t, result)
			assert.Equal(t, 1, logs.Len())
		})

	t.Run("Error - Complete Missing Fastq1", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &models.Sample{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())

		result, err := svc.Create(ctx, dtos.AnalysisCreateDTO{
			Type:     models.AnalysisTypeComplete,
			SampleID: input.SampleID,
			UserID:   input.UserID,
		}, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrMissingFiles)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Complete Missing Fastq2", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				fastq1 := "reads1.fastq"
				return &models.Sample{Fastq1: &fastq1}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())

		result, err := svc.Create(ctx, dtos.AnalysisCreateDTO{
			Type:     models.AnalysisTypeComplete,
			SampleID: input.SampleID,
			UserID:   input.UserID,
		}, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrMissingFastq2)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Genome With Only Fasta", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				fasta := "assembly.fasta"
				return &models.Sample{
					ID:         mock.Sample.ID,
					OriginCode: mock.Sample.OriginCode,
					Fasta:      &fasta,
				}, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &mock.User, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		enqueuer := &mocks.MockTaskQueue{}
		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, enqueuer, mockLogger, t.TempDir())

		result, err := svc.Create(ctx, dtos.AnalysisCreateDTO{
			Type:     models.AnalysisTypeGenome,
			SampleID: input.SampleID,
			UserID:   input.UserID,
		}, "en")

		expected := models.AnalysisResponse{
			Type:     models.AnalysisTypeGenome,
			Status:   models.AnalysisStatusPending,
			Sample:   mock.Sample.OriginCode,
			SampleID: mock.Sample.ID,
			User:     mock.User.Username,
			UserID:   mock.User.ID,
		}

		assert.NoError(t, err)
		assert.NotNil(t, result)
		expected.ID = result.ID
		assert.Equal(t, expected, *result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Genome With No Files", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &models.Sample{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, nil, nil, mockLogger, t.TempDir())

		result, err := svc.Create(ctx, dtos.AnalysisCreateDTO{
			Type:     models.AnalysisTypeGenome,
			SampleID: input.SampleID,
			UserID:   input.UserID,
		}, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrMissingFiles)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, nil, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - User Database", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, nil, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			CreateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return errors.New("database error")
			},
		}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &mock.User, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		taskQueue := &mocks.MockTaskQueue{}

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, taskQueue, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, taskQueue.DeleteCalled)
		assert.Equal(t, tasks.QueueAnalysis, taskQueue.DeleteQueue)
		assert.Equal(t, "mock-task-id", taskQueue.DeleteWith)
	})

	t.Run("Error - Sample Analysis Limit", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			CountAnalysesBySampleFunc: func(ctx context.Context,
				sampleID uuid.UUID) (int64, error) {
				return apperrors.MaxAnalysesPerSample, nil
			},
		}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &mock.User, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, nil, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.ErrorIs(t, err, apperrors.ErrAnalysisSampleLimit)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Count DB Internal", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			CountAnalysesBySampleFunc: func(ctx context.Context,
				sampleID uuid.UUID) (int64, error) {
				return 0, errors.New("database error")
			},
		}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock.Sample, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &mock.User, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo, userRepo, nil, mockLogger, t.TempDir())
		result, err := svc.Create(ctx, input, "en")

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAnalysisCreateBatch(t *testing.T) {
	ctx := context.Background()

	firstSample := testmodels.CreateMockSample()
	secondSample := testmodels.CreateMockSample()
	user := testmodels.NewLoginUser()

	sampleByID := map[uuid.UUID]*models.Sample{
		firstSample.ID:  &firstSample,
		secondSample.ID: &secondSample,
	}

	newSampleRepo := func() *mocks.MockSampleRepository {
		return &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(_ context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return sampleByID[ID], nil
			},
		}
	}
	newUserRepo := func() *mocks.MockUserRepository {
		return &mocks.MockUserRepository{
			GetUserByIDFunc: func(_ context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
		}
	}

	newInput := func(sampleIDs ...uuid.UUID) dtos.AnalysisCreateBatchDTO {
		return dtos.AnalysisCreateBatchDTO{
			Type:      models.AnalysisTypeComplete,
			UserID:    user.ID,
			SampleIDs: sampleIDs,
		}
	}

	t.Run("Success", func(t *testing.T) {
		var batchCreated []models.Analysis
		analysisRepo := &mocks.MockAnalysisRepository{
			CountAnalysesBySampleFunc: func(_ context.Context,
				_ uuid.UUID) (int64, error) {
				return 0, nil
			},
			CreateBatchAnalysesFunc: func(_ context.Context,
				analyses []models.Analysis) error {
				captured := make([]models.Analysis, len(analyses))
				copy(captured, analyses)
				batchCreated = captured
				return nil
			},
		}
		enqueueCalls := 0
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, _ *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueueCalls++
				return &asynq.TaskInfo{
					ID:    fmt.Sprintf("task-%d", enqueueCalls),
					Queue: tasks.QueueAnalysis,
				}, nil
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisService(analysisRepo, newSampleRepo(),
			newUserRepo(), enqueuer, mockLogger, t.TempDir())
		result, err := svc.CreateBatch(ctx, newInput(firstSample.ID,
			secondSample.ID), "en")

		assert.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Len(t, batchCreated, 2)
		assert.Equal(t, 2, enqueuer.EnqueueCount)

		for i, analysis := range batchCreated {
			assert.NotEqual(t, uuid.Nil, analysis.ID)
			assert.Equal(t, models.AnalysisStatusPending, analysis.Status)
			assert.NotNil(t, analysis.TaskID)
			assert.Equal(t, "task-"+strconv.Itoa(i+1), *analysis.TaskID)
			assert.Zero(t, analysis.Sample,
				"sample association must not be upserted")
			assert.Zero(t, analysis.User,
				"user association must not be upserted")
		}

		for i, response := range result {
			expectedSample := []*models.Sample{&firstSample, &secondSample}[i]
			assert.Equal(t, expectedSample.OriginCode, response.Sample)
			assert.Equal(t, expectedSample.ID, response.SampleID)
			assert.Equal(t, user.Username, response.User)
			assert.Equal(t, user.ID, response.UserID)
		}
	})

	t.Run("Error - Batch Too Large", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, newSampleRepo(),
			newUserRepo(), enqueuer, mockLogger, t.TempDir())

		sampleIDs := make([]uuid.UUID, models.MaxAnalysesCreateBatch+1)
		for i := range sampleIDs {
			sampleIDs[i] = uuid.New()
		}
		result, err := svc.CreateBatch(ctx, newInput(sampleIDs...), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrExceededAnalysisBatch)
		assert.Empty(t, result)
		assert.False(t, enqueuer.EnqueueCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Duplicate Sample IDs", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, newSampleRepo(),
			newUserRepo(), enqueuer, mockLogger, t.TempDir())
		result, err := svc.CreateBatch(ctx,
			newInput(firstSample.ID, firstSample.ID), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrDuplicateSample)
		var batchErr *apperrors.AnalysisBatchSampleError
		assert.ErrorAs(t, err, &batchErr)
		assert.Equal(t, firstSample.ID, batchErr.SampleID)
		assert.Empty(t, result)
		assert.False(t, enqueuer.EnqueueCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sample Not Found", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo,
			newUserRepo(), enqueuer, mockLogger, t.TempDir())
		result, err := svc.CreateBatch(ctx, newInput(firstSample.ID), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrSampleNotFound)
		assert.Empty(t, result)
		assert.False(t, enqueuer.EnqueueCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Missing Files", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{}
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Sample, error) {
				sample := firstSample
				sample.Fastq1 = nil
				sample.Fastq2 = nil
				sample.Fasta = nil
				return &sample, nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, sampleRepo,
			newUserRepo(), enqueuer, mockLogger, t.TempDir())
		result, err := svc.CreateBatch(ctx, newInput(firstSample.ID), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrMissingFiles)
		var batchErr *apperrors.AnalysisBatchSampleError
		assert.ErrorAs(t, err, &batchErr)
		assert.Equal(t, firstSample.ID, batchErr.SampleID)
		assert.Equal(t, firstSample.OriginCode, batchErr.SampleName)
		assert.Empty(t, result)
		assert.False(t, enqueuer.EnqueueCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sample Limit", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			CountAnalysesBySampleFunc: func(_ context.Context,
				_ uuid.UUID) (int64, error) {
				return apperrors.MaxAnalysesPerSample, nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, newSampleRepo(),
			newUserRepo(), enqueuer, mockLogger, t.TempDir())
		result, err := svc.CreateBatch(ctx, newInput(firstSample.ID), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrAnalysisSampleLimit)
		var batchErr *apperrors.AnalysisBatchSampleError
		assert.ErrorAs(t, err, &batchErr)
		assert.Equal(t, firstSample.ID, batchErr.SampleID)
		assert.Equal(t, firstSample.OriginCode, batchErr.SampleName)
		assert.Empty(t, result)
		assert.False(t, enqueuer.EnqueueCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		batchCreated := false
		analysisRepo := &mocks.MockAnalysisRepository{
			CountAnalysesBySampleFunc: func(_ context.Context,
				_ uuid.UUID) (int64, error) {
				return 0, nil
			},
			CreateBatchAnalysesFunc: func(_ context.Context,
				_ []models.Analysis) error {
				batchCreated = true
				return nil
			},
		}
		enqueueCalls := 0
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, _ *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueueCalls++
				if enqueueCalls == 2 {
					return nil, errors.New("redis timeout")
				}
				return &asynq.TaskInfo{
					ID:    fmt.Sprintf("task-%d", enqueueCalls),
					Queue: tasks.QueueAnalysis,
				}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, newSampleRepo(),
			newUserRepo(), enqueuer, mockLogger, t.TempDir())
		result, err := svc.CreateBatch(ctx, newInput(firstSample.ID,
			secondSample.ID), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.False(t, batchCreated)
		assert.True(t, enqueuer.DeleteCalled)
		assert.Equal(t, 1, enqueuer.DeleteCallCount)
		assert.Equal(t, tasks.QueueAnalysis, enqueuer.DeleteQueue)
		assert.GreaterOrEqual(t, logs.Len(), 1)
	})

	t.Run("Error - Create Batch Fail", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			CountAnalysesBySampleFunc: func(_ context.Context,
				_ uuid.UUID) (int64, error) {
				return 0, nil
			},
			CreateBatchAnalysesFunc: func(_ context.Context,
				_ []models.Analysis) error {
				return errors.New("database error")
			},
		}
		enqueueCalls := 0
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, _ *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueueCalls++
				return &asynq.TaskInfo{
					ID:    fmt.Sprintf("task-%d", enqueueCalls),
					Queue: tasks.QueueAnalysis,
				}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zapcore.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, newSampleRepo(),
			newUserRepo(), enqueuer, mockLogger, t.TempDir())
		result, err := svc.CreateBatch(ctx, newInput(firstSample.ID,
			secondSample.ID), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.True(t, enqueuer.DeleteCalled)
		assert.Equal(t, 2, enqueuer.DeleteCallCount)
		assert.Equal(t, tasks.QueueAnalysis, enqueuer.DeleteQueue)
		assert.GreaterOrEqual(t, logs.Len(), 1)
	})
}

func TestAnalysisUpdate(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()

	statusPending := models.AnalysisStatusPending
	updateInputPending := dtos.AdminAnalysisUpdateInput{
		Status: &statusPending,
	}

	statusFailed := models.AnalysisStatusFailed
	updateInputFailed := dtos.AdminAnalysisUpdateInput{
		Status: &statusFailed,
	}

	statusRunning := models.AnalysisStatusRunning
	updateInputRunning := dtos.AdminAnalysisUpdateInput{
		Status: &statusRunning,
	}

	t.Run("Success - PENDING Enqueues Process Task", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mock.ID, updateInputPending, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, models.AnalysisStatusPending, result.Status)
		assert.Nil(t, result.Metrics)
		assert.Nil(t, result.ErrorMessage)
		assert.Nil(t, result.StartedAt)
		assert.Nil(t, result.FinishedAt)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - PENDING Persists TaskID", func(t *testing.T) {
		mockCopy := testmodels.CreateMockAnalysis()
		var capturedAnalysis *models.Analysis
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				capturedAnalysis = analysis
				return nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mockCopy.ID, updateInputPending, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.NotNil(t, capturedAnalysis)
		assert.NotNil(t, capturedAnalysis.TaskID)
		assert.Equal(t, "mock-task-id", *capturedAnalysis.TaskID)
	})

	t.Run("Success - Failed Enqueues Email Task", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)
		svc := services.NewAnalysisService(analysisRepo, nil, nil, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mock.ID, updateInputFailed, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, models.AnalysisStatusFailed, result.Status)
		assert.NotNil(t, result.FinishedAt)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Failed With TaskID Cancels Task", func(t *testing.T) {
		taskID := "asynq:task-abc"
		mockWithTaskID := mock
		mockWithTaskID.TaskID = &taskID

		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mockWithTaskID, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mockWithTaskID.ID, updateInputFailed, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.True(t, enqueuer.CancelCalled)
		assert.Equal(t, "asynq:task-abc", enqueuer.CancelWith)
		assert.Equal(t, 1, enqueuer.CancelCount)
	})

	t.Run("Success - Failed With TaskID Cancel Error Still Succeeds", func(t *testing.T) {
		taskID := "asynq:task-xyz"
		mockWithTaskID := mock
		mockWithTaskID.TaskID = &taskID

		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mockWithTaskID, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{
			CancelProcessingFunc: func(id string) error {
				return errors.New("task not found")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mockWithTaskID.ID, updateInputFailed, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.True(t, enqueuer.CancelCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Failed Without TaskID Skips Cancel", func(t *testing.T) {
		mockNoTaskID := mock
		mockNoTaskID.TaskID = nil

		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mockNoTaskID, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, enqueuer, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mockNoTaskID.ID, updateInputFailed, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.False(t, enqueuer.CancelCalled)
		assert.Equal(t, 0, enqueuer.CancelCount)
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		writeCalled := false
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				writeCalled = true
				return nil
			},
		}

		failingEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis timeout")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAnalysisService(analysisRepo, nil, nil, failingEnqueuer, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mock.ID, updateInputFailed, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.False(t, writeCalled,
			"status must not be written when enqueue fails")
		assert.False(t, failingEnqueuer.DeleteCalled)
		assert.False(t, failingEnqueuer.CancelCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Invalid Transition", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
		}

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, nil, t.TempDir())
		result, err := svc.Update(ctx, mock.ID, updateInputRunning, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInvalidStatusTransition)
		assert.Nil(t, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mock.ID, updateInputPending, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal on Get", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mock.ID, updateInputPending, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal on Update", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			UpdateAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		taskQueue := &mocks.MockTaskQueue{}
		svc := services.NewAnalysisService(analysisRepo, nil, nil, taskQueue, mockLogger, t.TempDir())
		result, err := svc.Update(ctx, mock.ID, updateInputFailed, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, taskQueue.DeleteCalled)
		assert.Equal(t, tasks.QueueEmail, taskQueue.DeleteQueue)
		assert.Equal(t, "mock-task-id", taskQueue.DeleteWith)
	})
}

func TestAnalysisDelete(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()

	t.Run("Success", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			DeleteAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, nil, t.TempDir())
		err := svc.Delete(ctx, mock.ID, mock.UserID)

		assert.NoError(t, err)
	})

	t.Run("Success - Deletes Analysis Folder", func(t *testing.T) {
		rootDir := t.TempDir()
		analysisFolder := filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(),
			"analyses", mock.ID.String())
		err := os.MkdirAll(analysisFolder, 0755)
		assert.NoError(t, err)
		_, err = os.Create(filepath.Join(analysisFolder, "result.zip"))
		assert.NoError(t, err)

		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			DeleteAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, nil, rootDir)
		err = svc.Delete(ctx, mock.ID, mock.UserID)

		assert.NoError(t, err)
		_, statErr := os.Stat(analysisFolder)
		assert.True(t, os.IsNotExist(statErr))
	})

	t.Run("Success - Folder Deletion Failure Logs Warning", func(t *testing.T) {
		rootDirFile := filepath.Join(t.TempDir(), "root.txt")
		err := os.WriteFile(rootDirFile, []byte("x"), 0644)
		assert.NoError(t, err)

		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			DeleteAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, rootDirFile)
		err = svc.Delete(ctx, mock.ID, mock.UserID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		err := svc.Delete(ctx, mock.ID, mock.UserID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		err := svc.Delete(ctx, mock.ID, uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrUnauthorized)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal on Get", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		err := svc.Delete(ctx, mock.ID, mock.UserID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Delete Running Analysis", func(t *testing.T) {
		runningMock := testmodels.CreateMockAnalysis()
		runningMock.Status = models.AnalysisStatusRunning

		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &runningMock, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		err := svc.Delete(ctx, runningMock.ID, runningMock.UserID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrDeleteRunningAnalysis)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal on Delete", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return &mock, nil
			},
			DeleteAnalysisFunc: func(ctx context.Context,
				analysis *models.Analysis) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		err := svc.Delete(ctx, mock.ID, mock.UserID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAnalysisDownloadZip(t *testing.T) {
	ctx := context.Background()

	newRepo := func(analysisReturn func() (*models.Analysis, error)) *mocks.MockAnalysisRepository {
		return &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context,
				analysisID uuid.UUID) (*models.Analysis, error) {
				return analysisReturn()
			},
		}
	}

	t.Run("Success", func(t *testing.T) {
		rootDir := t.TempDir()
		zipPath := filepath.Join(rootDir, "results.zip")
		err := os.WriteFile(zipPath, []byte("x"), 0644)
		assert.NoError(t, err)

		mock := testmodels.CreateMockAnalysis()
		mock.Status = models.AnalysisStatusDone
		mock.ResultsZipPath = &zipPath

		svc := services.NewAnalysisService(newRepo(func() (*models.Analysis,
			error) {
			return &mock, nil
		}), nil, nil, nil, zap.NewNop(), rootDir)
		gotPath, err := svc.DownloadZip(ctx, mock.ID, mock.UserID)

		assert.NoError(t, err)
		assert.Equal(t, zipPath, gotPath)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(newRepo(func() (*models.Analysis,
			error) {
			return nil, apperrors.ErrNotFound
		}), nil, nil, nil, mockLogger, t.TempDir())
		_, err := svc.DownloadZip(ctx, uuid.New(), uuid.Nil)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal on Get", func(t *testing.T) {
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(newRepo(func() (*models.Analysis,
			error) {
			return nil, errors.New("database error")
		}), nil, nil, nil, mockLogger, t.TempDir())
		_, err := svc.DownloadZip(ctx, uuid.New(), uuid.Nil)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.ResultsZipPath = nil
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisService(newRepo(func() (*models.Analysis,
			error) {
			return &mock, nil
		}), nil, nil, nil, mockLogger, t.TempDir())
		_, err := svc.DownloadZip(ctx, mock.ID, uuid.New())

		assert.ErrorIs(t, err, apperrors.ErrUnauthorized)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Analysis Not Done", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Status = models.AnalysisStatusRunning
		mock.ResultsZipPath = nil
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(newRepo(func() (*models.Analysis,
			error) {
			return &mock, nil
		}), nil, nil, nil, mockLogger, t.TempDir())
		_, err := svc.DownloadZip(ctx, mock.ID, mock.UserID)

		assert.ErrorIs(t, err, apperrors.ErrZipNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - ResultsZipPath Not Set", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Status = models.AnalysisStatusDone
		mock.ResultsZipPath = nil
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(newRepo(func() (*models.Analysis,
			error) {
			return &mock, nil
		}), nil, nil, nil, mockLogger, t.TempDir())
		_, err := svc.DownloadZip(ctx, mock.ID, mock.UserID)

		assert.ErrorIs(t, err, apperrors.ErrZipNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Zip File Missing on Disk", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Status = models.AnalysisStatusDone
		missingPath := filepath.Join(t.TempDir(), "missing.zip")
		mock.ResultsZipPath = &missingPath
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisService(newRepo(func() (*models.Analysis,
			error) {
			return &mock, nil
		}), nil, nil, nil, mockLogger, t.TempDir())
		_, err := svc.DownloadZip(ctx, mock.ID, mock.UserID)

		assert.ErrorIs(t, err, apperrors.ErrZipNotFound)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAnalysisDownloadBatchTSV(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()

	fastqcMock := testmodels.CreateMockAnalysis()
	fastqcMock.Type = models.AnalysisTypeFastQC

	analysisRepo := &mocks.MockAnalysisRepository{
		GetAnalysesByIDsFunc: func(ctx context.Context, ids []uuid.UUID,
			userID uuid.UUID) ([]models.Analysis, error) {
			return []models.Analysis{mock, fastqcMock}, nil
		},
	}

	t.Run("Success", func(t *testing.T) {
		successRepo := &mocks.MockAnalysisRepository{
			GetAnalysesByIDsFunc: func(ctx context.Context, ids []uuid.UUID,
				userID uuid.UUID) ([]models.Analysis, error) {
				return []models.Analysis{mock}, nil
			},
		}
		svc := services.NewAnalysisService(successRepo, nil, nil, nil, zap.NewNop(), t.TempDir())
		responses, err := svc.DownloadBatchTSV(ctx,
			[]uuid.UUID{mock.ID}, mock.UserID, "en")

		assert.NoError(t, err)
		assert.Len(t, responses, 1)
	})

	t.Run("Error - Exceeded Limit", func(t *testing.T) {
		ids := make([]uuid.UUID, models.AnalysesByBatch+1)
		for i := range ids {
			ids[i] = uuid.New()
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		responses, err := svc.DownloadBatchTSV(ctx, ids, mock.UserID, "en")

		assert.ErrorIs(t, err, apperrors.ErrExceededDownloadLimit)
		assert.Nil(t, responses)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Empty IDs Returns Empty List", func(t *testing.T) {
		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, zap.NewNop(), t.TempDir())
		responses, err := svc.DownloadBatchTSV(ctx, []uuid.UUID{},
			mock.UserID, "en")

		assert.NoError(t, err)
		assert.Empty(t, responses)
	})

	t.Run("Error - FASTQC in Batch", func(t *testing.T) {
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAnalysisService(analysisRepo, nil, nil, nil, mockLogger, t.TempDir())
		responses, err := svc.DownloadBatchTSV(ctx,
			[]uuid.UUID{mock.ID, fastqcMock.ID}, mock.UserID, "en")

		assert.ErrorIs(t, err, apperrors.ErrFastQCDownload)
		assert.Nil(t, responses)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		failRepo := &mocks.MockAnalysisRepository{
			GetAnalysesByIDsFunc: func(ctx context.Context, ids []uuid.UUID,
				userID uuid.UUID) ([]models.Analysis, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAnalysisService(failRepo, nil, nil, nil, mockLogger, t.TempDir())
		responses, err := svc.DownloadBatchTSV(ctx,
			[]uuid.UUID{mock.ID}, mock.UserID, "en")

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, responses)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAnalysisDownloadDashboardTSV(t *testing.T) {
	ctx := context.Background()
	mock := testmodels.CreateMockAnalysis()

	t.Run("Success", func(t *testing.T) {
		successRepo := &mocks.MockAnalysisRepository{
			GetDashboardAnalysesFunc: func(ctx context.Context) (
				[]models.Analysis, error) {
				return []models.Analysis{mock}, nil
			},
		}

		svc := services.NewAnalysisService(successRepo, nil, nil, nil, zap.NewNop(), t.TempDir())
		analyses, err := svc.DownloadDashboardTSV(ctx)

		assert.NoError(t, err)
		assert.Len(t, analyses, 1)
		assert.Equal(t, mock.ID, analyses[0].ID)
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		failRepo := &mocks.MockAnalysisRepository{
			GetDashboardAnalysesFunc: func(ctx context.Context) (
				[]models.Analysis, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAnalysisService(failRepo, nil, nil, nil, mockLogger, t.TempDir())
		analyses, err := svc.DownloadDashboardTSV(ctx)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, analyses)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - No Dashboard Data", func(t *testing.T) {
		emptyRepo := &mocks.MockAnalysisRepository{
			GetDashboardAnalysesFunc: func(ctx context.Context) (
				[]models.Analysis, error) {
				return []models.Analysis{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAnalysisService(emptyRepo, nil, nil, nil, mockLogger, t.TempDir())
		analyses, err := svc.DownloadDashboardTSV(ctx)

		assert.ErrorIs(t, err, apperrors.ErrNoDashboardData)
		assert.Nil(t, analyses)
		assert.Equal(t, 1, logs.Len())
	})
}
