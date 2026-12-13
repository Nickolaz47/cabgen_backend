package services

import (
	"context"
	"errors"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"go.uber.org/zap"
)

type CountryRepository interface {
	GetCountries(ctx context.Context) ([]models.Country, error)
	GetCountryByID(ctx context.Context, ID uint) (*models.Country, error)
	GetCountryByCode(ctx context.Context, code string) (*models.Country, error)
	GetCountriesByName(ctx context.Context, name, lang string) ([]models.Country, error)
	GetCountryDuplicate(ctx context.Context, names models.JSONMap, code string) (*models.Country, error)
	CreateCountry(ctx context.Context, country *models.Country) error
	UpdateCountry(ctx context.Context, country *models.Country) error
	DeleteCountry(ctx context.Context, country *models.Country) error
}

type CountryService interface {
	FindAll(ctx context.Context, language string) ([]models.SelectOption, error)
	FindByCode(ctx context.Context, code string) (*models.CountryAdminDetailResponse, error)
	FindByName(ctx context.Context, name, language string) ([]models.SelectOption, error)
	Create(ctx context.Context, input models.CountryCreateInput) (*models.CountryAdminDetailResponse, error)
	Update(ctx context.Context, code string, input models.CountryUpdateInput) (*models.CountryAdminDetailResponse, error)
	Delete(ctx context.Context, code string) error
}

type countryService struct {
	Repo   CountryRepository
	Logger *zap.Logger
}

func NewCountryService(repo CountryRepository,
	logger *zap.Logger) CountryService {
	return &countryService{Repo: repo, Logger: logger}
}

func (s *countryService) FindAll(ctx context.Context, language string) (
	[]models.SelectOption, error) {
	countries, err := s.Repo.GetCountries(ctx)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "FindAll", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	responses := make([]models.SelectOption, len(countries))
	for i, country := range countries {
		responses[i] = country.ToFormResponse(language)
	}
	return responses, nil
}

func (s *countryService) FindByCode(ctx context.Context, code string) (
	*models.CountryAdminDetailResponse, error) {
	country, err := s.Repo.GetCountryByCode(ctx, code)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"CountryService", "FindByCode", logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "FindByCode", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	detailResponse := country.ToAdminDetailResponse()
	return &detailResponse, nil
}

func (s *countryService) FindByName(ctx context.Context, name,
	language string) ([]models.SelectOption, error) {
	countries, err := s.Repo.GetCountriesByName(ctx, name, language)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "FindByName", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	responses := make([]models.SelectOption, len(countries))
	for i, country := range countries {
		responses[i] = country.ToFormResponse(language)
	}
	return responses, nil
}

func (s *countryService) Create(ctx context.Context, input models.CountryCreateInput) (*models.CountryAdminDetailResponse, error) {
	country := models.Country{
		Code:  input.Code,
		Names: input.Names,
	}

	existingCountry, err := s.Repo.GetCountryDuplicate(ctx, input.Names, "")
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "Create", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if existingCountry != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "Create", logging.DatabaseConflictError, err,
		)...)
		return nil, apperrors.ErrConflict
	}

	if err := s.Repo.CreateCountry(ctx, &country); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "Create", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	response := country.ToAdminDetailResponse()
	return &response, nil
}

func (s *countryService) Update(ctx context.Context, code string,
	input models.CountryUpdateInput) (*models.CountryAdminDetailResponse, error) {
	existingCountry, err := s.Repo.GetCountryByCode(ctx, code)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"CountryService", "Update", logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "Update", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	validations.ApplyCountryUpdate(existingCountry, &input)

	if input.Code != nil && *input.Code != existingCountry.Code {
		_, err := s.Repo.GetCountryByCode(ctx, *input.Code)
		if !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"CountryService", "Update", logging.DatabaseError, err,
			)...)
			return nil, apperrors.ErrInternal
		}

		if err == nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"CountryService", "Update", logging.DatabaseConflictError, err,
			)...)
			return nil, apperrors.ErrConflict
		}
	}

	if input.Names != nil {
		duplicate, err := s.Repo.GetCountryDuplicate(ctx, input.Names, code)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"CountryService", "Update", logging.DatabaseError, err,
			)...)
			return nil, apperrors.ErrInternal
		}

		if duplicate != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"CountryService", "Update", logging.DatabaseConflictError, err,
			)...)
			return nil, apperrors.ErrConflict
		}
	}

	if err := s.Repo.UpdateCountry(ctx, existingCountry); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "Update", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	response := existingCountry.ToAdminDetailResponse()
	return &response, nil
}

func (s *countryService) Delete(ctx context.Context, code string) error {
	country, err := s.Repo.GetCountryByCode(ctx, code)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"CountryService", "Delete", logging.DatabaseNotFoundError, err,
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "Delete", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteCountry(ctx, country); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"CountryService", "Delete", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	return nil
}
