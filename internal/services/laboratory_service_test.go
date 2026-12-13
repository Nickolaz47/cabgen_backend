package services_test

import (
	"context"
	"testing"

	"errors"
	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestLaboratoryFindAll(t *testing.T) {
	lab := testmodels.NewLaboratory(uuid.NewString(), "Laboratorio Central do Rio de Janeiro", "LACEN/RJ", true)

	t.Run("Success", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoriesFunc: func(ctx context.Context) ([]models.Laboratory, error) {
				return []models.Laboratory{
					lab,
				}, nil
			},
		}

		service := services.NewLaboratoryService(labRepo, nil)
		expected := []models.LaboratoryAdminTableResponse{lab.ToAdminTableResponse()}

		labs, err := service.FindAll(context.Background())

		assert.NoError(t, err)
		assert.Equal(t, expected, labs)
	})

	t.Run("Error", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoriesFunc: func(ctx context.Context) ([]models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		labs, err := service.FindAll(context.Background())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, labs)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestLaboratoryFindByID(t *testing.T) {
	lab := testmodels.NewLaboratory(uuid.NewString(), "Laboratorio Central do Rio de Janeiro", "LACEN/RJ", true)

	t.Run("Success", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return &lab, nil
			},
		}
		service := services.NewLaboratoryService(labRepo, nil)

		expected := lab.ToAdminTableResponse()
		labFound, err := service.FindByID(context.Background(), lab.ID)

		assert.NoError(t, err)
		assert.Equal(t, &expected, labFound)
	})

	t.Run("Error - Not found", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		lab, err := service.FindByID(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Empty(t, lab)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		lab, err := service.FindByID(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, lab)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestLaboratoryFindByNameOrAbbreviation(t *testing.T) {
	lab := testmodels.NewLaboratory(uuid.NewString(), "Laboratorio Central do Rio de Janeiro", "LACEN/RJ", true)

	t.Run("Success", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoriesByNameOrAbbreviationFunc: func(ctx context.Context, input string) ([]models.Laboratory, error) {
				return []models.Laboratory{lab}, nil
			},
		}
		service := services.NewLaboratoryService(labRepo, nil)

		expected := []models.LaboratoryAdminTableResponse{lab.ToAdminTableResponse()}
		labs, err := service.FindByNameOrAbbreviation(context.Background(), "lab")

		assert.NoError(t, err)
		assert.Equal(t, expected, labs)
	})

	t.Run("Error", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoriesByNameOrAbbreviationFunc: func(ctx context.Context, input string) ([]models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		labs, err := service.FindByNameOrAbbreviation(context.Background(), "lab")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, labs)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestLaboratoryCreate(t *testing.T) {
	input := dtos.LaboratoryCreateInput{
		Name:         "Lab1",
		Abbreviation: "L1",
		IsActive:     true,
	}

	t.Run("Success", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			CreateLaboratoryFunc: func(ctx context.Context, lab *models.Laboratory) error {
				return nil
			},
		}
		service := services.NewLaboratoryService(labRepo, nil)

		expected := models.LaboratoryAdminTableResponse{
			Name:         input.Name,
			Abbreviation: input.Abbreviation,
			IsActive:     input.IsActive,
		}
		result, err := service.Create(context.Background(), input)

		assert.NoError(t, err)
		assert.Equal(t, &expected, result)
	})

	t.Run("Error - Find duplicate", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryDuplicateFunc: func(ctx context.Context, name string, ID uuid.UUID) (*models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		result, err := service.Create(context.Background(), input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Conflict", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryDuplicateFunc: func(ctx context.Context, name string, ID uuid.UUID) (*models.Laboratory, error) {
				return &models.Laboratory{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		result, err := service.Create(context.Background(), input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrConflict)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Create", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			CreateLaboratoryFunc: func(ctx context.Context, lab *models.Laboratory) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		result, err := service.Create(context.Background(), input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestLaboratoryUpdate(t *testing.T) {
	id := uuid.New()
	name, abbreviation, isActive := "Lab1", "L1", true
	input := dtos.LaboratoryUpdateInput{
		Name:         &name,
		Abbreviation: &abbreviation,
		IsActive:     &isActive,
	}

	t.Run("Success", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return &models.Laboratory{ID: id}, nil
			},
			UpdateLaboratoryFunc: func(ctx context.Context, lab *models.Laboratory) error {
				return nil
			},
		}
		service := services.NewLaboratoryService(labRepo, nil)

		expected := models.LaboratoryAdminTableResponse{
			ID:           id,
			Name:         *input.Name,
			Abbreviation: *input.Abbreviation,
			IsActive:     *input.IsActive,
		}
		result, err := service.Update(context.Background(), id, input)

		assert.NoError(t, err)
		assert.Equal(t, &expected, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		result, err := service.Update(context.Background(), uuid.New(), dtos.LaboratoryUpdateInput{})

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Conflict", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return &models.Laboratory{}, nil
			},
			GetLaboratoryDuplicateFunc: func(ctx context.Context, name string, ID uuid.UUID) (*models.Laboratory, error) {
				return &models.Laboratory{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		result, err := service.Update(context.Background(), id, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrConflict)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Update", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return &models.Laboratory{}, nil
			},
			UpdateLaboratoryFunc: func(ctx context.Context, lab *models.Laboratory) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		result, err := service.Update(context.Background(), uuid.New(), dtos.LaboratoryUpdateInput{})

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestLaboratoryDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return &models.Laboratory{}, nil
			},
			DeleteLaboratoryFunc: func(ctx context.Context, lab *models.Laboratory) error {
				return nil
			},
		}

		service := services.NewLaboratoryService(labRepo, nil)
		err := service.Delete(context.Background(), uuid.New())

		assert.NoError(t, err)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			GetLaboratoryByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error", func(t *testing.T) {
		labRepo := &mocks.MockLaboratoryRepository{
			DeleteLaboratoryFunc: func(ctx context.Context, lab *models.Laboratory) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewLaboratoryService(labRepo, mockLogger)
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}
