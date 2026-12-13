package services

import (
	"context"
	"errors"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SampleSourceRepository interface {
	GetSampleSources(ctx context.Context) ([]models.SampleSource, error)
	GetActiveSampleSources(ctx context.Context) ([]models.SampleSource, error)
	GetSampleSourceByID(ctx context.Context, ID uuid.UUID) (*models.SampleSource, error)
	GetSampleSourcesByNameOrGroup(ctx context.Context, input, lang string) ([]models.SampleSource, error)
	GetSampleSourceDuplicate(ctx context.Context, names models.JSONMap, ID uuid.UUID) (*models.SampleSource, error)
	CreateSampleSource(ctx context.Context, sampleSource *models.SampleSource) error
	UpdateSampleSource(ctx context.Context, sampleSource *models.SampleSource) error
	DeleteSampleSource(ctx context.Context, sampleSource *models.SampleSource) error
}

type SampleSourceService interface {
	FindAll(ctx context.Context, language string) ([]models.SampleSourceAdminTableResponse, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.SampleSourceAdminDetailResponse, error)
	FindByNameOrGroup(ctx context.Context, input, language string) ([]models.SampleSourceAdminTableResponse, error)
	Create(ctx context.Context, input models.SampleSourceCreateInput) (*models.SampleSourceAdminDetailResponse, error)
	Update(ctx context.Context, ID uuid.UUID, input models.SampleSourceUpdateInput) (*models.SampleSourceAdminDetailResponse, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type sampleSourceService struct {
	Repo   SampleSourceRepository
	Logger *zap.Logger
}

func NewSampleSourceService(repo SampleSourceRepository,
	logger *zap.Logger) SampleSourceService {
	return &sampleSourceService{Repo: repo, Logger: logger}
}

func (s *sampleSourceService) FindAll(ctx context.Context, language string) ([]models.SampleSourceAdminTableResponse, error) {
	sampleSources, err := s.Repo.GetSampleSources(ctx)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "FindAll",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.SampleSourceAdminTableResponse, len(sampleSources))
	for i, sample := range sampleSources {
		tableResponses[i] = sample.ToAdminTableResponse(language)
	}
	return tableResponses, nil
}

func (s *sampleSourceService) FindByID(ctx context.Context, ID uuid.UUID) (*models.SampleSourceAdminDetailResponse, error) {
	sampleSource, err := s.Repo.GetSampleSourceByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "FindByID",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "FindByID",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	detailResponse := sampleSource.ToAdminDetailResponse()
	return &detailResponse, nil
}

func (s *sampleSourceService) FindByNameOrGroup(ctx context.Context, input, language string) ([]models.SampleSourceAdminTableResponse, error) {
	sampleSources, err := s.Repo.GetSampleSourcesByNameOrGroup(ctx, input, language)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "FindByNameOrGroup",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.SampleSourceAdminTableResponse, len(sampleSources))
	for i, sample := range sampleSources {
		tableResponses[i] = sample.ToAdminTableResponse(language)
	}
	return tableResponses, nil
}

func (s *sampleSourceService) Create(ctx context.Context, input models.SampleSourceCreateInput) (*models.SampleSourceAdminDetailResponse, error) {
	sampleSource := models.SampleSource{
		Names:    input.Names,
		Groups:   input.Groups,
		IsActive: input.IsActive,
	}

	existingSampleSource, err := s.Repo.GetSampleSourceDuplicate(ctx, sampleSource.Names, uuid.UUID{})
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Create",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if existingSampleSource != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Create",
			logging.DatabaseConflictError, err,
		)...)
		return nil, apperrors.ErrConflict
	}

	if err := s.Repo.CreateSampleSource(ctx, &sampleSource); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Create",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	detailResponse := sampleSource.ToAdminDetailResponse()
	return &detailResponse, nil
}

func (s *sampleSourceService) Update(ctx context.Context, ID uuid.UUID, input models.SampleSourceUpdateInput) (*models.SampleSourceAdminDetailResponse, error) {
	existingSampleSource, err := s.Repo.GetSampleSourceByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Update",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	validations.ApplySampleSourceUpdate(existingSampleSource, &input)

	if input.Names != nil {
		duplicate, err := s.Repo.GetSampleSourceDuplicate(ctx, input.Names, ID)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"SampleSourceService", "Update",
				logging.DatabaseError, err,
			)...)
			return nil, apperrors.ErrInternal
		}

		if duplicate != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"SampleSourceService", "Update",
				logging.DatabaseConflictError, err,
			)...)
			return nil, apperrors.ErrConflict
		}
	}

	if err := s.Repo.UpdateSampleSource(ctx, existingSampleSource); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	detailResponse := existingSampleSource.ToAdminDetailResponse()
	return &detailResponse, nil
}

func (s *sampleSourceService) Delete(ctx context.Context, ID uuid.UUID) error {
	sampleSource, err := s.Repo.GetSampleSourceByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Delete",
			logging.DatabaseNotFoundError, err,
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Delete",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteSampleSource(ctx, sampleSource); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleSourceService", "Delete",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	return nil
}
