package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type SequencerRepository struct {
	DB db.Database
}

func NewSequencerRepo(db db.Database) *SequencerRepository {
	return &SequencerRepository{DB: db}
}

func (r *SequencerRepository) toDomain(sqlcModel sqlc.Sequencer) models.Sequencer {
	return models.Sequencer{
		ID:       sqlcModel.ID,
		Brand:    sqlcModel.Brand,
		Model:    sqlcModel.Model,
		IsActive: sqlcModel.IsActive,
	}
}

func (r *SequencerRepository) GetSequencers(ctx context.Context) (
	[]models.Sequencer, error) {
	queries := r.DB.Queries()

	sqlcSequencers, err := queries.GetSequencers(ctx)
	if err != nil {
		return nil, err
	}

	sequencers := toDomainSlice(sqlcSequencers, r.toDomain)
	return sequencers, nil
}

func (r *SequencerRepository) GetActiveSequencers(ctx context.Context) (
	[]models.Sequencer, error) {
	queries := r.DB.Queries()

	sqlcSequencers, err := queries.GetActiveSequencers(ctx)
	if err != nil {
		return nil, err
	}

	sequencers := toDomainSlice(sqlcSequencers, r.toDomain)
	return sequencers, nil
}

func (r *SequencerRepository) GetSequencerByID(ctx context.Context,
	ID uuid.UUID) (*models.Sequencer, error) {
	queries := r.DB.Queries()

	sqlcSequencer, err := queries.GetSequencerByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	sequencer := r.toDomain(sqlcSequencer)
	return &sequencer, nil
}

func (r *SequencerRepository) GetSequencersByBrandOrModel(ctx context.Context,
	input string) ([]models.Sequencer, error) {
	queries := r.DB.Queries()

	sqlcSequencers, err := queries.GetSequencersByBrandOrModel(ctx, input)
	if err != nil {
		return nil, err
	}

	sequencers := toDomainSlice(sqlcSequencers, r.toDomain)
	return sequencers, nil
}

func (r *SequencerRepository) GetSequencerDuplicate(ctx context.Context,
	model string, ID uuid.UUID) (*models.Sequencer, error) {
	queries := r.DB.Queries()

	sqlcSequencer, err := queries.GetSequencerDuplicate(ctx,
		sqlc.GetSequencerDuplicateParams{
			Model: model, ExcludeID: nullUUID(ID),
		})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	sequencer := r.toDomain(sqlcSequencer)
	return &sequencer, nil
}

func (r *SequencerRepository) CreateSequencer(ctx context.Context,
	sequencer *models.Sequencer) error {
	queries := r.DB.Queries()

	created, err := queries.CreateSequencer(ctx, sqlc.CreateSequencerParams{
		Brand:    sequencer.Brand,
		Model:    sequencer.Model,
		IsActive: sequencer.IsActive,
	})
	if err != nil {
		return err
	}

	sequencer.ID = created.ID

	return nil
}

func (r *SequencerRepository) UpdateSequencer(ctx context.Context,
	sequencer *models.Sequencer) error {
	queries := r.DB.Queries()

	_, err := queries.UpdateSequencer(ctx, sqlc.UpdateSequencerParams{
		ID:       sequencer.ID,
		Brand:    sequencer.Brand,
		Model:    sequencer.Model,
		IsActive: sequencer.IsActive,
	})

	return mapErrNotFound(err)
}

func (r *SequencerRepository) DeleteSequencer(ctx context.Context,
	sequencer *models.Sequencer) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteSequencer(ctx, sequencer.ID)

	return mapExecRows(rows, err)
}
