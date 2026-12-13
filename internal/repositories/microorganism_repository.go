package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type MicroorganismRepository struct {
	DB db.Database
}

func NewMicroorganismRepository(db db.Database) *MicroorganismRepository {
	return &MicroorganismRepository{
		DB: db,
	}
}

func (r *MicroorganismRepository) toDomain(sqlcMicroorganism sqlc.Microorganism) (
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

func (r *MicroorganismRepository) GetMicroorganisms(
	ctx context.Context,
) ([]models.Microorganism, error) {
	queries := r.DB.Queries()

	sqlcMicroorganisms, err := queries.GetMicroorganisms(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcMicroorganisms, r.toDomain)
}

func (r *MicroorganismRepository) GetActiveMicroorganisms(ctx context.Context) (
	[]models.Microorganism, error) {
	queries := r.DB.Queries()

	sqlcMicroorganisms, err := queries.GetActiveMicroorganisms(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcMicroorganisms, r.toDomain)
}

func (r *MicroorganismRepository) GetMicroorganismByID(ctx context.Context, ID uuid.UUID) (*models.Microorganism, error) {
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

func (r *MicroorganismRepository) GetMicroorganismsBySpecies(ctx context.Context,
	input, lang string) ([]models.Microorganism, error) {
	queries := r.DB.Queries()

	sqlcMicroorganisms, err := queries.GetMicroorganismsBySpecies(ctx,
		sqlc.GetMicroorganismsBySpeciesParams{
			Input: input, Lang: lang,
		})
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcMicroorganisms, r.toDomain)
}

func (r *MicroorganismRepository) GetMicroorganismDuplicate(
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

func (r *MicroorganismRepository) CreateMicroorganism(ctx context.Context,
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

func (r *MicroorganismRepository) UpdateMicroorganism(ctx context.Context,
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

func (r *MicroorganismRepository) DeleteMicroorganism(ctx context.Context, micro *models.Microorganism) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteMicroorganism(ctx, micro.ID)

	return mapExecRows(rows, err)
}
