package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type SampleSourceRepository struct {
	DB db.Database
}

func NewSampleSourceRepo(db db.Database) *SampleSourceRepository {
	return &SampleSourceRepository{DB: db}
}

func (r *SampleSourceRepository) toDomain(sqlcModel sqlc.SampleSource,
) (models.SampleSource, error) {
	names, err := fromJSON(sqlcModel.Names)
	if err != nil {
		return models.SampleSource{}, err
	}

	groups, err := fromJSON(sqlcModel.Groups)
	if err != nil {
		return models.SampleSource{}, err
	}

	return models.SampleSource{
		ID:       sqlcModel.ID,
		Names:    names,
		Groups:   groups,
		IsActive: sqlcModel.IsActive,
	}, nil
}

func (r *SampleSourceRepository) GetSampleSources(ctx context.Context) (
	[]models.SampleSource, error) {
	queries := r.DB.Queries()

	sqlcSampleSources, err := queries.GetSampleSources(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcSampleSources, r.toDomain)
}

func (r *SampleSourceRepository) GetActiveSampleSources(ctx context.Context) (
	[]models.SampleSource, error) {
	queries := r.DB.Queries()

	sqlcSampleSources, err := queries.GetActiveSampleSources(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcSampleSources, r.toDomain)
}

func (r *SampleSourceRepository) GetSampleSourceByID(ctx context.Context,
	ID uuid.UUID) (*models.SampleSource, error) {
	queries := r.DB.Queries()

	sqlcSampleSource, err := queries.GetSampleSourceByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	sampleSource, err := r.toDomain(sqlcSampleSource)
	if err != nil {
		return nil, err
	}

	return &sampleSource, nil
}

func (r *SampleSourceRepository) GetSampleSourcesByNameOrGroup(ctx context.Context,
	input, lang string) ([]models.SampleSource, error) {
	queries := r.DB.Queries()

	sqlcSampleSources, err := queries.GetSampleSourcesByNameOrGroup(ctx,
		sqlc.GetSampleSourcesByNameOrGroupParams{Lang: lang, Input: input})
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcSampleSources, r.toDomain)
}

func (r *SampleSourceRepository) GetSampleSourceDuplicate(ctx context.Context,
	names models.JSONMap, ID uuid.UUID) (*models.SampleSource, error) {
	queries := r.DB.Queries()

	rawNames, err := toJSON(names)
	if err != nil {
		return nil, err
	}

	sqlcSampleSource, err := queries.GetSampleSourceDuplicate(ctx,
		sqlc.GetSampleSourceDuplicateParams{
			ExcludeID: nullUUID(ID),
			Names:     rawNames,
		})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	sampleSource, err := r.toDomain(sqlcSampleSource)
	if err != nil {
		return nil, err
	}

	return &sampleSource, nil
}

func (r *SampleSourceRepository) CreateSampleSource(ctx context.Context,
	sampleSource *models.SampleSource) error {
	queries := r.DB.Queries()

	rawNames, err := toJSON(sampleSource.Names)
	if err != nil {
		return err
	}

	rawGroups, err := toJSON(sampleSource.Groups)
	if err != nil {
		return err
	}

	created, err := queries.CreateSampleSource(ctx, sqlc.CreateSampleSourceParams{
		Names:    rawNames,
		Groups:   rawGroups,
		IsActive: sampleSource.IsActive,
	})
	if err != nil {
		return err
	}

	sampleSource.ID = created.ID

	return nil
}

func (r *SampleSourceRepository) UpdateSampleSource(ctx context.Context,
	sampleSource *models.SampleSource) error {
	queries := r.DB.Queries()

	rawNames, err := toJSON(sampleSource.Names)
	if err != nil {
		return err
	}

	rawGroups, err := toJSON(sampleSource.Groups)
	if err != nil {
		return err
	}

	_, err = queries.UpdateSampleSource(ctx, sqlc.UpdateSampleSourceParams{
		ID:       sampleSource.ID,
		Names:    rawNames,
		Groups:   rawGroups,
		IsActive: sampleSource.IsActive,
	})

	return mapErrNotFound(err)
}

func (r *SampleSourceRepository) DeleteSampleSource(ctx context.Context,
	sampleSource *models.SampleSource) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteSampleSource(ctx, sampleSource.ID)

	return mapExecRows(rows, err)
}
