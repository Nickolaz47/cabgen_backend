package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type MicroorganismRepository interface {
	GetMicroorganisms(ctx context.Context) ([]models.Microorganism, error)
	GetActiveMicroorganisms(ctx context.Context) ([]models.Microorganism, error)
	GetMicroorganismByID(ctx context.Context,
		ID uuid.UUID) (*models.Microorganism, error)
	GetMicroorganismsBySpecies(ctx context.Context,
		input, lang string) ([]models.Microorganism, error)
	GetMicroorganismDuplicate(ctx context.Context, species string,
		variety models.JSONMap, ID uuid.UUID) (*models.Microorganism, error)
	CreateMicroorganism(ctx context.Context, micro *models.Microorganism) error
	UpdateMicroorganism(ctx context.Context, micro *models.Microorganism) error
	DeleteMicroorganism(ctx context.Context, micro *models.Microorganism) error
}

type microorganismRepo struct {
	DB db.Database
}

func NewMicroorganismRepository(db db.Database) MicroorganismRepository {
	return &microorganismRepo{
		DB: db,
	}
}

func (r *microorganismRepo) toDomain(sqlcMicroorganism sqlc.Microorganism) (
	models.Microorganism, error) {
	variety, err := fromJSON(sqlcMicroorganism.Variety)
	if err != nil {
		return models.Microorganism{}, err
	}

	return models.Microorganism{
		ID:       sqlcMicroorganism.ID,
		Taxon:    models.Taxon(sqlcMicroorganism.Taxon),
		Species:  sqlcMicroorganism.Species,
		Variety:  variety,
		IsActive: sqlcMicroorganism.IsActive,
	}, nil
}

func (r *microorganismRepo) toDomainSlice(
	sqlcMicroorganisms []sqlc.Microorganism) ([]models.Microorganism, error) {
	microorganisms := make([]models.Microorganism, len(sqlcMicroorganisms))
	for i, sqlcMicroorganism := range sqlcMicroorganisms {
		microorganism, err := r.toDomain(sqlcMicroorganism)
		if err != nil {
			return nil, err
		}
		microorganisms[i] = microorganism
	}

	return microorganisms, nil
}

func (r *microorganismRepo) GetMicroorganisms(
	ctx context.Context,
) ([]models.Microorganism, error) {
	queries := r.DB.Queries()

	sqlcMicroorganisms, err := queries.GetMicroorganisms(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomainSlice(sqlcMicroorganisms)
}

func (r *microorganismRepo) GetActiveMicroorganisms(ctx context.Context) (
	[]models.Microorganism, error) {
	queries := r.DB.Queries()

	sqlcMicroorganisms, err := queries.GetActiveMicroorganisms(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomainSlice(sqlcMicroorganisms)
}

func (r *microorganismRepo) GetMicroorganismByID(ctx context.Context, ID uuid.UUID) (*models.Microorganism, error) {
	queries := r.DB.Queries()

	sqlcMicroorganism, err := queries.GetMicroorganismByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	microorganism, err := r.toDomain(sqlcMicroorganism)
	if err != nil {
		return nil, err
	}

	return &microorganism, nil
}

func (r *microorganismRepo) GetMicroorganismsBySpecies(ctx context.Context,
	input, lang string) ([]models.Microorganism, error) {
	queries := r.DB.Queries()

	sqlcMicroorganisms, err := queries.GetMicroorganismsBySpecies(ctx,
		sqlc.GetMicroorganismsBySpeciesParams{
			Input: input, Lang: lang,
		})
	if err != nil {
		return nil, err
	}

	return r.toDomainSlice(sqlcMicroorganisms)
}

func (r *microorganismRepo) GetMicroorganismDuplicate(
	ctx context.Context, species string,
	variety models.JSONMap, ID uuid.UUID) (*models.Microorganism, error) {
	queries := r.DB.Queries()

	rawVariety, err := toJSON(variety)
	if err != nil {
		return nil, err
	}

	sqlcMicroorganism, err := queries.GetMicroorganismDuplicate(ctx,
		sqlc.GetMicroorganismDuplicateParams{
			Species:   species,
			ExcludeID: nullUUID(ID),
			Variety:   rawVariety,
		})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	microorganism, err := r.toDomain(sqlcMicroorganism)
	if err != nil {
		return nil, err
	}

	return &microorganism, nil
}

func (r *microorganismRepo) CreateMicroorganism(ctx context.Context,
	micro *models.Microorganism) error {
	queries := r.DB.Queries()

	rawVariety, err := toJSON(micro.Variety)
	if err != nil {
		return err
	}

	created, err := queries.CreateMicroorganism(ctx,
		sqlc.CreateMicroorganismParams{
			Taxon:    string(micro.Taxon),
			Species:  micro.Species,
			Variety:  rawVariety,
			IsActive: micro.IsActive,
		})
	if err != nil {
		return err
	}

	micro.ID = created.ID

	return nil
}

func (r *microorganismRepo) UpdateMicroorganism(ctx context.Context,
	micro *models.Microorganism) error {
	queries := r.DB.Queries()

	rawVariety, err := toJSON(micro.Variety)
	if err != nil {
		return err
	}

	_, err = queries.UpdateMicroorganism(ctx, sqlc.UpdateMicroorganismParams{
		ID:       micro.ID,
		Taxon:    string(micro.Taxon),
		Species:  micro.Species,
		Variety:  rawVariety,
		IsActive: micro.IsActive,
	})

	return mapErrNotFound(err)
}

func (r *microorganismRepo) DeleteMicroorganism(ctx context.Context, micro *models.Microorganism) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteMicroorganism(ctx, micro.ID)

	return mapExecRows(rows, err)
}
