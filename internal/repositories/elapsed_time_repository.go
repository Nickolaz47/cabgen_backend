package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type ElapsedTimeRepository struct {
	DB db.Database
}

func NewElapsedTimeRepository(db db.Database) *ElapsedTimeRepository {
	return &ElapsedTimeRepository{DB: db}
}

func (r *ElapsedTimeRepository) toDomain(
	sqlcModel sqlc.ElapsedTime) models.ElapsedTime {
	return models.ElapsedTime{
		ID:         sqlcModel.ID,
		Step:       models.AnalysisStep(sqlcModel.Step),
		Duration:   sqlcModel.Duration,
		AnalysisID: uuidToPtr(sqlcModel.AnalysisID),
	}
}

func (r *ElapsedTimeRepository) GetElapsedTimes(ctx context.Context) (
	[]models.ElapsedTime, error) {
	queries := r.DB.Queries()

	sqlcElapsedTimes, err := queries.GetElapsedTimes(ctx)
	if err != nil {
		return nil, err
	}

	elapsedTimes := toDomainSlice(sqlcElapsedTimes, r.toDomain)
	return elapsedTimes, nil
}

func (r *ElapsedTimeRepository) GetElapsedTimesByStep(ctx context.Context,
	step models.AnalysisStep) ([]models.ElapsedTime, error) {
	queries := r.DB.Queries()

	sqlcElapsedTimes, err := queries.GetElapsedTimesByStep(ctx, string(step))
	if err != nil {
		return nil, err
	}

	elapsedTimes := toDomainSlice(sqlcElapsedTimes, r.toDomain)
	return elapsedTimes, nil
}

func (r *ElapsedTimeRepository) GetElapsedTimesByAnalysisID(ctx context.Context,
	analysisID uuid.UUID) ([]models.ElapsedTime, error) {
	queries := r.DB.Queries()

	sqlcElapsedTimes, err := queries.GetElapsedTimesByAnalysisID(ctx,
		nullUUID(analysisID))
	if err != nil {
		return nil, err
	}

	elapsedTimes := toDomainSlice(sqlcElapsedTimes, r.toDomain)
	return elapsedTimes, nil
}

func (r *ElapsedTimeRepository) GetElapsedTimeByID(ctx context.Context,
	id uuid.UUID) (*models.ElapsedTime, error) {
	queries := r.DB.Queries()

	row, err := queries.GetElapsedTimeByID(ctx, id)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	elapsedTime := r.toDomain(row)
	return &elapsedTime, nil
}

func (r *ElapsedTimeRepository) GetTotalElapsedTimeByAnalysisID(
	ctx context.Context, analysisID uuid.UUID) (int64, error) {
	queries := r.DB.Queries()

	total, err := queries.GetTotalElapsedTimeByAnalysisID(ctx,
		nullUUID(analysisID))
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (r *ElapsedTimeRepository) GetElapsedTimeStatsByStep(
	ctx context.Context, step models.AnalysisStep) ([]models.StepElapsedTime,
	error) {
	queries := r.DB.Queries()

	rows, err := queries.GetElapsedTimeStatsByStep(ctx,
		nullText(string(step)))
	if err != nil {
		return nil, err
	}

	stats := make([]models.StepElapsedTime, len(rows))
	for i, row := range rows {
		stats[i] = models.StepElapsedTime{
			Step:            models.AnalysisStep(row.Step),
			TotalRuns:       row.TotalRuns,
			AverageDuration: row.AvgDuration,
			MinDuration:     row.MinDuration,
			MaxDuration:     row.MaxDuration,
			P50Duration:     row.P50Duration,
			P95Duration:     row.P95Duration,
			P99Duration:     row.P99Duration,
		}
	}

	return stats, nil
}

func (r *ElapsedTimeRepository) CreateElapsedTime(ctx context.Context,
	elapsedTime *models.ElapsedTime) error {
	queries := r.DB.Queries()

	created, err := queries.CreateElapsedTime(ctx, sqlc.CreateElapsedTimeParams{
		Step:       string(elapsedTime.Step),
		Duration:   elapsedTime.Duration,
		AnalysisID: nullUUIDPtr(elapsedTime.AnalysisID),
	})
	if err != nil {
		return err
	}

	elapsedTime.ID = created.ID

	return nil
}

func (r *ElapsedTimeRepository) UpdateElapsedTime(ctx context.Context,
	elapsedTime *models.ElapsedTime) error {
	queries := r.DB.Queries()

	_, err := queries.UpdateElapsedTime(ctx, sqlc.UpdateElapsedTimeParams{
		ID:         elapsedTime.ID,
		Step:       string(elapsedTime.Step),
		Duration:   elapsedTime.Duration,
		AnalysisID: nullUUIDPtr(elapsedTime.AnalysisID),
	})

	return mapErrNotFound(err)
}

func (r *ElapsedTimeRepository) DeleteElapsedTime(ctx context.Context,
	elapsedTime *models.ElapsedTime) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteElapsedTime(ctx, elapsedTime.ID)

	return mapExecRows(rows, err)
}
