package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type OriginRepository struct {
	DB db.Database
}

func NewOriginRepo(db db.Database) *OriginRepository {
	return &OriginRepository{DB: db}
}

func (r *OriginRepository) toDomain(sqlcOrigin sqlc.Origin) (models.Origin, error) {
	names, err := fromJSON(sqlcOrigin.Names)
	if err != nil {
		return models.Origin{}, err
	}

	return models.Origin{
		ID:       sqlcOrigin.ID,
		Names:    names,
		IsActive: sqlcOrigin.IsActive,
	}, nil
}

func (r *OriginRepository) GetOrigins(ctx context.Context) ([]models.Origin, error) {
	queries := r.DB.Queries()

	sqlcOrigins, err := queries.GetOrigins(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcOrigins, r.toDomain)
}

func (r *OriginRepository) GetActiveOrigins(ctx context.Context) (
	[]models.Origin, error) {
	queries := r.DB.Queries()

	sqlcOrigins, err := queries.GetActiveOrigins(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcOrigins, r.toDomain)
}

func (r *OriginRepository) GetOriginByID(ctx context.Context, ID uuid.UUID) (
	*models.Origin, error) {
	queries := r.DB.Queries()

	sqlcOrigin, err := queries.GetOriginByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	origin, err := r.toDomain(sqlcOrigin)
	if err != nil {
		return nil, err
	}

	return &origin, nil
}

func (r *OriginRepository) GetOriginsByName(ctx context.Context, name, lang string) (
	[]models.Origin, error) {
	queries := r.DB.Queries()

	sqlcOrigins, err := queries.GetOriginsByName(ctx,
		sqlc.GetOriginsByNameParams{Lang: lang, Name: name})
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcOrigins, r.toDomain)
}

func (r *OriginRepository) GetOriginDuplicate(ctx context.Context,
	names map[string]string, ID uuid.UUID) (*models.Origin, error) {
	queries := r.DB.Queries()

	rawNames, err := toJSON(names)
	if err != nil {
		return nil, err
	}

	sqlcOrigin, err := queries.GetOriginDuplicate(ctx,
		sqlc.GetOriginDuplicateParams{
			ExcludeID: nullUUID(ID),
			Names:     rawNames,
		})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	origin, err := r.toDomain(sqlcOrigin)
	if err != nil {
		return nil, err
	}

	return &origin, nil
}

func (r *OriginRepository) CreateOrigin(ctx context.Context,
	origin *models.Origin) error {
	queries := r.DB.Queries()

	names, err := toJSON(origin.Names)
	if err != nil {
		return err
	}

	created, err := queries.CreateOrigin(ctx, sqlc.CreateOriginParams{
		Names:    names,
		IsActive: origin.IsActive,
	})
	if err != nil {
		return err
	}

	origin.ID = created.ID

	return nil
}

func (r *OriginRepository) UpdateOrigin(ctx context.Context,
	origin *models.Origin) error {
	queries := r.DB.Queries()

	names, err := toJSON(origin.Names)
	if err != nil {
		return err
	}

	_, err = queries.UpdateOrigin(ctx, sqlc.UpdateOriginParams{
		ID:       origin.ID,
		Names:    names,
		IsActive: origin.IsActive,
	})

	return mapErrNotFound(err)
}

func (r *OriginRepository) DeleteOrigin(ctx context.Context,
	origin *models.Origin) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteOrigin(ctx, origin.ID)

	return mapExecRows(rows, err)
}
