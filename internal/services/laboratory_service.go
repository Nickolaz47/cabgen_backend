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

type LaboratoryRepository interface {
	GetLaboratories(ctx context.Context) ([]models.Laboratory, error)
	GetActiveLaboratories(ctx context.Context) ([]models.Laboratory, error)
	GetLaboratoryByID(ctx context.Context, ID uuid.UUID) (*models.Laboratory, error)
	GetLaboratoriesByNameOrAbbreviation(ctx context.Context, input string) ([]models.Laboratory, error)
	GetLaboratoryDuplicate(ctx context.Context, name string, ID uuid.UUID) (*models.Laboratory, error)
	CreateLaboratory(ctx context.Context, lab *models.Laboratory) error
	UpdateLaboratory(ctx context.Context, lab *models.Laboratory) error
	DeleteLaboratory(ctx context.Context, lab *models.Laboratory) error
}

type LaboratoryService interface {
	FindAll(ctx context.Context) ([]models.LaboratoryAdminTableResponse, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.LaboratoryAdminTableResponse, error)
	FindByNameOrAbbreviation(ctx context.Context, input string) ([]models.LaboratoryAdminTableResponse, error)
	Create(ctx context.Context, input models.LaboratoryCreateInput) (*models.LaboratoryAdminTableResponse, error)
	Update(ctx context.Context, ID uuid.UUID, input models.LaboratoryUpdateInput) (*models.LaboratoryAdminTableResponse, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type laboratoryService struct {
	Repo   LaboratoryRepository
	Logger *zap.Logger
}

func NewLaboratoryService(repo LaboratoryRepository,
	logger *zap.Logger) LaboratoryService {
	return &laboratoryService{Repo: repo, Logger: logger}
}

func (s *laboratoryService) FindAll(ctx context.Context) ([]models.LaboratoryAdminTableResponse, error) {
	labs, err := s.Repo.GetLaboratories(ctx)

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "FindAll", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.LaboratoryAdminTableResponse, len(labs))
	for i, lab := range labs {
		tableResponses[i] = lab.ToAdminTableResponse()
	}
	return tableResponses, nil
}

func (s *laboratoryService) FindByID(ctx context.Context, ID uuid.UUID) (*models.LaboratoryAdminTableResponse, error) {
	lab, err := s.Repo.GetLaboratoryByID(ctx, ID)

	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"LaboratoryService", "FindByID", logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "FindByID", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := lab.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *laboratoryService) FindByNameOrAbbreviation(
	ctx context.Context,
	input string) ([]models.LaboratoryAdminTableResponse, error) {
	labs, err := s.Repo.GetLaboratoriesByNameOrAbbreviation(ctx, input)

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "FindByNameOrAbbreviation",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.LaboratoryAdminTableResponse, len(labs))
	for i, lab := range labs {
		tableResponses[i] = lab.ToAdminTableResponse()
	}
	return tableResponses, nil
}

func (s *laboratoryService) Create(
	ctx context.Context,
	input models.LaboratoryCreateInput) (*models.LaboratoryAdminTableResponse, error) {
	lab := models.Laboratory{
		Name:         input.Name,
		Abbreviation: input.Abbreviation,
		IsActive:     input.IsActive,
	}

	existingLab, err := s.Repo.GetLaboratoryDuplicate(ctx, lab.Name, uuid.UUID{})
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Create",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if existingLab != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Create",
			logging.DatabaseConflictError, err,
		)...)
		return nil, apperrors.ErrConflict
	}

	if err := s.Repo.CreateLaboratory(ctx, &lab); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Create",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := lab.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *laboratoryService) Update(
	ctx context.Context,
	ID uuid.UUID,
	input models.LaboratoryUpdateInput) (*models.LaboratoryAdminTableResponse, error) {
	existingLab, err := s.Repo.GetLaboratoryByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Update",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	validations.ApplyLaboratoryUpdate(existingLab, &input)

	if input.Name != nil {
		duplicate, err := s.Repo.GetLaboratoryDuplicate(ctx, *input.Name, ID)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"LaboratoryService", "Update",
				logging.DatabaseError, err,
			)...)
			return nil, apperrors.ErrInternal
		}

		if duplicate != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"LaboratoryService", "Update",
				logging.DatabaseConflictError, err,
			)...)
			return nil, apperrors.ErrConflict
		}
	}

	if err := s.Repo.UpdateLaboratory(ctx, existingLab); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := existingLab.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *laboratoryService) Delete(ctx context.Context, ID uuid.UUID) error {
	lab, err := s.Repo.GetLaboratoryByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Delete",
			logging.DatabaseNotFoundError, err,
		)...)
		return apperrors.ErrNotFound
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Delete",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteLaboratory(ctx, lab); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"LaboratoryService", "Delete",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	return nil
}
