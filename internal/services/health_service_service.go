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

type HealthServiceRepository interface {
	GetHealthServices(ctx context.Context) ([]models.HealthService, error)
	GetActiveHealthServices(ctx context.Context) ([]models.HealthService, error)
	GetHealthServiceByID(ctx context.Context, ID uuid.UUID) (*models.HealthService, error)
	GetHealthServicesByName(ctx context.Context, input string) ([]models.HealthService, error)
	GetHealthServiceDuplicate(ctx context.Context, name string, ID uuid.UUID) (*models.HealthService, error)
	CreateHealthService(ctx context.Context, healthService *models.HealthService) error
	UpdateHealthService(ctx context.Context, healthService *models.HealthService) error
	DeleteHealthService(ctx context.Context, healthService *models.HealthService) error
}

type HealthServiceService interface {
	FindAll(ctx context.Context) ([]models.HealthServiceAdminTableResponse, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.HealthServiceAdminTableResponse, error)
	FindByName(ctx context.Context, name string) ([]models.HealthServiceAdminTableResponse, error)
	Create(ctx context.Context, input models.HealthServiceCreateInput) (*models.HealthServiceAdminTableResponse, error)
	Update(ctx context.Context, ID uuid.UUID, input models.HealthServiceUpdateInput) (*models.HealthServiceAdminTableResponse, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type healthServiceService struct {
	Repo        HealthServiceRepository
	CountryRepo CountryRepository
	Logger      *zap.Logger
}

func NewHealthServiceService(
	repo HealthServiceRepository,
	countryRepo CountryRepository,
	logger *zap.Logger,
) HealthServiceService {
	return &healthServiceService{
		Repo: repo, CountryRepo: countryRepo, Logger: logger,
	}
}

func (s *healthServiceService) FindAll(ctx context.Context) (
	[]models.HealthServiceAdminTableResponse, error) {
	healthServices, err := s.Repo.GetHealthServices(ctx)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "FindAll", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.HealthServiceAdminTableResponse,
		len(healthServices))
	for i, hs := range healthServices {
		tableResponses[i] = hs.ToAdminTableResponse()
	}

	return tableResponses, nil
}

func (s *healthServiceService) FindByID(ctx context.Context, ID uuid.UUID) (
	*models.HealthServiceAdminTableResponse, error) {
	healthService, err := s.Repo.GetHealthServiceByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"HealthServiceService", "FindByID", logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "FindByID", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := healthService.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *healthServiceService) FindByName(ctx context.Context, name string) (
	[]models.HealthServiceAdminTableResponse, error) {
	healthServices, err := s.Repo.GetHealthServicesByName(ctx, name)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "FindByName", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponses := make([]models.HealthServiceAdminTableResponse,
		len(healthServices))
	for i, hs := range healthServices {
		tableResponses[i] = hs.ToAdminTableResponse()
	}
	return tableResponses, nil
}

func (s *healthServiceService) Create(
	ctx context.Context, input models.HealthServiceCreateInput) (
	*models.HealthServiceAdminTableResponse, error) {
	country, err := s.CountryRepo.GetCountryByCode(ctx, input.CountryCode)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"HealthServiceService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrInvalidCountryCode
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"HealthServiceService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	healthService := models.HealthService{
		Name:         input.Name,
		Type:         models.HealthServiceType(input.Type),
		CountryID:    country.ID,
		Country:      *country,
		City:         input.City,
		Contactant:   input.Contactant,
		ContactEmail: input.ContactEmail,
		ContactPhone: input.ContactPhone,
		IsActive:     input.IsActive,
	}

	existingHealthService, err := s.Repo.GetHealthServiceDuplicate(
		ctx, healthService.Name, uuid.UUID{},
	)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Create", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if existingHealthService != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Create",
			logging.DatabaseConflictError, err,
		)...)
		return nil, apperrors.ErrConflict
	}

	if err := s.Repo.CreateHealthService(ctx, &healthService); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Create", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	tableResponse := healthService.ToAdminTableResponse()
	return &tableResponse, nil
}

func (s *healthServiceService) Update(
	ctx context.Context, ID uuid.UUID, input models.HealthServiceUpdateInput) (
	*models.HealthServiceAdminTableResponse, error) {
	existingHealthService, err := s.Repo.GetHealthServiceByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Update",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if input.Name != nil {
		duplicate, err := s.Repo.GetHealthServiceDuplicate(ctx, *input.Name, ID)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"HealthServiceService", "Update", logging.DatabaseError, err,
			)...)
			return nil, apperrors.ErrInternal
		}

		if duplicate != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"HealthServiceService", "Update",
				logging.DatabaseConflictError, err,
			)...)
			return nil, apperrors.ErrConflict
		}
	}

	if input.CountryCode != nil {
		country, err := s.CountryRepo.GetCountryByCode(ctx, *input.CountryCode)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"HealthServiceService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
					)...)
				return nil, apperrors.ErrInvalidCountryCode
			}

			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"HealthServiceService", "Update",
				logging.ExternalRepositoryError, err,
			)...)
			return nil, apperrors.ErrInternal
		}

		existingHealthService.CountryID = country.ID
		existingHealthService.Country = *country
	}

	validations.ApplyHealthServiceUpdate(existingHealthService, &input)

	if err := s.Repo.UpdateHealthService(ctx, existingHealthService); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"HealthServiceService", "Update",
				logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	response := existingHealthService.ToAdminTableResponse()
	return &response, nil
}

func (s *healthServiceService) Delete(ctx context.Context, ID uuid.UUID) error {
	healthService, err := s.Repo.GetHealthServiceByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Delete",
			logging.DatabaseNotFoundError, err,
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Delete", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteHealthService(ctx, healthService); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"HealthServiceService", "Delete", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	return nil
}
