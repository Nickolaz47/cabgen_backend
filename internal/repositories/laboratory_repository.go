package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type LaboratoryRepository struct {
	DB db.Database
}

func NewLaboratoryRepo(db db.Database) *LaboratoryRepository {
	return &LaboratoryRepository{DB: db}
}

func (r *LaboratoryRepository) toDomain(sqlcModel sqlc.Laboratory) models.Laboratory {
	return models.Laboratory{
		ID:           sqlcModel.ID,
		Name:         sqlcModel.Name,
		Abbreviation: sqlcModel.Abbreviation,
		IsActive:     sqlcModel.IsActive,
	}
}

func (r *LaboratoryRepository) GetLaboratories(
	ctx context.Context) ([]models.Laboratory, error) {
	queries := r.DB.Queries()

	sqlcLabs, err := queries.GetLaboratories(ctx)
	if err != nil {
		return nil, err
	}

	labs := toDomainSlice(sqlcLabs, r.toDomain)
	return labs, nil
}

func (r *LaboratoryRepository) GetActiveLaboratories(
	ctx context.Context) ([]models.Laboratory, error) {
	queries := r.DB.Queries()

	sqlcLabs, err := queries.GetActiveLaboratories(ctx)
	if err != nil {
		return nil, err
	}

	labs := toDomainSlice(sqlcLabs, r.toDomain)
	return labs, nil
}

func (r *LaboratoryRepository) GetLaboratoryByID(
	ctx context.Context, ID uuid.UUID) (*models.Laboratory, error) {
	queries := r.DB.Queries()

	sqlcLab, err := queries.GetLaboratoryByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	lab := r.toDomain(sqlcLab)
	return &lab, nil
}

func (r *LaboratoryRepository) GetLaboratoriesByNameOrAbbreviation(
	ctx context.Context, input string) ([]models.Laboratory, error) {
	queries := r.DB.Queries()

	sqlcLabs, err := queries.GetLaboratoriesByNameOrAbbreviation(ctx, input)
	if err != nil {
		return nil, err
	}

	labs := toDomainSlice(sqlcLabs, r.toDomain)
	return labs, nil
}

func (r *LaboratoryRepository) GetLaboratoryDuplicate(ctx context.Context,
	name string, ID uuid.UUID) (*models.Laboratory, error) {
	queries := r.DB.Queries()

	sqlcLab, err := queries.GetLaboratoryDuplicate(ctx,
		sqlc.GetLaboratoryDuplicateParams{Name: name, ExcludeID: nullUUID(ID)})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	lab := r.toDomain(sqlcLab)
	return &lab, nil
}

func (r *LaboratoryRepository) CreateLaboratory(ctx context.Context,
	lab *models.Laboratory) error {
	queries := r.DB.Queries()

	created, err := queries.CreateLaboratory(ctx, sqlc.CreateLaboratoryParams{
		Name: lab.Name, Abbreviation: lab.Abbreviation, IsActive: lab.IsActive,
	})
	if err != nil {
		return err
	}

	lab.ID = created.ID

	return nil
}

func (r *LaboratoryRepository) UpdateLaboratory(ctx context.Context,
	lab *models.Laboratory) error {
	queries := r.DB.Queries()

	_, err := queries.UpdateLaboratory(ctx, sqlc.UpdateLaboratoryParams{
		ID:   lab.ID,
		Name: lab.Name, Abbreviation: lab.Abbreviation, IsActive: lab.IsActive,
	})

	return mapErrNotFound(err)
}

func (r *LaboratoryRepository) DeleteLaboratory(ctx context.Context,
	lab *models.Laboratory) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteLaboratory(ctx, lab.ID)

	return mapExecRows(rows, err)
}
