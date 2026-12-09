package services_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"errors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestPrepareSampleFolder(t *testing.T) {
	mock := testmodels.CreateMockSample()
	rootDir := t.TempDir()

	expected := filepath.Join(rootDir, "uploads", "users",
		mock.UserID.String(), "samples", mock.ID.String())

	sampleRepo := &mocks.MockSampleRepository{}
	svc := services.NewSampleService(sampleRepo, nil, nil, nil,
		nil, nil, nil, nil, nil, rootDir, nil)
	result, err := svc.PrepareSampleFolder(context.Background(), mock.UserID, mock.ID)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestSampleFindAll(t *testing.T) {
	mock := testmodels.CreateMockSample()

	t.Run("Success", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSamplesFunc: func(ctx context.Context, input string, userID uuid.UUID, limit, offset int) ([]models.Sample, int64, error) {
				assert.Equal(t, services.ListPageLimit, limit)
				assert.Equal(t, 50, offset)
				return []models.Sample{mock}, 120, nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, nil, nil, nil, t.TempDir(), nil)
		result, pages, err := svc.FindAll(context.Background(), "", uuid.Nil, 50, "en")

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, mock.ToResponse("en"), result[0])
		assert.Equal(t, 2, pages)
	})

	t.Run("Error", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSamplesFunc: func(ctx context.Context, input string, userID uuid.UUID, limit, offset int) ([]models.Sample, int64, error) {
				return nil, 0, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil,
			nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, _, err := svc.FindAll(context.Background(), "", uuid.Nil, 0, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSampleFindByID(t *testing.T) {
	mock := testmodels.CreateMockSample()

	t.Run("Success", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), nil)
		result, err := svc.FindByID(context.Background(), mock.ID, uuid.Nil,
			"en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		expected := mock.ToResponse("en")
		assert.Equal(t, expected, *result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		unknownID := uuid.New()
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil,
			nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.FindByID(context.Background(), unknownID,
			uuid.Nil, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())

		var loggedSampleID string
		for _, entry := range logs.All() {
			for _, field := range entry.Context {
				if field.Key == "sample_id" {
					loggedSampleID = field.String
				}
			}
		}
		assert.Equal(t, unknownID.String(), loggedSampleID)
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.FindByID(context.Background(), mock.ID,
			uuid.New(), "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrUnauthorized)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.FindByID(context.Background(), uuid.New(),
			uuid.Nil, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSampleCreate(t *testing.T) {
	mock := testmodels.CreateMockSample()
	input := testmodels.NewSampleCreateDTO(mock)

	happyRepos := func() (
		*mocks.MockCountryRepository,
		*mocks.MockUserRepository,
		*mocks.MockOriginRepository,
		*mocks.MockSampleSourceRepository,
		*mocks.MockMicroorganismRepository,
		*mocks.MockSequencerRepository,
		*mocks.MockLaboratoryRepository,
		*mocks.MockHealthServiceRepository,
	) {
		return &mocks.MockCountryRepository{
				GetCountryByCodeFunc: func(ctx context.Context,
					code string) (*models.Country, error) {
					c := mock.Country
					return &c, nil
				},
			},
			&mocks.MockUserRepository{
				GetUserByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.User, error) {
					u := mock.User
					return &u, nil
				},
			},
			&mocks.MockOriginRepository{
				GetOriginByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Origin, error) {
					o := mock.Origin
					return &o, nil
				},
			},
			&mocks.MockSampleSourceRepository{
				GetSampleSourceByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.SampleSource, error) {
					ss := mock.SampleSource
					return &ss, nil
				},
			},
			&mocks.MockMicroorganismRepository{
				GetMicroorganismByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Microorganism, error) {
					m := mock.Microorganism
					return &m, nil
				},
			},
			&mocks.MockSequencerRepository{
				GetSequencerByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Sequencer, error) {
					s := mock.Sequencer
					return &s, nil
				},
			},
			&mocks.MockLaboratoryRepository{
				GetLaboratoryByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Laboratory, error) {
					l := mock.Laboratory
					return &l, nil
				},
			},
			&mocks.MockHealthServiceRepository{
				GetHealthServiceByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.HealthService, error) {
					hs := mock.HealthService
					return &hs, nil
				},
			}
	}

	t.Run("Success", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			CreateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}
		countryRepo, userRepo, originRepo, ssRepo, microRepo, seqRepo,
			labRepo, hsRepo := happyRepos()

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, hsRepo,
			t.TempDir(), nil)
		result, err := svc.Create(context.Background(), input, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, mock.OriginCode, result.OriginCode)
	})

	t.Run("Error - Invalid Country Code", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				code string) (*models.Country, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, nil, nil,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInvalidCountryCode)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				code string) (*models.Country, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, nil, nil,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, _, _, _, _, _, _, _ := happyRepos()
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			nil, nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrUserNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - User Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, _, _, _, _, _, _, _ := happyRepos()
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			nil, nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Origin Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, _, _, _, _, _, _ := happyRepos()
		originRepo := &mocks.MockOriginRepository{
			GetOriginByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Origin, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrOriginNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Origin Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, _, _, _, _, _, _ := happyRepos()
		originRepo := &mocks.MockOriginRepository{
			GetOriginByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Origin, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - SampleSource Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, _, _, _, _, _ := happyRepos()
		ssRepo := &mocks.MockSampleSourceRepository{
			GetSampleSourceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.SampleSource, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrSampleSourceNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - SampleSource Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, _, _, _, _, _ := happyRepos()
		ssRepo := &mocks.MockSampleSourceRepository{
			GetSampleSourceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.SampleSource, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Microorganism Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, _, _, _, _ := happyRepos()
		microRepo := &mocks.MockMicroorganismRepository{
			GetMicroorganismByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Microorganism, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, nil, nil, nil, t.TempDir(),
			mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrMicroorganismNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Microorganism Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, _, _, _, _ := happyRepos()
		microRepo := &mocks.MockMicroorganismRepository{
			GetMicroorganismByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Microorganism, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, nil, nil, nil, t.TempDir(),
			mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sequencer Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, microRepo,
			_, _, _ := happyRepos()
		seqRepo := &mocks.MockSequencerRepository{
			GetSequencerByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sequencer, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, nil, nil, t.TempDir(),
			mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrSequencerNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sequencer Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, microRepo, _, _,
			_ := happyRepos()
		seqRepo := &mocks.MockSequencerRepository{
			GetSequencerByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sequencer, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, nil, nil, t.TempDir(),
			mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Laboratory Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, microRepo, seqRepo,
			_, _ := happyRepos()
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Laboratory, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, nil,
			t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrLaboratoryNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Laboratory Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, microRepo,
			seqRepo, _, _ := happyRepos()
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, nil, t.TempDir(),
			mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - HealthService Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, microRepo, seqRepo,
			labRepo, _ := happyRepos()
		hsRepo := &mocks.MockHealthServiceRepository{
			GetHealthServiceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.HealthService, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, hsRepo,
			t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrHealthServiceNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - HealthService Database", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{}
		countryRepo, userRepo, originRepo, ssRepo, microRepo,
			seqRepo, labRepo, _ := happyRepos()
		hsRepo := &mocks.MockHealthServiceRepository{
			GetHealthServiceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.HealthService, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, hsRepo,
			t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			CreateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return errors.New("database error")
			},
		}
		countryRepo, userRepo, originRepo, ssRepo, microRepo, seqRepo, labRepo,
			hsRepo := happyRepos()

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, hsRepo,
			t.TempDir(), mockLogger)
		result, err := svc.Create(context.Background(), input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSampleAttachFiles(t *testing.T) {
	mock := testmodels.CreateMockSample()

	fastq1 := "new_read1.fastq"
	fastq2 := "new_read2.fastq"
	fasta := "assembly.fasta"

	t.Run("Success - Fastq pair", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fastq1: &fastq1, Fastq2: &fastq2})

		assert.NoError(t, err)
	})

	t.Run("Success - Fasta only", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				s := mock
				s.Fastq1 = nil
				s.Fastq2 = nil
				return &s, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fasta: &fasta})

		assert.NoError(t, err)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), uuid.New(), uuid.Nil,
			models.SampleAttachmentInput{Fastq1: &fastq1, Fastq2: &fastq2})

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.New(),
			models.SampleAttachmentInput{Fastq1: &fastq1, Fastq2: &fastq2})

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrUnauthorized)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Missing All Files", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), nil)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{})

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrMissingFiles)
	})

	t.Run("Error - Missing Fastq2", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), nil)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fastq1: &fastq1})

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrMissingFastq2)
	})

	t.Run("Error - Missing Fastq1", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), nil)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fastq2: &fastq2})

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrMissingFastq1)
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fastq1: &fastq1, Fastq2: &fastq2})

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Fastq1 not deleted", func(t *testing.T) {
		oldFastq1 := "/nonexistent/old_read1.fastq"
		sampleWithOldFiles := mock
		sampleWithOldFiles.Fastq1 = &oldFastq1

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &sampleWithOldFiles, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fastq1: &fastq1, Fastq2: &fastq2})

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.FilterLevelExact(zapcore.WarnLevel).Len())
	})

	t.Run("Error - Fastq2 not deleted", func(t *testing.T) {
		oldFastq2 := "/nonexistent/old_read2.fastq"
		sampleWithOldFiles := mock
		sampleWithOldFiles.Fastq2 = &oldFastq2

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &sampleWithOldFiles, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fastq1: &fastq1, Fastq2: &fastq2})

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.FilterLevelExact(zapcore.WarnLevel).Len())
	})

	t.Run("Error - Fasta not deleted", func(t *testing.T) {
		oldFasta := "/nonexistent/old_assembly.fasta"
		sampleWithOldFiles := mock
		sampleWithOldFiles.Fasta = &oldFasta

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &sampleWithOldFiles, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fasta: &fasta})

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.FilterLevelExact(zapcore.WarnLevel).Len())
	})

	t.Run("Error - Duplicate Fastq1 and Fastq2", func(t *testing.T) {
		same := "reads_R2.fastq.gz"
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(context.Context, uuid.UUID) (*models.Sample, error) {
				s := mock
				return &s, nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), nil)
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{Fastq1: &same, Fastq2: &same})

		assert.ErrorIs(t, err, services.ErrDuplicateFastqFiles)
	})

	t.Run("Success - Cleanup keeps reused filename and removes old replaced file", func(t *testing.T) {
		rootDir := t.TempDir()
		ownerID := uuid.New()
		oldFQ1 := "dup_R2.fastq.gz"
		oldFQ2 := "dup_R2.fastq.gz"
		newFQ1 := "fixed_R1.fastq.gz"
		newFQ2 := "dup_R2.fastq.gz"

		sampleObj := testmodels.CreateMockSample()
		sampleObj.UserID = ownerID
		sampleObj.Fastq1 = &oldFQ1
		sampleObj.Fastq2 = &oldFQ2
		sampleObj.Fasta = nil

		sampleDir := filepath.Join(rootDir, "uploads", "users", ownerID.String(),
			"samples", sampleObj.ID.String())
		assert.NoError(t, os.MkdirAll(sampleDir, 0755))
		assert.NoError(t, os.WriteFile(filepath.Join(sampleDir, newFQ1), []byte("r1"), 0644))
		assert.NoError(t, os.WriteFile(filepath.Join(sampleDir, newFQ2), []byte("r2"), 0644))

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(context.Context, uuid.UUID) (*models.Sample, error) {
				return &sampleObj, nil
			},
			UpdateSampleFunc: func(context.Context, *models.Sample) error {
				return nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, rootDir, zap.NewNop())
		err := svc.AttachFiles(context.Background(), sampleObj.ID, ownerID,
			models.SampleAttachmentInput{Fastq1: &newFQ1, Fastq2: &newFQ2})

		assert.NoError(t, err)
		assert.FileExists(t, filepath.Join(sampleDir, newFQ1))
		assert.FileExists(t, filepath.Join(sampleDir, newFQ2))
	})
}

func TestGetSampleForUpload(t *testing.T) {
	mock := testmodels.CreateMockSample()

	t.Run("Success", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil,
			nil, nil, nil, nil, t.TempDir(), nil)
		result, err := svc.GetSampleForUpload(context.Background(), mock.ID)

		assert.NoError(t, err)
		assert.Equal(t, mock.ID, result.ID)
		assert.Equal(t, mock.UserID, result.UserID)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil,
			nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.GetSampleForUpload(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 0, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil,
			nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.GetSampleForUpload(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAttachFilesUsesSampleOwnerID(t *testing.T) {
	ownerID := uuid.New()

	mock := testmodels.CreateMockSample()
	mock.UserID = ownerID
	mock.Fastq2 = nil
	mock.Fasta = nil

	oldFastq1 := "old_read1.fastq"
	mock.Fastq1 = &oldFastq1

	newFastq1 := "new_read1.fastq"
	newFastq2 := "new_read2.fastq"

	t.Run("Deletion uses sample owner ID", func(t *testing.T) {
		rootDir := t.TempDir()

		// Create old file in owner's directory
		ownerDir := filepath.Join(rootDir, "uploads", "users",
			ownerID.String(), "samples", mock.ID.String())
		os.MkdirAll(ownerDir, 0755)
		os.WriteFile(filepath.Join(ownerDir, oldFastq1),
			[]byte("old content"), 0644)

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil,
			nil, nil, nil, nil, rootDir, mockLogger)

		// Call with uuid.Nil (admin scope) to bypass auth check
		err := svc.AttachFiles(context.Background(), mock.ID, uuid.Nil,
			models.SampleAttachmentInput{
				Fastq1: &newFastq1, Fastq2: &newFastq2,
			})

		assert.NoError(t, err)

		// Old file should be deleted (owner's directory)
		_, statErr := os.Stat(filepath.Join(ownerDir, oldFastq1))
		assert.True(t, os.IsNotExist(statErr),
			"old file should be deleted from owner's directory")

		// No warnings (file was found and deleted)
		assert.Equal(t, 0, logs.FilterLevelExact(zapcore.WarnLevel).Len())
	})
}

func TestSampleUpdate(t *testing.T) {
	mock := testmodels.CreateMockSample()

	newOriginCode := "Updated Origin Code"
	input := models.SampleUpdateDTO{OriginCode: &newOriginCode}

	t.Run("Success", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), nil)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			input, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, newOriginCode, result.OriginCode)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), uuid.New(), uuid.Nil,
			input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Get by ID DB Internal", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.New(),
			input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrUnauthorized)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Not Found", func(t *testing.T) {
		code := "XX"
		inputWithCountry := models.SampleUpdateDTO{CountryCode: &code}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				c string) (*models.Country, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, nil, nil,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithCountry, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInvalidCountryCode)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Database", func(t *testing.T) {
		code := "XX"
		inputWithCountry := models.SampleUpdateDTO{CountryCode: &code}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				c string) (*models.Country, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, nil, nil,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithCountry, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		userID := uuid.New()
		inputWithUser := models.SampleUpdateDTO{UserID: &userID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, userRepo, nil,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithUser, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrUserNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - User Database", func(t *testing.T) {
		userID := uuid.New()
		inputWithUser := models.SampleUpdateDTO{UserID: &userID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, userRepo, nil,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithUser, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Origin Not Found", func(t *testing.T) {
		originID := uuid.New()
		inputWithOrigin := models.SampleUpdateDTO{OriginID: &originID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		originRepo := &mocks.MockOriginRepository{
			GetOriginByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Origin, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, originRepo,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithOrigin, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrOriginNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Origin Database", func(t *testing.T) {
		originID := uuid.New()
		inputWithOrigin := models.SampleUpdateDTO{OriginID: &originID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		originRepo := &mocks.MockOriginRepository{
			GetOriginByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Origin, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, originRepo,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithOrigin, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - SampleSource Not Found", func(t *testing.T) {
		ssID := uuid.New()
		inputWithSS := models.SampleUpdateDTO{SampleSourceID: &ssID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		ssRepo := &mocks.MockSampleSourceRepository{
			GetSampleSourceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.SampleSource, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			ssRepo, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithSS, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrSampleSourceNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - SampleSource Database", func(t *testing.T) {
		ssID := uuid.New()
		inputWithSS := models.SampleUpdateDTO{SampleSourceID: &ssID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		ssRepo := &mocks.MockSampleSourceRepository{
			GetSampleSourceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.SampleSource, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			ssRepo, nil, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithSS, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Microorganism Not Found", func(t *testing.T) {
		microID := uuid.New()
		inputWithMicro := models.SampleUpdateDTO{MicroorganismID: &microID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		microRepo := &mocks.MockMicroorganismRepository{
			GetMicroorganismByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Microorganism, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, microRepo, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithMicro, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrMicroorganismNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Microorganism Database", func(t *testing.T) {
		microID := uuid.New()
		inputWithMicro := models.SampleUpdateDTO{MicroorganismID: &microID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		microRepo := &mocks.MockMicroorganismRepository{
			GetMicroorganismByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Microorganism, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, microRepo, nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithMicro, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sequencer Not Found", func(t *testing.T) {
		seqID := uuid.New()
		inputWithSeq := models.SampleUpdateDTO{SequencerID: &seqID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		seqRepo := &mocks.MockSequencerRepository{
			GetSequencerByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sequencer, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, seqRepo, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithSeq, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrSequencerNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Sequencer Database", func(t *testing.T) {
		seqID := uuid.New()
		inputWithSeq := models.SampleUpdateDTO{SequencerID: &seqID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		seqRepo := &mocks.MockSequencerRepository{
			GetSequencerByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sequencer, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, seqRepo, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithSeq, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Laboratory Not Found", func(t *testing.T) {
		labID := uuid.New()
		inputWithLab := models.SampleUpdateDTO{LaboratoryID: &labID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Laboratory, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, nil, labRepo, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithLab, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrLaboratoryNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Laboratory Database", func(t *testing.T) {
		labID := uuid.New()
		inputWithLab := models.SampleUpdateDTO{LaboratoryID: &labID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, nil, labRepo, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithLab, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - HealthService Not Found", func(t *testing.T) {
		hsID := uuid.New()
		inputWithHS := models.SampleUpdateDTO{HealthServiceID: &hsID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		hsRepo := &mocks.MockHealthServiceRepository{
			GetHealthServiceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.HealthService, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, nil, nil, hsRepo, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithHS, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrHealthServiceNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - HealthService Database", func(t *testing.T) {
		hsID := uuid.New()
		inputWithHS := models.SampleUpdateDTO{HealthServiceID: &hsID}

		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}
		hsRepo := &mocks.MockHealthServiceRepository{
			GetHealthServiceByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.HealthService, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, nil, nil, hsRepo, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			inputWithHS, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Update DB Internal", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			UpdateSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		result, err := svc.Update(context.Background(), mock.ID, uuid.Nil,
			input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSampleDelete(t *testing.T) {
	mock := testmodels.CreateMockSample()

	t.Run("Success", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			DeleteSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), nil)
		err := svc.Delete(context.Background(), mock.ID, uuid.Nil)

		assert.NoError(t, err)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.Delete(context.Background(), uuid.New(), uuid.Nil)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.Delete(context.Background(), mock.ID, uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrUnauthorized)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal", func(t *testing.T) {
		sampleRepo := mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			DeleteSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(&sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, t.TempDir(), mockLogger)
		err := svc.Delete(context.Background(), mock.ID, uuid.Nil)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Delete Folder", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			GetSampleByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.Sample, error) {
				return &mock, nil
			},
			DeleteSampleFunc: func(ctx context.Context,
				sample *models.Sample) error {
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		var mockRootDir string
		switch runtime.GOOS {
		case "windows":
			mockRootDir = "\\Windows\\System32"
		case "darwin":
			mockRootDir = "/var/root"
		default:
			mockRootDir = "/root"
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil, nil, nil,
			nil, nil, nil, mockRootDir, mockLogger)
		err := svc.Delete(context.Background(), mock.ID, uuid.Nil)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.FilterLevelExact(zapcore.WarnLevel).Len())
	})
}

func TestSampleCreateMany(t *testing.T) {
	mock := testmodels.CreateMockSample()
	input := testmodels.NewSampleCreateDTO(mock)

	happyRepos := func() (
		*mocks.MockCountryRepository,
		*mocks.MockUserRepository,
		*mocks.MockOriginRepository,
		*mocks.MockSampleSourceRepository,
		*mocks.MockMicroorganismRepository,
		*mocks.MockSequencerRepository,
		*mocks.MockLaboratoryRepository,
		*mocks.MockHealthServiceRepository,
	) {
		return &mocks.MockCountryRepository{
				GetCountryByCodeFunc: func(ctx context.Context,
					code string) (*models.Country, error) {
					c := mock.Country
					return &c, nil
				},
			},
			&mocks.MockUserRepository{
				GetUserByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.User, error) {
					u := mock.User
					return &u, nil
				},
			},
			&mocks.MockOriginRepository{
				GetOriginByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Origin, error) {
					o := mock.Origin
					return &o, nil
				},
			},
			&mocks.MockSampleSourceRepository{
				GetSampleSourceByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.SampleSource, error) {
					ss := mock.SampleSource
					return &ss, nil
				},
			},
			&mocks.MockMicroorganismRepository{
				GetMicroorganismByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Microorganism, error) {
					m := mock.Microorganism
					return &m, nil
				},
			},
			&mocks.MockSequencerRepository{
				GetSequencerByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Sequencer, error) {
					sq := mock.Sequencer
					return &sq, nil
				},
			},
			&mocks.MockLaboratoryRepository{
				GetLaboratoryByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.Laboratory, error) {
					l := mock.Laboratory
					return &l, nil
				},
			},
			&mocks.MockHealthServiceRepository{
				GetHealthServiceByIDFunc: func(ctx context.Context,
					ID uuid.UUID) (*models.HealthService, error) {
					hs := mock.HealthService
					return &hs, nil
				},
			}
	}

	t.Run("Success", func(t *testing.T) {
		var got []models.Sample
		sampleRepo := &mocks.MockSampleRepository{
			CreateSamplesFunc: func(ctx context.Context,
				samples []models.Sample) error {
				got = samples
				return nil
			},
		}
		countryRepo, userRepo, originRepo, ssRepo, microRepo, seqRepo,
			labRepo, hsRepo := happyRepos()

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, hsRepo,
			t.TempDir(), nil)

		count, err := svc.CreateMany(context.Background(),
			[]models.SampleCreateDTO{input, input})

		assert.NoError(t, err)
		assert.Equal(t, 2, count)
		assert.Len(t, got, 2)
	})

	t.Run("Error - Country Not Found", func(t *testing.T) {
		created := false
		sampleRepo := &mocks.MockSampleRepository{
			CreateSamplesFunc: func(ctx context.Context,
				samples []models.Sample) error {
				created = true
				return nil
			},
		}
		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				code string) (*models.Country, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, nil, nil,
			nil, nil, nil, nil, nil, t.TempDir(), mockLogger)

		count, err := svc.CreateMany(context.Background(),
			[]models.SampleCreateDTO{input, input})

		assert.ErrorIs(t, err, services.ErrInvalidCountryCode)
		assert.Equal(t, 0, count)
		assert.False(t, created)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Create Samples", func(t *testing.T) {
		sampleRepo := &mocks.MockSampleRepository{
			CreateSamplesFunc: func(ctx context.Context,
				samples []models.Sample) error {
				return errors.New("database error")
			},
		}
		countryRepo, userRepo, originRepo, ssRepo, microRepo, seqRepo,
			labRepo, hsRepo := happyRepos()

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewSampleService(sampleRepo, countryRepo, userRepo,
			originRepo, ssRepo, microRepo, seqRepo, labRepo, hsRepo,
			t.TempDir(), mockLogger)

		count, err := svc.CreateMany(context.Background(),
			[]models.SampleCreateDTO{input})

		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Equal(t, 0, count)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Empty inputs", func(t *testing.T) {
		created := false
		sampleRepo := &mocks.MockSampleRepository{
			CreateSamplesFunc: func(ctx context.Context,
				samples []models.Sample) error {
				created = true
				assert.Empty(t, samples)
				return nil
			},
		}

		svc := services.NewSampleService(sampleRepo, nil, nil, nil,
			nil, nil, nil, nil, nil, t.TempDir(), nil)

		count, err := svc.CreateMany(context.Background(), nil)

		assert.NoError(t, err)
		assert.Equal(t, 0, count)
		assert.True(t, created)
	})
}
