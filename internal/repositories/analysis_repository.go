package repositories

import (
	"context"
	"encoding/json"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"gorm.io/datatypes"
)

type AnalysisRepository interface {
	GetAnalyses(ctx context.Context, userID uuid.UUID,
		filter models.AnalysisFilter, limit, offset int) (
		[]models.Analysis, int64, error)
	GetAnalysesByIDs(ctx context.Context, analysisIDs []uuid.UUID,
		userID uuid.UUID) ([]models.Analysis, error)
	GetDashboardAnalyses(ctx context.Context) ([]models.Analysis, error)
	CountAnalysesBySample(ctx context.Context, sampleID uuid.UUID) (int64,
		error)
	GetAnalysisByID(ctx context.Context, analysisID uuid.UUID) (
		*models.Analysis, error)
	CreateAnalysis(ctx context.Context, analysis *models.Analysis) error
	CreateBatchAnalyses(ctx context.Context, analyses []models.Analysis) error
	UpdateAnalysis(ctx context.Context, analysis *models.Analysis) error
	UpdateSample(ctx context.Context, sample *models.Sample) error
	DeleteAnalysis(ctx context.Context, analysis *models.Analysis) error
}

type analysisRepo struct {
	DB db.Database
}

func NewAnalysisRepository(db db.Database) AnalysisRepository {
	return &analysisRepo{
		DB: db,
	}
}

func (r *analysisRepo) toDomainBase(a sqlc.Analysis) models.Analysis {
	return models.Analysis{
		ID:             a.ID,
		Type:           models.AnalysisType(a.Type),
		Status:         models.AnalysisStatus(a.Status),
		Step:           models.AnalysisStep(a.Step),
		TaskID:         textToPtr(a.TaskID),
		FastQC1:        textToPtr(a.Fastqc1),
		FastQC2:        textToPtr(a.Fastqc2),
		Metrics:        datatypes.JSON(a.Metrics),
		ResultsZipPath: textToPtr(a.ResultsZipPath),
		ErrorMessage:   textToPtr(a.ErrorMessage),
		StartedAt:      timestamptzToPtr(a.StartedAt),
		FinishedAt:     timestamptzToPtr(a.FinishedAt),
		CreatedAt:      a.CreatedAt.Time,
		UpdatedAt:      a.UpdatedAt.Time,
		SampleID:       a.SampleID,
		UserID:         a.UserID,
	}
}

func (r *analysisRepo) sampleFromSQLC(s sqlc.Sample) models.Sample {
	var gender *models.Gender
	if s.Gender.Valid {
		g := models.Gender(s.Gender.String)
		gender = &g
	}

	return models.Sample{
		ID:              s.ID,
		OriginCode:      s.OriginCode,
		CollectionDate:  s.CollectionDate.Time,
		RunNumber:       s.RunNumber,
		RunDate:         s.RunDate.Time,
		City:            s.City,
		Gender:          gender,
		DateOfBirth:     timestamptzToPtr(s.DateOfBirth),
		InNetwork:       s.InNetwork,
		CreatedAt:       s.CreatedAt.Time,
		UpdatedAt:       s.UpdatedAt.Time,
		Fastq1:          textToPtr(s.Fastq1),
		Fastq2:          textToPtr(s.Fastq2),
		Fasta:           textToPtr(s.Fasta),
		CountryID:       uint(s.CountryID),
		UserID:          s.UserID,
		OriginID:        s.OriginID,
		SampleSourceID:  s.SampleSourceID,
		MicroorganismID: s.MicroorganismID,
		SequencerID:     s.SequencerID,
		LaboratoryID:    s.LaboratoryID,
		HealthServiceID: s.HealthServiceID,
	}
}

func (r *analysisRepo) metricsJSON(m datatypes.JSON) json.RawMessage {
	if len(m) == 0 {
		return json.RawMessage("{}")
	}

	return json.RawMessage(m)
}

func (r *analysisRepo) createParams(
	analysis *models.Analysis) sqlc.CreateAnalysisParams {
	status := string(analysis.Status)
	if status == "" {
		status = string(models.AnalysisStatusPending)
	}

	return sqlc.CreateAnalysisParams{
		ID:             nullUUID(analysis.ID),
		Type:           string(analysis.Type),
		Status:         status,
		Step:           string(analysis.Step),
		TaskID:         nullTextPtr(analysis.TaskID),
		Fastqc1:        nullTextPtr(analysis.FastQC1),
		Fastqc2:        nullTextPtr(analysis.FastQC2),
		Metrics:        r.metricsJSON(analysis.Metrics),
		ResultsZipPath: nullTextPtr(analysis.ResultsZipPath),
		ErrorMessage:   nullTextPtr(analysis.ErrorMessage),
		StartedAt:      nullTimestamptzPtr(analysis.StartedAt),
		FinishedAt:     nullTimestamptzPtr(analysis.FinishedAt),
		UserID:         analysis.UserID,
		SampleID:       analysis.SampleID,
	}
}

func (r *analysisRepo) GetAnalyses(ctx context.Context, userID uuid.UUID,
	filter models.AnalysisFilter, limit, offset int) (
	[]models.Analysis, int64, error) {
	queries := r.DB.Queries()
	var total int64

	username := ""
	if userID == uuid.Nil {
		username = filter.Username
	}

	if limit > 0 {
		count, err := queries.CountAnalyses(ctx, sqlc.CountAnalysesParams{
			OriginCode: nullText(filter.OriginCode),
			Type:       nullText(string(filter.Type)),
			UserID:     nullUUID(userID),
			Username:   nullText(username),
		})
		if err != nil {
			return nil, 0, err
		}
		total = count
	}

	rows, err := queries.GetAnalyses(ctx, sqlc.GetAnalysesParams{
		OriginCode: nullText(filter.OriginCode),
		Type:       nullText(string(filter.Type)),
		UserID:     nullUUID(userID),
		Username:   nullText(username),
		PageOffset: nullInt4(offset),
		PageLimit:  nullInt4(limit),
	})
	if err != nil {
		return nil, 0, err
	}

	analyses := toDomainSlice(rows, func(row sqlc.GetAnalysesRow) models.Analysis {
		analysis := r.toDomainBase(row.Analysis)
		analysis.Sample = models.Sample{
			ID:         row.Analysis.SampleID,
			OriginCode: row.OriginCode,
		}
		analysis.User = models.User{
			ID:       row.Analysis.UserID,
			Username: row.Username,
		}
		return analysis
	})

	return analyses, total, nil
}

func (r *analysisRepo) GetAnalysesByIDs(ctx context.Context,
	analysisIDs []uuid.UUID, userID uuid.UUID) ([]models.Analysis, error) {
	if len(analysisIDs) == 0 {
		return []models.Analysis{}, nil
	}

	queries := r.DB.Queries()

	rows, err := queries.GetAnalysesByIDs(ctx, sqlc.GetAnalysesByIDsParams{
		Ids:    analysisIDs,
		UserID: nullUUID(userID),
	})
	if err != nil {
		return nil, err
	}

	return toDomainSlice(rows, func(row sqlc.GetAnalysesByIDsRow) models.Analysis {
		analysis := r.toDomainBase(row.Analysis)
		analysis.Sample = models.Sample{
			ID:         row.Analysis.SampleID,
			OriginCode: row.OriginCode,
		}
		analysis.User = models.User{
			ID:       row.Analysis.UserID,
			Username: row.Username,
		}
		return analysis
	}), nil
}

func (r *analysisRepo) GetDashboardAnalyses(ctx context.Context) (
	[]models.Analysis, error) {
	queries := r.DB.Queries()

	rows, err := queries.GetDashboardAnalyses(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(rows,
		func(row sqlc.GetDashboardAnalysesRow) (models.Analysis, error) {
			sampleSourceNames, err := fromJSON(row.SampleSourceNames)
			if err != nil {
				return models.Analysis{}, err
			}

			analysis := r.toDomainBase(row.Analysis)
			sample := r.sampleFromSQLC(row.Sample)
			sample.SampleSource = models.SampleSource{
				ID:    row.Sample.SampleSourceID,
				Names: sampleSourceNames,
			}
			analysis.Sample = sample

			return analysis, nil
		})
}

func (r *analysisRepo) CountAnalysesBySample(ctx context.Context,
	sampleID uuid.UUID) (int64, error) {
	queries := r.DB.Queries()

	return queries.CountAnalysesBySampleID(ctx, sampleID)
}

func (r *analysisRepo) GetAnalysisByID(ctx context.Context,
	analysisID uuid.UUID) (*models.Analysis, error) {
	queries := r.DB.Queries()

	row, err := queries.GetAnalysisByID(ctx, analysisID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	analysis := r.toDomainBase(row.Analysis)
	analysis.Sample = r.sampleFromSQLC(row.Sample)
	analysis.User = models.User{
		ID:       row.Analysis.UserID,
		Username: row.Username,
		Name:     row.UserName,
		Email:    row.UserEmail,
		Language: row.UserLanguage,
	}

	return &analysis, nil
}

func (r *analysisRepo) CreateAnalysis(ctx context.Context,
	analysis *models.Analysis) error {
	queries := r.DB.Queries()

	created, err := queries.CreateAnalysis(ctx, r.createParams(analysis))
	if err != nil {
		return err
	}

	analysis.ID = created.ID
	analysis.Status = models.AnalysisStatus(created.Status)
	analysis.CreatedAt = created.CreatedAt.Time
	analysis.UpdatedAt = created.UpdatedAt.Time

	return nil
}

func (r *analysisRepo) CreateBatchAnalyses(ctx context.Context,
	analyses []models.Analysis) error {
	return r.DB.WithTx(ctx, func(q *sqlc.Queries) error {
		for i := range analyses {
			created, err := q.CreateAnalysis(ctx, r.createParams(&analyses[i]))
			if err != nil {
				return err
			}

			analyses[i].ID = created.ID
			analyses[i].Status = models.AnalysisStatus(created.Status)
			analyses[i].CreatedAt = created.CreatedAt.Time
			analyses[i].UpdatedAt = created.UpdatedAt.Time
		}

		return nil
	})
}

func (r *analysisRepo) UpdateAnalysis(ctx context.Context,
	analysis *models.Analysis) error {
	queries := r.DB.Queries()

	updated, err := queries.UpdateAnalysis(ctx, sqlc.UpdateAnalysisParams{
		ID:             analysis.ID,
		Type:           string(analysis.Type),
		Status:         string(analysis.Status),
		Step:           string(analysis.Step),
		TaskID:         nullTextPtr(analysis.TaskID),
		Fastqc1:        nullTextPtr(analysis.FastQC1),
		Fastqc2:        nullTextPtr(analysis.FastQC2),
		Metrics:        r.metricsJSON(analysis.Metrics),
		ResultsZipPath: nullTextPtr(analysis.ResultsZipPath),
		ErrorMessage:   nullTextPtr(analysis.ErrorMessage),
		StartedAt:      nullTimestamptzPtr(analysis.StartedAt),
		FinishedAt:     nullTimestamptzPtr(analysis.FinishedAt),
		UserID:         analysis.UserID,
		SampleID:       analysis.SampleID,
	})
	if err != nil {
		return mapErrNotFound(err)
	}

	analysis.UpdatedAt = updated.UpdatedAt.Time

	return nil
}

func (r *analysisRepo) UpdateSample(ctx context.Context,
	sample *models.Sample) error {
	queries := r.DB.Queries()

	var gender pgtype.Text
	if sample.Gender != nil {
		gender = pgtype.Text{String: string(*sample.Gender), Valid: true}
	}

	updated, err := queries.UpdateSample(ctx, sqlc.UpdateSampleParams{
		ID:              sample.ID,
		OriginCode:      sample.OriginCode,
		CollectionDate:  pgtype.Timestamptz{Time: sample.CollectionDate, Valid: true},
		RunNumber:       sample.RunNumber,
		RunDate:         pgtype.Timestamptz{Time: sample.RunDate, Valid: true},
		City:            sample.City,
		Gender:          gender,
		DateOfBirth:     nullTimestamptzPtr(sample.DateOfBirth),
		InNetwork:       sample.InNetwork,
		Fastq1:          nullTextPtr(sample.Fastq1),
		Fastq2:          nullTextPtr(sample.Fastq2),
		Fasta:           nullTextPtr(sample.Fasta),
		UserID:          sample.UserID,
		CountryID:       int64(sample.CountryID),
		OriginID:        sample.OriginID,
		SampleSourceID:  sample.SampleSourceID,
		MicroorganismID: sample.MicroorganismID,
		SequencerID:     sample.SequencerID,
		LaboratoryID:    sample.LaboratoryID,
		HealthServiceID: sample.HealthServiceID,
	})
	if err != nil {
		return mapErrNotFound(err)
	}

	sample.UpdatedAt = updated.UpdatedAt.Time

	return nil
}

func (r *analysisRepo) DeleteAnalysis(ctx context.Context,
	analysis *models.Analysis) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteAnalysis(ctx, analysis.ID)

	return mapExecRows(rows, err)
}
