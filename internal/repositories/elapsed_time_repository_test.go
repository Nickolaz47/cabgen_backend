package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func seedElapsedTime(t *testing.T, database db.Database,
	et models.ElapsedTime, createdAt time.Time) {
	t.Helper()

	var analysisID any
	if et.AnalysisID != nil {
		analysisID = *et.AnalysisID
	}

	_, err := database.DB().ExecContext(context.Background(),
		`INSERT INTO elapsed_times (id, step, duration, analysis_id, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $5)`,
		et.ID, string(et.Step), et.Duration, analysisID, createdAt)
	if err != nil {
		t.Fatalf("failed to seed elapsed_time: %v", err)
	}
}

func dropElapsedTimesTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.DB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS elapsed_times CASCADE")
	if err != nil {
		t.Fatalf("failed to drop elapsed_times table: %v", err)
	}
}

func assertElapsedTime(t *testing.T, expected, actual models.ElapsedTime) {
	t.Helper()

	assert.Equal(t, expected.ID, actual.ID)
	assert.Equal(t, expected.Step, actual.Step)
	assert.Equal(t, expected.Duration, actual.Duration)
	if expected.AnalysisID == nil {
		assert.Nil(t, actual.AnalysisID)
	} else if assert.NotNil(t, actual.AnalysisID) {
		assert.Equal(t, *expected.AnalysisID, *actual.AnalysisID)
	}
}

func TestNewElapsedTimeRepository(t *testing.T) {
	database := newTestDB(t)
	repo := repositories.NewElapsedTimeRepository(database)

	assert.NotEmpty(t, repo)
}

func TestGetElapsedTimes(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		baseTime := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
		et1 := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepFastQC,
			Duration:   20,
			AnalysisID: &analysis.ID,
		}
		et2 := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepUnicycler,
			Duration:   100,
			AnalysisID: &analysis.ID,
		}
		seedElapsedTime(t, database, et1, baseTime)
		seedElapsedTime(t, database, et2, baseTime.Add(time.Minute))

		items, err := repo.GetElapsedTimes(ctx)

		assert.NoError(t, err)
		assert.Len(t, items, 2)
		assertElapsedTime(t, et2, items[0])
		assertElapsedTime(t, et1, items[1])
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		items, err := repo.GetElapsedTimes(ctx)

		assert.Empty(t, items)
		assert.Error(t, err)
	})
}

func TestGetElapsedTimesByStep(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		baseTime := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
		et1 := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepFastQC,
			Duration:   20,
			AnalysisID: &analysis.ID,
		}
		et2 := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepUnicycler,
			Duration:   100,
			AnalysisID: &analysis.ID,
		}
		et3 := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepFastQC,
			Duration:   40,
			AnalysisID: nil,
		}
		seedElapsedTime(t, database, et1, baseTime)
		seedElapsedTime(t, database, et2, baseTime.Add(time.Minute))
		seedElapsedTime(t, database, et3, baseTime.Add(2*time.Minute))

		items, err := repo.GetElapsedTimesByStep(ctx, models.StepFastQC)

		assert.NoError(t, err)
		assert.Len(t, items, 2)
		assertElapsedTime(t, et3, items[0])
		assertElapsedTime(t, et1, items[1])
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		items, err := repo.GetElapsedTimesByStep(ctx, models.StepFastQC)

		assert.Empty(t, items)
		assert.Error(t, err)
	})
}

func TestGetElapsedTimesByAnalysisID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		baseTime := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
		et1 := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepFastQC,
			Duration:   20,
			AnalysisID: &analysis.ID,
		}
		et2 := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepUnicycler,
			Duration:   100,
			AnalysisID: &analysis.ID,
		}
		etOther := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepFastQC,
			Duration:   40,
			AnalysisID: nil,
		}
		seedElapsedTime(t, database, et1, baseTime)
		seedElapsedTime(t, database, et2, baseTime.Add(time.Minute))
		seedElapsedTime(t, database, etOther, baseTime.Add(2*time.Minute))

		items, err := repo.GetElapsedTimesByAnalysisID(ctx, analysis.ID)

		assert.NoError(t, err)
		assert.Len(t, items, 2)
		assertElapsedTime(t, et2, items[0])
		assertElapsedTime(t, et1, items[1])
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		items, err := repo.GetElapsedTimesByAnalysisID(ctx, uuid.New())

		assert.Empty(t, items)
		assert.Error(t, err)
	})
}

func TestGetElapsedTimeByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		et := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepBakta,
			Duration:   85,
			AnalysisID: &analysis.ID,
		}
		seedElapsedTime(t, database, et, time.Now().UTC())

		fetched, err := repo.GetElapsedTimeByID(ctx, et.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, fetched) {
			assertElapsedTime(t, et, *fetched)
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)

		fetched, err := repo.GetElapsedTimeByID(ctx, uuid.New())

		assert.Nil(t, fetched)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		fetched, err := repo.GetElapsedTimeByID(ctx, uuid.New())

		assert.Nil(t, fetched)
		assert.Error(t, err)
	})
}

func TestGetTotalElapsedTimeByAnalysisID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		now := time.Now().UTC()
		seedElapsedTime(t, database, models.ElapsedTime{
			ID: uuid.Must(uuid.NewV7()), Step: models.StepFastQC,
			Duration: 20, AnalysisID: &analysis.ID,
		}, now)
		seedElapsedTime(t, database, models.ElapsedTime{
			ID: uuid.Must(uuid.NewV7()), Step: models.StepUnicycler,
			Duration: 100, AnalysisID: &analysis.ID,
		}, now.Add(time.Second))

		total, err := repo.GetTotalElapsedTimeByAnalysisID(ctx, analysis.ID)

		assert.NoError(t, err)
		assert.Equal(t, int64(120), total)
	})

	t.Run("Success - No Records", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)

		total, err := repo.GetTotalElapsedTimeByAnalysisID(ctx, uuid.New())

		assert.NoError(t, err)
		assert.Equal(t, int64(0), total)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		total, err := repo.GetTotalElapsedTimeByAnalysisID(ctx, uuid.New())

		assert.Equal(t, int64(0), total)
		assert.Error(t, err)
	})
}

func TestGetElapsedTimeStatsByStep(t *testing.T) {
	ctx := context.Background()

	setupStats := func(t *testing.T) *repositories.ElapsedTimeRepository {
		t.Helper()
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		now := time.Now().UTC()
		seedElapsedTime(t, database, models.ElapsedTime{
			ID: uuid.Must(uuid.NewV7()), Step: models.StepFastQC,
			Duration: 20, AnalysisID: &analysis.ID,
		}, now)
		seedElapsedTime(t, database, models.ElapsedTime{
			ID: uuid.Must(uuid.NewV7()), Step: models.StepFastQC,
			Duration: 40, AnalysisID: nil,
		}, now.Add(time.Second))
		seedElapsedTime(t, database, models.ElapsedTime{
			ID: uuid.Must(uuid.NewV7()), Step: models.StepUnicycler,
			Duration: 100, AnalysisID: &analysis.ID,
		}, now.Add(2*time.Second))

		return repo
	}

	t.Run("Success - By Step", func(t *testing.T) {
		repo := setupStats(t)

		stats, err := repo.GetElapsedTimeStatsByStep(ctx, models.StepFastQC)

		assert.NoError(t, err)
		if assert.Len(t, stats, 1) {
			assert.Equal(t, models.StepFastQC, stats[0].Step)
			assert.Equal(t, int64(2), stats[0].TotalRuns)
			assert.InDelta(t, 30.0, stats[0].AverageDuration, 0.001)
			assert.Equal(t, int64(20), stats[0].MinDuration)
			assert.Equal(t, int64(40), stats[0].MaxDuration)
			assert.InDelta(t, 30.0, stats[0].P50Duration, 0.001)
			assert.InDelta(t, 39.0, stats[0].P95Duration, 0.001)
			assert.InDelta(t, 39.8, stats[0].P99Duration, 0.001)
		}
	})

	t.Run("Success - All Steps Ordered by P95 Desc", func(t *testing.T) {
		repo := setupStats(t)

		stats, err := repo.GetElapsedTimeStatsByStep(ctx, "")

		assert.NoError(t, err)
		if assert.Len(t, stats, 2) {
			assert.Equal(t, models.StepUnicycler, stats[0].Step)
			assert.Equal(t, int64(1), stats[0].TotalRuns)
			assert.InDelta(t, 100.0, stats[0].P95Duration, 0.001)
			assert.Equal(t, models.StepFastQC, stats[1].Step)
			assert.Equal(t, int64(2), stats[1].TotalRuns)
			assert.InDelta(t, 39.0, stats[1].P95Duration, 0.001)
		}
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		stats, err := repo.GetElapsedTimeStatsByStep(ctx, models.StepFastQC)

		assert.Empty(t, stats)
		assert.Error(t, err)
	})
}

func TestCreateElapsedTime(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - With Analysis", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		et := models.ElapsedTime{
			Step:       models.StepFastQC,
			Duration:   25,
			AnalysisID: &analysis.ID,
		}

		err := repo.CreateElapsedTime(ctx, &et)

		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, et.ID)
	})

	t.Run("Success - Without Analysis", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)

		et := models.ElapsedTime{
			Step:       models.StepFastQC,
			Duration:   15,
			AnalysisID: nil,
		}

		err := repo.CreateElapsedTime(ctx, &et)

		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, et.ID)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		et := models.ElapsedTime{
			Step:     models.StepFastQC,
			Duration: 25,
		}

		err := repo.CreateElapsedTime(ctx, &et)

		assert.Error(t, err)
	})
}

func TestUpdateElapsedTime(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		et := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepFastQC,
			Duration:   20,
			AnalysisID: &analysis.ID,
		}
		seedElapsedTime(t, database, et, time.Now().UTC())

		et.Step = models.StepCheckM2
		et.Duration = 50
		et.AnalysisID = nil

		err := repo.UpdateElapsedTime(ctx, &et)

		assert.NoError(t, err)

		updated, err := repo.GetElapsedTimeByID(ctx, et.ID)
		assert.NoError(t, err)
		if assert.NotNil(t, updated) {
			assertElapsedTime(t, et, *updated)
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)

		et := models.ElapsedTime{
			ID:       uuid.New(),
			Step:     models.StepFastQC,
			Duration: 10,
		}

		err := repo.UpdateElapsedTime(ctx, &et)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		et := models.ElapsedTime{
			ID:       uuid.New(),
			Step:     models.StepFastQC,
			Duration: 10,
		}

		err := repo.UpdateElapsedTime(ctx, &et)

		assert.Error(t, err)
	})
}

func TestDeleteElapsedTime(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		et := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepFastQC,
			Duration:   20,
			AnalysisID: &analysis.ID,
		}
		seedElapsedTime(t, database, et, time.Now().UTC())

		err := repo.DeleteElapsedTime(ctx, &et)

		assert.NoError(t, err)

		_, err = repo.GetElapsedTimeByID(ctx, et.ID)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)

		err := repo.DeleteElapsedTime(ctx, &models.ElapsedTime{ID: uuid.New()})

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newTestDB(t)
		repo := repositories.NewElapsedTimeRepository(database)
		dropElapsedTimesTable(t, database)

		err := repo.DeleteElapsedTime(ctx, &models.ElapsedTime{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestDeleteAnalysisElapsedTimeSetNull(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newTestDB(t)
		elapsedRepo := repositories.NewElapsedTimeRepository(database)
		analysisRepo := repositories.NewAnalysisRepository(database)
		_, analysis := seedAnalysisWithSample(t, database)

		et := models.ElapsedTime{
			ID:         uuid.Must(uuid.NewV7()),
			Step:       models.StepBakta,
			Duration:   85,
			AnalysisID: &analysis.ID,
		}
		seedElapsedTime(t, database, et, time.Now().UTC())

		err := analysisRepo.DeleteAnalysis(ctx, &analysis)
		assert.NoError(t, err)

		fetched, err := elapsedRepo.GetElapsedTimeByID(ctx, et.ID)
		assert.NoError(t, err)
		if assert.NotNil(t, fetched) {
			assert.Nil(t, fetched.AnalysisID)
			assert.Equal(t, int64(85), fetched.Duration)
			assert.Equal(t, models.StepBakta, fetched.Step)
		}
	})
}
