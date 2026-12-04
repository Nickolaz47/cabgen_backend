package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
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

type sampleSourceRepo struct {
	DB db.Database
}

func NewSampleSourceRepo(db db.Database) SampleSourceRepository {
	return &sampleSourceRepo{DB: db}
}

func (r *sampleSourceRepo) toDomain(sqlcModel sqlc.SampleSource,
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

func (r *sampleSourceRepo) toDomainSlice(sqlcModels []sqlc.SampleSource,
) ([]models.SampleSource, error) {
	sampleSources := make([]models.SampleSource, len(sqlcModels))
	for i, model := range sqlcModels {
		sampleSource, err := r.toDomain(model)
		if err != nil {
			return nil, err
		}
		sampleSources[i] = sampleSource
	}

	return sampleSources, nil
}

func (r *sampleSourceRepo) GetSampleSources(ctx context.Context) (
	[]models.SampleSource, error) {
	queries := r.DB.Queries()

	sqlcSampleSources, err := queries.GetSampleSources(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomainSlice(sqlcSampleSources)
}

func (r *sampleSourceRepo) GetActiveSampleSources(ctx context.Context) (
	[]models.SampleSource, error) {
	queries := r.DB.Queries()

	sqlcSampleSources, err := queries.GetActiveSampleSources(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomainSlice(sqlcSampleSources)
}

func (r *sampleSourceRepo) GetSampleSourceByID(ctx context.Context,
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

func (r *sampleSourceRepo) GetSampleSourcesByNameOrGroup(ctx context.Context,
	input, lang string) ([]models.SampleSource, error) {
	queries := r.DB.Queries()

	sqlcSampleSources, err := queries.GetSampleSourcesByNameOrGroup(ctx,
		sqlc.GetSampleSourcesByNameOrGroupParams{Lang: lang, Input: input})
	if err != nil {
		return nil, err
	}

	return r.toDomainSlice(sqlcSampleSources)
}

func (r *sampleSourceRepo) GetSampleSourceDuplicate(ctx context.Context,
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

func (r *sampleSourceRepo) CreateSampleSource(ctx context.Context,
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

func (r *sampleSourceRepo) UpdateSampleSource(ctx context.Context,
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

func (r *sampleSourceRepo) DeleteSampleSource(ctx context.Context,
	sampleSource *models.SampleSource) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteSampleSource(ctx, sampleSource.ID)

	return mapExecRows(rows, err)
}
