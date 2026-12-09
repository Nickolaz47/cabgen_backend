package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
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

type healthServiceRepo struct {
	DB db.Database
}

func NewHealthServiceRepo(db db.Database) HealthServiceRepository {
	return &healthServiceRepo{DB: db}
}

func (r *healthServiceRepo) toDomain(sqlcModel sqlc.HealthService,
	sqlcModel2 sqlc.Country) (models.HealthService, error) {
	countryNames, err := fromJSON(sqlcModel2.Names)
	if err != nil {
		return models.HealthService{}, err
	}

	return models.HealthService{
		ID:        sqlcModel.ID,
		Name:      sqlcModel.Name,
		Type:      models.HealthServiceType(sqlcModel.Type),
		CountryID: uint(sqlcModel.CountryID),
		Country: models.Country{
			ID:    uint(sqlcModel2.ID),
			Code:  sqlcModel2.Code,
			Names: countryNames,
		},
		City:         textToPtr(sqlcModel.City),
		Contactant:   textToPtr(sqlcModel.Contactant),
		ContactEmail: textToPtr(sqlcModel.ContactEmail),
		ContactPhone: textToPtr(sqlcModel.ContactPhone),
		IsActive:     sqlcModel.IsActive,
	}, nil
}

func (r *healthServiceRepo) GetHealthServices(ctx context.Context) (
	[]models.HealthService, error) {
	queries := r.DB.Queries()

	rows, err := queries.GetHealthServices(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(rows,
		func(row sqlc.GetHealthServicesRow) (models.HealthService, error) {
			return r.toDomain(row.HealthService, row.Country)
		})
}

func (r *healthServiceRepo) GetActiveHealthServices(ctx context.Context) (
	[]models.HealthService, error) {
	queries := r.DB.Queries()

	rows, err := queries.GetActiveHealthServices(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(rows,
		func(row sqlc.GetActiveHealthServicesRow) (models.HealthService, error) {
			return r.toDomain(row.HealthService, row.Country)
		})
}

func (r *healthServiceRepo) GetHealthServiceByID(ctx context.Context,
	ID uuid.UUID) (*models.HealthService, error) {
	queries := r.DB.Queries()

	row, err := queries.GetHealthServiceByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	hs, err := r.toDomain(row.HealthService, row.Country)
	if err != nil {
		return nil, err
	}

	return &hs, nil
}

func (r *healthServiceRepo) GetHealthServicesByName(ctx context.Context,
	input string) ([]models.HealthService, error) {
	queries := r.DB.Queries()

	rows, err := queries.GetHealthServicesByName(ctx, input)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(rows,
		func(row sqlc.GetHealthServicesByNameRow) (models.HealthService, error) {
			return r.toDomain(row.HealthService, row.Country)
		})
}

func (r *healthServiceRepo) GetHealthServiceDuplicate(ctx context.Context,
	name string, ID uuid.UUID) (*models.HealthService, error) {
	queries := r.DB.Queries()

	row, err := queries.GetHealthServiceDuplicate(ctx,
		sqlc.GetHealthServiceDuplicateParams{
			Name:      name,
			ExcludeID: nullUUID(ID),
		})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	hs, err := r.toDomain(row.HealthService, row.Country)
	if err != nil {
		return nil, err
	}

	return &hs, nil
}

func (r *healthServiceRepo) CreateHealthService(ctx context.Context,
	healthService *models.HealthService) error {
	queries := r.DB.Queries()

	created, err := queries.CreateHealthService(ctx,
		sqlc.CreateHealthServiceParams{
			Name:         healthService.Name,
			Type:         string(healthService.Type),
			CountryID:    int64(healthService.CountryID),
			City:         nullTextPtr(healthService.City),
			Contactant:   nullTextPtr(healthService.Contactant),
			ContactEmail: nullTextPtr(healthService.ContactEmail),
			ContactPhone: nullTextPtr(healthService.ContactPhone),
			IsActive:     healthService.IsActive,
		})
	if err != nil {
		return err
	}

	healthService.ID = created.ID

	return nil
}

func (r *healthServiceRepo) UpdateHealthService(ctx context.Context,
	healthService *models.HealthService) error {
	queries := r.DB.Queries()

	_, err := queries.UpdateHealthService(ctx,
		sqlc.UpdateHealthServiceParams{
			ID:           healthService.ID,
			Name:         healthService.Name,
			Type:         string(healthService.Type),
			CountryID:    int64(healthService.CountryID),
			City:         nullTextPtr(healthService.City),
			Contactant:   nullTextPtr(healthService.Contactant),
			ContactEmail: nullTextPtr(healthService.ContactEmail),
			ContactPhone: nullTextPtr(healthService.ContactPhone),
			IsActive:     healthService.IsActive,
		})

	return mapErrNotFound(err)
}

func (r *healthServiceRepo) DeleteHealthService(ctx context.Context,
	healthService *models.HealthService) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteHealthService(ctx, healthService.ID)

	return mapExecRows(rows, err)
}
