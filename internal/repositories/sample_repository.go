package repositories

import (
	"context"
	"encoding/json"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type SampleRepository interface {
	GetSamples(ctx context.Context, input string,
		userID uuid.UUID, limit, offset int) ([]models.Sample, int64,
		error)
	GetSampleByID(ctx context.Context, ID uuid.UUID) (*models.Sample, error)
	CreateSample(ctx context.Context, sample *models.Sample) error
	CreateSamples(ctx context.Context, samples []models.Sample) error
	UpdateSample(ctx context.Context, sample *models.Sample) error
	DeleteSample(ctx context.Context, sample *models.Sample) error
}

type sampleRepo struct {
	DB db.Database
}

func NewSampleRepo(db db.Database) SampleRepository {
	return &sampleRepo{DB: db}
}

type sampleAssociations struct {
	Username             string
	CountryCode          string
	OriginNames          json.RawMessage
	SampleSourceNames    json.RawMessage
	MicroorganismSpecies string
	MicroorganismVariety json.RawMessage
	SequencerBrand       string
	LaboratoryName       string
	HealthServiceName    string
}

func (r *sampleRepo) toDomain(s sqlc.Sample, assoc sampleAssociations) (
	models.Sample, error) {
	originNames, err := fromJSON(assoc.OriginNames)
	if err != nil {
		return models.Sample{}, err
	}

	sampleSourceNames, err := fromJSON(assoc.SampleSourceNames)
	if err != nil {
		return models.Sample{}, err
	}

	microVariety, err := fromJSON(assoc.MicroorganismVariety)
	if err != nil {
		return models.Sample{}, err
	}

	var gender *models.Gender
	if s.Gender.Valid {
		g := models.Gender(s.Gender.String)
		gender = &g
	}

	countryID := uint(s.CountryID)

	return models.Sample{
		ID:             s.ID,
		OriginCode:     s.OriginCode,
		CollectionDate: s.CollectionDate.Time,
		RunNumber:      s.RunNumber,
		RunDate:        s.RunDate.Time,
		City:           s.City,
		Gender:         gender,
		DateOfBirth:    timestamptzToPtr(s.DateOfBirth),
		InNetwork:      s.InNetwork,
		CreatedAt:      s.CreatedAt.Time,
		UpdatedAt:      s.UpdatedAt.Time,
		Fastq1:         textToPtr(s.Fastq1),
		Fastq2:         textToPtr(s.Fastq2),
		Fasta:          textToPtr(s.Fasta),
		CountryID:      countryID,
		Country: models.Country{
			ID:   countryID,
			Code: assoc.CountryCode,
		},
		UserID: s.UserID,
		User: models.User{
			ID:       s.UserID,
			Username: assoc.Username,
		},
		OriginID: s.OriginID,
		Origin: models.Origin{
			ID:    s.OriginID,
			Names: originNames,
		},
		SampleSourceID: s.SampleSourceID,
		SampleSource: models.SampleSource{
			ID:    s.SampleSourceID,
			Names: sampleSourceNames,
		},
		MicroorganismID: s.MicroorganismID,
		Microorganism: models.Microorganism{
			ID:      s.MicroorganismID,
			Species: assoc.MicroorganismSpecies,
			Variety: microVariety,
		},
		SequencerID: s.SequencerID,
		Sequencer: models.Sequencer{
			ID:    s.SequencerID,
			Brand: assoc.SequencerBrand,
		},
		LaboratoryID: s.LaboratoryID,
		Laboratory: models.Laboratory{
			ID:   s.LaboratoryID,
			Name: assoc.LaboratoryName,
		},
		HealthServiceID: s.HealthServiceID,
		HealthService: models.HealthService{
			ID:   s.HealthServiceID,
			Name: assoc.HealthServiceName,
		},
	}, nil
}

func (r *sampleRepo) genderText(g *models.Gender) pgtype.Text {
	if g == nil {
		return pgtype.Text{Valid: false}
	}

	return pgtype.Text{String: string(*g), Valid: true}
}

func (r *sampleRepo) createParams(
	sample *models.Sample) sqlc.CreateSampleParams {
	return sqlc.CreateSampleParams{
		ID:              nullUUID(sample.ID),
		OriginCode:      sample.OriginCode,
		CollectionDate:  pgtype.Timestamptz{Time: sample.CollectionDate, Valid: true},
		RunNumber:       sample.RunNumber,
		RunDate:         pgtype.Timestamptz{Time: sample.RunDate, Valid: true},
		City:            sample.City,
		Gender:          r.genderText(sample.Gender),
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
	}
}

func (r *sampleRepo) GetSamples(ctx context.Context, input string,
	userID uuid.UUID, limit, offset int) ([]models.Sample, int64, error) {
	queries := r.DB.Queries()
	var total int64

	if limit > 0 {
		count, err := queries.CountSamples(ctx, sqlc.CountSamplesParams{
			Input:  nullText(input),
			UserID: nullUUID(userID),
		})
		if err != nil {
			return nil, 0, err
		}
		total = count
	}

	rows, err := queries.GetSamples(ctx, sqlc.GetSamplesParams{
		Input:      nullText(input),
		UserID:     nullUUID(userID),
		PageLimit:  nullInt4(limit),
		PageOffset: nullInt4(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	samples, err := toDomainSliceErr(rows,
		func(row sqlc.GetSamplesRow) (models.Sample, error) {
			return r.toDomain(row.Sample, sampleAssociations{
				Username:             row.Username,
				CountryCode:          row.CountryCode,
				OriginNames:          row.OriginNames,
				SampleSourceNames:    row.SampleSourceNames,
				MicroorganismSpecies: row.MicroorganismSpecies,
				MicroorganismVariety: row.MicroorganismVariety,
				SequencerBrand:       row.SequencerBrand,
				LaboratoryName:       row.LaboratoryName,
				HealthServiceName:    row.HealthServiceName,
			})
		})
	if err != nil {
		return nil, 0, err
	}

	return samples, total, nil
}

func (r *sampleRepo) GetSampleByID(ctx context.Context,
	ID uuid.UUID) (*models.Sample, error) {
	queries := r.DB.Queries()

	row, err := queries.GetSampleByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	sample, err := r.toDomain(row.Sample, sampleAssociations{
		Username:             row.Username,
		CountryCode:          row.CountryCode,
		OriginNames:          row.OriginNames,
		SampleSourceNames:    row.SampleSourceNames,
		MicroorganismSpecies: row.MicroorganismSpecies,
		MicroorganismVariety: row.MicroorganismVariety,
		SequencerBrand:       row.SequencerBrand,
		LaboratoryName:       row.LaboratoryName,
		HealthServiceName:    row.HealthServiceName,
	})
	if err != nil {
		return nil, err
	}

	return &sample, nil
}

func (r *sampleRepo) CreateSample(ctx context.Context,
	sample *models.Sample) error {
	queries := r.DB.Queries()

	created, err := queries.CreateSample(ctx, r.createParams(sample))
	if err != nil {
		return err
	}

	sample.ID = created.ID
	sample.CreatedAt = created.CreatedAt.Time
	sample.UpdatedAt = created.UpdatedAt.Time

	return nil
}

func (r *sampleRepo) CreateSamples(ctx context.Context,
	samples []models.Sample) error {
	return r.DB.WithTx(ctx, func(q *sqlc.Queries) error {
		for i := range samples {
			created, err := q.CreateSample(ctx, r.createParams(&samples[i]))
			if err != nil {
				return err
			}

			samples[i].ID = created.ID
			samples[i].CreatedAt = created.CreatedAt.Time
			samples[i].UpdatedAt = created.UpdatedAt.Time
		}

		return nil
	})
}

func (r *sampleRepo) UpdateSample(ctx context.Context,
	sample *models.Sample) error {
	queries := r.DB.Queries()

	updated, err := queries.UpdateSample(ctx, sqlc.UpdateSampleParams{
		ID:              sample.ID,
		OriginCode:      sample.OriginCode,
		CollectionDate:  pgtype.Timestamptz{Time: sample.CollectionDate, Valid: true},
		RunNumber:       sample.RunNumber,
		RunDate:         pgtype.Timestamptz{Time: sample.RunDate, Valid: true},
		City:            sample.City,
		Gender:          r.genderText(sample.Gender),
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

func (r *sampleRepo) DeleteSample(ctx context.Context,
	sample *models.Sample) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteSample(ctx, sample.ID)

	return mapExecRows(rows, err)
}
