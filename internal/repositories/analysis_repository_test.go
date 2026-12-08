package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/datatypes"
)

const analysesMigrationsDir = "../migrations"

func newAnalysisTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), analysesMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedAnalysis(t *testing.T, database db.Database, analysis models.Analysis) {
	t.Helper()

	metrics := "{}"
	if len(analysis.Metrics) > 0 {
		metrics = string(analysis.Metrics)
	}

	status := string(analysis.Status)
	if status == "" {
		status = string(models.AnalysisStatusPending)
	}

	createdAt := analysis.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO analyses (
			id, type, status, step, task_id, fastqc1, fastqc2, metrics,
			results_zip_path, error_message, started_at, finished_at,
			user_id, sample_id, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12,
			$13, $14, $15, $15
		)`,
		analysis.ID, string(analysis.Type), status, string(analysis.Step),
		analysis.TaskID, analysis.FastQC1, analysis.FastQC2, metrics,
		analysis.ResultsZipPath, analysis.ErrorMessage,
		analysis.StartedAt, analysis.FinishedAt,
		analysis.UserID, analysis.SampleID, createdAt)
	if err != nil {
		t.Fatalf("failed to seed analysis: %v", err)
	}
}

func dropAnalysesTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS analyses CASCADE")
	if err != nil {
		t.Fatalf("failed to drop analyses table: %v", err)
	}
}

func seedAnalysisWithSample(t *testing.T, database db.Database) (
	models.Sample, models.Analysis) {
	t.Helper()

	sample := testmodels.CreateMockSample()
	seedSampleDeps(t, database, &sample)
	seedSample(t, database, sample, time.Now().UTC())

	analysis := testmodels.CreateMockAnalysis()
	analysis.ID = uuid.Must(uuid.NewV7())
	analysis.SampleID = sample.ID
	analysis.Sample = sample
	analysis.UserID = sample.UserID
	analysis.User = sample.User
	seedAnalysis(t, database, analysis)

	return sample, analysis
}

func TestNewAnalysisRepo(t *testing.T) {
	database := newAnalysisTestDB(t)
	result := repositories.NewAnalysisRepository(database)

	assert.NotEmpty(t, result)
}

func TestGetAnalyses(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Collaborator", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		sample, analysis := seedAnalysisWithSample(t, database)

		result, total, err := repo.GetAnalyses(
			ctx, sample.UserID, models.AnalysisFilter{}, 0, 0)

		assert.NoError(t, err)
		assert.Zero(t, total)
		if assert.Len(t, result, 1) {
			assert.Equal(t, analysis.ID, result[0].ID)
			assert.Equal(t, sample.OriginCode, result[0].Sample.OriginCode)
			assert.Equal(t, sample.User.Username, result[0].User.Username)
		}
	})

	t.Run("Success - Admin", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		result, total, err := repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{}, 0, 0)

		assert.NoError(t, err)
		assert.Zero(t, total)
		assert.Len(t, result, 1)
		assert.Equal(t, analysis.ID, result[0].ID)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		result, total, err := repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{}, 0, 0)

		assert.Empty(t, result)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("Success - Pagination", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		now := time.Now().UTC()
		for i := range 3 {
			a := testmodels.CreateMockAnalysis()
			a.ID = uuid.Must(uuid.NewV7())
			a.SampleID = sample.ID
			a.UserID = sample.UserID
			a.CreatedAt = now.Add(time.Duration(i) * time.Second)
			seedAnalysis(t, database, a)
		}

		result, total, err := repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{}, 2, 0)
		assert.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Equal(t, int64(3), total)

		result, total, err = repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{}, 2, 2)
		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, int64(3), total)

		result, total, err = repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{}, 0, 0)
		assert.NoError(t, err)
		assert.Len(t, result, 3)
		assert.Equal(t, int64(0), total)

		result, total, err = repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{}, 2, 10)
		assert.NoError(t, err)
		assert.Empty(t, result)
		assert.Equal(t, int64(3), total)
	})
}

func TestGetAnalysesFilters(t *testing.T) {
	ctx := context.Background()

	setupFilterData := func(t *testing.T) (db.Database, repositories.AnalysisRepository,
		uuid.UUID, uuid.UUID, models.Analysis, models.Analysis) {
		t.Helper()

		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample1 := testmodels.CreateMockSample()
		sample1.OriginCode = "S123"
		seedSampleDeps(t, database, &sample1)
		seedSample(t, database, sample1, time.Now().UTC())

		adminUser := testmodels.NewAdminLoginUser()
		adminUser.ID = uuid.Must(uuid.NewV7())
		adminUser.CountryID = sample1.CountryID
		seedUser(t, database, adminUser)

		sample2 := sample1
		sample2.ID = uuid.Must(uuid.NewV7())
		sample2.OriginCode = "A456"
		sample2.UserID = adminUser.ID
		seedSample(t, database, sample2, time.Now().UTC().Add(time.Second))

		a1 := testmodels.CreateMockAnalysis()
		a1.ID = uuid.Must(uuid.NewV7())
		a1.Type = models.AnalysisTypeFastQC
		a1.SampleID = sample1.ID
		a1.UserID = sample1.UserID
		seedAnalysis(t, database, a1)

		a2 := testmodels.CreateMockAnalysis()
		a2.ID = uuid.Must(uuid.NewV7())
		a2.Type = models.AnalysisTypeGenome
		a2.SampleID = sample2.ID
		a2.UserID = adminUser.ID
		seedAnalysis(t, database, a2)

		return database, repo, sample1.UserID, adminUser.ID, a1, a2
	}

	t.Run("Collaborator - Filter by OriginCode", func(t *testing.T) {
		_, repo, user1, _, a1, _ := setupFilterData(t)

		result, _, err := repo.GetAnalyses(
			ctx, user1, models.AnalysisFilter{OriginCode: "s12"}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, a1.ID, result[0].ID)
	})

	t.Run("Collaborator - Filter by Type", func(t *testing.T) {
		_, repo, user1, _, a1, _ := setupFilterData(t)

		result, _, err := repo.GetAnalyses(
			ctx, user1, models.AnalysisFilter{Type: models.AnalysisTypeFastQC}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, a1.ID, result[0].ID)
	})

	t.Run("Collaborator - Filter by Username Ignored", func(t *testing.T) {
		_, repo, user1, _, a1, _ := setupFilterData(t)

		result, _, err := repo.GetAnalyses(
			ctx, user1, models.AnalysisFilter{Username: "non-matching-user"}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, a1.ID, result[0].ID)
	})

	t.Run("Admin - Filter by OriginCode", func(t *testing.T) {
		_, repo, _, _, _, a2 := setupFilterData(t)

		result, _, err := repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{OriginCode: "a45"}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, a2.ID, result[0].ID)
	})

	t.Run("Admin - Filter by Type", func(t *testing.T) {
		_, repo, _, _, _, a2 := setupFilterData(t)

		result, _, err := repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{Type: models.AnalysisTypeGenome}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, a2.ID, result[0].ID)
	})

	t.Run("Admin - Filter by Username", func(t *testing.T) {
		_, repo, _, _, _, a2 := setupFilterData(t)

		result, _, err := repo.GetAnalyses(
			ctx, uuid.Nil, models.AnalysisFilter{Username: "admin"}, 0, 0)

		assert.NoError(t, err)
		if assert.Len(t, result, 1) {
			assert.Equal(t, a2.ID, result[0].ID)
		}
	})
}

func TestGetAnalysesByIDs(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Admin and Collaborator Scopes", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample1, a1 := seedAnalysisWithSample(t, database)

		otherUser := testmodels.NewAdminLoginUser()
		otherUser.ID = uuid.Must(uuid.NewV7())
		otherUser.CountryID = sample1.CountryID
		seedUser(t, database, otherUser)

		sample2 := sample1
		sample2.ID = uuid.Must(uuid.NewV7())
		sample2.UserID = otherUser.ID
		seedSample(t, database, sample2, time.Now().UTC().Add(time.Second))

		a2 := testmodels.CreateMockAnalysis()
		a2.ID = uuid.Must(uuid.NewV7())
		a2.SampleID = sample2.ID
		a2.UserID = otherUser.ID
		a2.CreatedAt = time.Now().UTC().Add(time.Second)
		seedAnalysis(t, database, a2)

		adminRes, err := repo.GetAnalysesByIDs(
			ctx, []uuid.UUID{a1.ID, a2.ID}, uuid.Nil)
		assert.NoError(t, err)
		assert.Len(t, adminRes, 2)

		collabRes, err := repo.GetAnalysesByIDs(
			ctx, []uuid.UUID{a1.ID, a2.ID}, sample1.UserID)
		assert.NoError(t, err)
		if assert.Len(t, collabRes, 1) {
			assert.Equal(t, a1.ID, collabRes[0].ID)
		}

		emptyRes, err := repo.GetAnalysesByIDs(ctx, nil, uuid.Nil)
		assert.NoError(t, err)
		assert.Empty(t, emptyRes)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		result, err := repo.GetAnalysesByIDs(
			ctx, []uuid.UUID{uuid.New()}, uuid.Nil)

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestGetAnalysisByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		sample, analysis := seedAnalysisWithSample(t, database)

		result, err := repo.GetAnalysisByID(ctx, analysis.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, result) {
			assert.Equal(t, analysis.ID, result.ID)
			assert.Equal(t, sample.ID, result.Sample.ID)
			assert.Equal(t, sample.OriginCode, result.Sample.OriginCode)
			assert.Equal(t, sample.Fastq1, result.Sample.Fastq1)
			assert.Equal(t, sample.User.Username, result.User.Username)
			assert.Equal(t, sample.User.Name, result.User.Name)
			assert.Equal(t, sample.User.Email, result.User.Email)
			assert.Equal(t, sample.User.Language, result.User.Language)
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		result, err := repo.GetAnalysisByID(ctx, uuid.New())

		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, result)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		result, err := repo.GetAnalysisByID(ctx, uuid.New())

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}

func TestCreateAnalysis(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Pre-set ID", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		analysis := testmodels.CreateMockAnalysis()
		preID := uuid.Must(uuid.NewV7())
		analysis.ID = preID
		analysis.SampleID = sample.ID
		analysis.UserID = sample.UserID

		err := repo.CreateAnalysis(ctx, &analysis)
		assert.NoError(t, err)
		assert.Equal(t, preID, analysis.ID)
		assert.False(t, analysis.CreatedAt.IsZero())
		assert.False(t, analysis.UpdatedAt.IsZero())

		var aType string
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT type FROM analyses WHERE id = $1`,
			analysis.ID).Scan(&aType)
		assert.NoError(t, err)
		assert.Equal(t, string(analysis.Type), aType)
	})

	t.Run("Success - Auto-Generated UUIDv7", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		analysis := models.Analysis{
			Type:     models.AnalysisTypeFastQC,
			Status:   models.AnalysisStatusPending,
			SampleID: sample.ID,
			UserID:   sample.UserID,
		}

		err := repo.CreateAnalysis(ctx, &analysis)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, analysis.ID)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		err := repo.CreateAnalysis(ctx, &models.Analysis{})

		assert.Error(t, err)
	})
}

func TestCreateBatchAnalyses(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		a1 := testmodels.CreateMockAnalysis()
		a1.ID = uuid.Must(uuid.NewV7())
		a1.SampleID = sample.ID
		a1.UserID = sample.UserID

		a2 := testmodels.CreateMockAnalysis()
		a2.ID = uuid.Must(uuid.NewV7())
		a2.SampleID = sample.ID
		a2.UserID = sample.UserID

		err := repo.CreateBatchAnalyses(ctx, []models.Analysis{a1, a2})
		assert.NoError(t, err)

		count, err := repo.CountAnalysesBySample(ctx, sample.ID)
		assert.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("Rollback - Duplicate ID", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		dupID := uuid.Must(uuid.NewV7())
		a1 := testmodels.CreateMockAnalysis()
		a1.ID = dupID
		a1.SampleID = sample.ID
		a1.UserID = sample.UserID

		a2 := a1

		err := repo.CreateBatchAnalyses(ctx, []models.Analysis{a1, a2})
		assert.Error(t, err)

		count, err := repo.CountAnalysesBySample(ctx, sample.ID)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), count)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		err := repo.CreateBatchAnalyses(ctx, []models.Analysis{{}})

		assert.Error(t, err)
	})
}

func TestUpdateAnalysis(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		analysis.Status = models.AnalysisStatusDone
		analysis.Step = models.StepFastQC

		err := repo.UpdateAnalysis(ctx, &analysis)
		assert.NoError(t, err)

		result, err := repo.GetAnalysisByID(ctx, analysis.ID)
		assert.NoError(t, err)
		assert.Equal(t, models.AnalysisStatusDone, result.Status)
		assert.Equal(t, models.StepFastQC, result.Step)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		err := repo.UpdateAnalysis(ctx, &models.Analysis{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		err := repo.UpdateAnalysis(ctx, &models.Analysis{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestAnalysisUpdateSample(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		sample, _ := seedAnalysisWithSample(t, database)

		newFasta := "/new/path/genome.fasta"
		sample.Fasta = &newFasta

		err := repo.UpdateSample(ctx, &sample)
		assert.NoError(t, err)

		var savedFasta string
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT fasta FROM samples WHERE id = $1`,
			sample.ID).Scan(&savedFasta)
		assert.NoError(t, err)
		assert.Equal(t, newFasta, savedFasta)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		err := repo.UpdateSample(ctx, &models.Sample{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropSamplesTable(t, database)

		err := repo.UpdateSample(ctx, &models.Sample{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestDeleteAnalysis(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		err := repo.DeleteAnalysis(ctx, &analysis)
		assert.NoError(t, err)

		result, err := repo.GetAnalysisByID(ctx, analysis.ID)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		err := repo.DeleteAnalysis(ctx, &models.Analysis{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		err := repo.DeleteAnalysis(ctx, &models.Analysis{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestDeleteSampleCascadeAnalyses(t *testing.T) {
	ctx := context.Background()

	database := newAnalysisTestDB(t)
	analysisRepo := repositories.NewAnalysisRepository(database)
	sampleRepo := repositories.NewSampleRepo(database)
	sample, analysis := seedAnalysisWithSample(t, database)

	err := sampleRepo.DeleteSample(ctx, &sample)
	assert.NoError(t, err)

	result, err := analysisRepo.GetAnalysisByID(ctx, analysis.ID)
	assert.ErrorIs(t, err, repositories.ErrNotFound)
	assert.Nil(t, result)
}

func TestGetDashboardAnalyses(t *testing.T) {
	ctx := context.Background()

	newDashboardAnalysis := func(sample models.Sample,
		status models.AnalysisStatus, analysisType models.AnalysisType,
		createdAt time.Time) models.Analysis {
		analysis := testmodels.CreateMockAnalysis()
		analysis.ID = uuid.Must(uuid.NewV7())
		analysis.SampleID = sample.ID
		analysis.UserID = sample.UserID
		analysis.Status = status
		analysis.Type = analysisType
		analysis.CreatedAt = createdAt
		return analysis
	}

	t.Run("Success - Latest DONE analysis per sample", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		sample.InNetwork = true
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		older := newDashboardAnalysis(sample,
			models.AnalysisStatusDone, models.AnalysisTypeGenome,
			time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, older)

		newer := newDashboardAnalysis(sample,
			models.AnalysisStatusDone, models.AnalysisTypeComplete,
			time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, newer)

		analyses, err := repo.GetDashboardAnalyses(ctx)

		assert.NoError(t, err)
		if assert.Len(t, analyses, 1) {
			assert.Equal(t, newer.ID, analyses[0].ID)
			assert.Equal(t, sample.ID, analyses[0].Sample.ID)
			assert.Equal(t, "Aspirated",
				analyses[0].Sample.SampleSource.Names["en"])
		}
	})

	t.Run("Success - Returns all in-network samples", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		firstSample := testmodels.CreateMockSample()
		firstSample.InNetwork = true
		seedSampleDeps(t, database, &firstSample)
		seedSample(t, database, firstSample, time.Now().UTC())

		secondSample := firstSample
		secondSample.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, secondSample, time.Now().UTC().Add(time.Second))

		first := newDashboardAnalysis(firstSample,
			models.AnalysisStatusDone, models.AnalysisTypeGenome,
			time.Date(2024, time.January, 3, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, first)

		second := newDashboardAnalysis(secondSample,
			models.AnalysisStatusDone, models.AnalysisTypeComplete,
			time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, second)

		analyses, err := repo.GetDashboardAnalyses(ctx)

		assert.NoError(t, err)
		if assert.Len(t, analyses, 2) {
			assert.Equal(t, first.ID, analyses[0].ID)
			assert.Equal(t, second.ID, analyses[1].ID)
		}
	})

	t.Run("Success - Empty database", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		analyses, err := repo.GetDashboardAnalyses(ctx)

		assert.NoError(t, err)
		assert.Empty(t, analyses)
	})

	t.Run("Success - Excludes sample outside network", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		sample.InNetwork = false
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		analysis := newDashboardAnalysis(sample,
			models.AnalysisStatusDone, models.AnalysisTypeGenome,
			time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, analysis)

		analyses, err := repo.GetDashboardAnalyses(ctx)

		assert.NoError(t, err)
		assert.Empty(t, analyses)
	})

	t.Run("Success - Excludes statuses other than DONE", func(t *testing.T) {
		statuses := []models.AnalysisStatus{
			models.AnalysisStatusPending,
			models.AnalysisStatusRunning,
			models.AnalysisStatusFailed,
		}

		for _, status := range statuses {
			t.Run(string(status), func(t *testing.T) {
				database := newAnalysisTestDB(t)
				repo := repositories.NewAnalysisRepository(database)

				sample := testmodels.CreateMockSample()
				sample.InNetwork = true
				seedSampleDeps(t, database, &sample)
				seedSample(t, database, sample, time.Now().UTC())

				analysis := newDashboardAnalysis(sample, status,
					models.AnalysisTypeGenome,
					time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC))
				seedAnalysis(t, database, analysis)

				analyses, err := repo.GetDashboardAnalyses(ctx)

				assert.NoError(t, err)
				assert.Empty(t, analyses)
			})
		}
	})

	t.Run("Success - Excludes FASTQC analyses", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		sample.InNetwork = true
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		analysis := newDashboardAnalysis(sample,
			models.AnalysisStatusDone, models.AnalysisTypeFastQC,
			time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, analysis)

		analyses, err := repo.GetDashboardAnalyses(ctx)

		assert.NoError(t, err)
		assert.Empty(t, analyses)
	})

	t.Run("Success - Prefers DONE over newer non-DONE", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample := testmodels.CreateMockSample()
		sample.InNetwork = true
		seedSampleDeps(t, database, &sample)
		seedSample(t, database, sample, time.Now().UTC())

		done := newDashboardAnalysis(sample, models.AnalysisStatusDone,
			models.AnalysisTypeGenome,
			time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, done)

		failed := newDashboardAnalysis(sample,
			models.AnalysisStatusFailed, models.AnalysisTypeComplete,
			time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC))
		seedAnalysis(t, database, failed)

		analyses, err := repo.GetDashboardAnalyses(ctx)

		assert.NoError(t, err)
		if assert.Len(t, analyses, 1) {
			assert.Equal(t, done.ID, analyses[0].ID)
		}
	})

	t.Run("Success - Excludes metric thresholds and missing metrics", func(t *testing.T) {
		cases := []struct {
			name    string
			metrics datatypes.JSON
		}{
			{
				"completeness below 95",
				datatypes.JSON(`{"completeness": "80", "contamination": "1.0", "contigs": "100"}`),
			},
			{
				"contamination above 5",
				datatypes.JSON(`{"completeness": "99", "contamination": "9.9", "contigs": "100"}`),
			},
			{
				"contigs above 500",
				datatypes.JSON(`{"completeness": "99", "contamination": "1.0", "contigs": "600"}`),
			},
			{
				"without metrics",
				nil,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				database := newAnalysisTestDB(t)
				repo := repositories.NewAnalysisRepository(database)

				sample := testmodels.CreateMockSample()
				sample.InNetwork = true
				seedSampleDeps(t, database, &sample)
				seedSample(t, database, sample, time.Now().UTC())

				analysis := newDashboardAnalysis(sample,
					models.AnalysisStatusDone, models.AnalysisTypeGenome,
					time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC))
				analysis.Metrics = tc.metrics
				seedAnalysis(t, database, analysis)

				analyses, err := repo.GetDashboardAnalyses(ctx)

				assert.NoError(t, err)
				assert.Empty(t, analyses)
			})
		}
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		analyses, err := repo.GetDashboardAnalyses(ctx)

		assert.Error(t, err)
		assert.Empty(t, analyses)
	})
}

func TestCountAnalysesBySample(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Zero, One, Two, Other samples not counted", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)

		sample1 := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &sample1)
		seedSample(t, database, sample1, time.Now().UTC())

		sample2 := sample1
		sample2.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, sample2, time.Now().UTC().Add(time.Second))

		count, err := repo.CountAnalysesBySample(ctx, sample1.ID)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), count)

		a1 := testmodels.CreateMockAnalysis()
		a1.ID = uuid.Must(uuid.NewV7())
		a1.SampleID = sample1.ID
		a1.UserID = sample1.UserID
		seedAnalysis(t, database, a1)

		count, err = repo.CountAnalysesBySample(ctx, sample1.ID)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), count)

		a2 := a1
		a2.ID = uuid.Must(uuid.NewV7())
		seedAnalysis(t, database, a2)

		other := a1
		other.ID = uuid.Must(uuid.NewV7())
		other.SampleID = sample2.ID
		seedAnalysis(t, database, other)

		count, err = repo.CountAnalysesBySample(ctx, sample1.ID)
		assert.NoError(t, err)
		assert.Equal(t, int64(2), count)

		otherCount, err := repo.CountAnalysesBySample(ctx, sample2.ID)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), otherCount)
	})

	t.Run("Error", func(t *testing.T) {
		database := newAnalysisTestDB(t)
		repo := repositories.NewAnalysisRepository(database)
		dropAnalysesTable(t, database)

		count, err := repo.CountAnalysesBySample(ctx, uuid.New())

		assert.Error(t, err)
		assert.Equal(t, int64(0), count)
	})
}
