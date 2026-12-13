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

type SequencerRepository interface {
	GetSequencers(ctx context.Context) ([]models.Sequencer, error)
	GetActiveSequencers(ctx context.Context) ([]models.Sequencer, error)
	GetSequencerByID(ctx context.Context, ID uuid.UUID) (*models.Sequencer, error)
	GetSequencersByBrandOrModel(ctx context.Context, input string) ([]models.Sequencer, error)
	GetSequencerDuplicate(ctx context.Context, model string, ID uuid.UUID) (*models.Sequencer, error)
	CreateSequencer(ctx context.Context, sequencer *models.Sequencer) error
	UpdateSequencer(ctx context.Context, sequencer *models.Sequencer) error
	DeleteSequencer(ctx context.Context, sequencer *models.Sequencer) error
}

type SequencerService interface {
	FindAll(ctx context.Context) ([]models.SequencerAdminTableResponse, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.SequencerAdminTableResponse, error)
	FindByBrandOrModel(ctx context.Context, input string) ([]models.SequencerAdminTableResponse, error)
	Create(ctx context.Context, input models.SequencerCreateInput) (*models.SequencerAdminTableResponse, error)
	Update(ctx context.Context, ID uuid.UUID, input models.SequencerUpdateInput) (*models.SequencerAdminTableResponse, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type sequencerService struct {
	Repo   SequencerRepository
	Logger *zap.Logger
}

func NewSequencerService(repo SequencerRepository,
	logger *zap.Logger) SequencerService {
	return &sequencerService{Repo: repo, Logger: logger}
}

func (s *sequencerService) FindAll(ctx context.Context) ([]models.SequencerAdminTableResponse, error) {
	sequencers, err := s.Repo.GetSequencers(ctx)

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "FindAll",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.SequencerAdminTableResponse, len(sequencers))
	for i, sequencer := range sequencers {
		tableResponses[i] = sequencer.ToAdminTableResponse()
	}

	return tableResponses, nil
}

func (s *sequencerService) FindByID(
	ctx context.Context,
	ID uuid.UUID) (*models.SequencerAdminTableResponse, error) {
	sequencer, err := s.Repo.GetSequencerByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "FindByID",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "FindByID",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := sequencer.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *sequencerService) FindByBrandOrModel(
	ctx context.Context,
	input string) ([]models.SequencerAdminTableResponse, error) {
	sequencers, err := s.Repo.GetSequencersByBrandOrModel(ctx, input)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "FindByBrandOrModel",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.SequencerAdminTableResponse, len(sequencers))
	for i, sequencer := range sequencers {
		tableResponses[i] = sequencer.ToAdminTableResponse()
	}

	return tableResponses, nil
}

func (s *sequencerService) Create(
	ctx context.Context,
	input models.SequencerCreateInput) (*models.SequencerAdminTableResponse, error) {
	sequencer := models.Sequencer{
		Model:    input.Model,
		Brand:    input.Brand,
		IsActive: input.IsActive,
	}

	existingSequencer, err := s.Repo.GetSequencerDuplicate(ctx, sequencer.Model, uuid.UUID{})
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Create",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if existingSequencer != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Create",
			logging.DatabaseConflictError, err,
		)...)
		return nil, apperrors.ErrConflict
	}

	if err := s.Repo.CreateSequencer(ctx, &sequencer); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Create",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := sequencer.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *sequencerService) Update(
	ctx context.Context,
	ID uuid.UUID,
	input models.SequencerUpdateInput) (*models.SequencerAdminTableResponse, error) {
	existingSequencer, err := s.Repo.GetSequencerByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Update",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	validations.ApplySequencerUpdate(existingSequencer, &input)

	if input.Model != nil {
		duplicate, err := s.Repo.GetSequencerDuplicate(ctx, *input.Model, ID)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"SequencerService", "Update",
				logging.DatabaseError, err,
			)...)
			return nil, apperrors.ErrInternal
		}

		if duplicate != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"SequencerService", "Update",
				logging.DatabaseConflictError, err,
			)...)
			return nil, apperrors.ErrConflict
		}
	}

	if err := s.Repo.UpdateSequencer(ctx, existingSequencer); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := existingSequencer.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *sequencerService) Delete(ctx context.Context, ID uuid.UUID) error {
	sequencer, err := s.Repo.GetSequencerByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Delete",
			logging.DatabaseNotFoundError, err,
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Delete",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteSequencer(ctx, sequencer); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SequencerService", "Delete",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	return nil
}
