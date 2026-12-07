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
)

const samplesMigrationsDir = "../migrations"

func newSampleTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), samplesMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedSampleDeps(t *testing.T, database db.Database, sample *models.Sample) {
	t.Helper()

	countryID := seedCountry(t, database, sample.Country.Code,
		sample.Country.Names)
	sample.CountryID = countryID
	sample.Country.ID = countryID
	sample.User.CountryID = countryID
	sample.HealthService.CountryID = countryID

	seedUser(t, database, sample.User)
	seedOrigin(t, database, sample.Origin.ID, sample.Origin.Names,
		sample.Origin.IsActive)
	seedSampleSource(t, database, sample.SampleSource.ID,
		sample.SampleSource.Names, sample.SampleSource.Groups,
		sample.SampleSource.IsActive)
	seedMicroorganism(t, database, sample.Microorganism.ID,
		sample.Microorganism.Taxon, sample.Microorganism.Species,
		sample.Microorganism.Variety, sample.Microorganism.IsActive)
	seedSequencer(t, database, sample.Sequencer.ID,
		sample.Sequencer.Model, sample.Sequencer.Brand,
		sample.Sequencer.IsActive)
	seedLaboratory(t, database, sample.Laboratory.ID,
		sample.Laboratory.Name, sample.Laboratory.Abbreviation,
		sample.Laboratory.IsActive)
	seedHealthService(t, database, sample.HealthService)
}

func seedSample(t *testing.T, database db.Database, sample models.Sample,
	createdAt time.Time) {
	t.Helper()

	var gender any
	if sample.Gender != nil {
		gender = string(*sample.Gender)
	}

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO samples (
			id, origin_code, collection_date, run_number, run_date, city,
			gender, date_of_birth, in_network, fastq1, fastq2, fasta,
			user_id, country_id, origin_id, sample_source_id,
			microorganism_id, sequencer_id, laboratory_id, health_service_id,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16,
			$17, $18, $19, $20,
			$21, $21
		)`,
		sample.ID, sample.OriginCode, sample.CollectionDate,
		sample.RunNumber, sample.RunDate, sample.City,
		gender, sample.DateOfBirth, sample.InNetwork,
		sample.Fastq1, sample.Fastq2, sample.Fasta,
		sample.UserID, int64(sample.CountryID), sample.OriginID,
		sample.SampleSourceID, sample.MicroorganismID,
		sample.SequencerID, sample.LaboratoryID, sample.HealthServiceID,
		createdAt)
	if err != nil {
		t.Fatalf("failed to seed sample: %v", err)
	}
}

func dropSamplesTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS samples CASCADE")
	if err != nil {
		t.Fatalf("failed to drop samples table: %v", err)
	}
}

func TestNewSampleRepo(t *testing.T) {
	database := newSampleTestDB(t)
	sampleRepo := repositories.NewSampleRepo(database)

	assert.NotEmpty(t, sampleRepo)
}

func TestGetSamples(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - All samples", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		mockSample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &mockSample)
		seedSample(t, database, mockSample, time.Now().UTC())

		result, total, err := sampleRepo.GetSamples(ctx, "", uuid.Nil, 0, 0)

		assert.NoError(t, err)
		assert.Zero(t, total)
		if assert.Len(t, result, 1) {
			assert.Equal(t, mockSample.ID, result[0].ID)
			assert.Equal(t, mockSample.OriginCode, result[0].OriginCode)
			assert.Equal(t, mockSample.User.Username, result[0].User.Username)
			assert.Equal(t, mockSample.Country.Code, result[0].Country.Code)
			assert.Equal(t, mockSample.Origin.Names, result[0].Origin.Names)
			assert.Equal(t, mockSample.SampleSource.Names,
				result[0].SampleSource.Names)
			assert.Equal(t, mockSample.Microorganism.Species,
				result[0].Microorganism.Species)
			assert.Equal(t, mockSample.Microorganism.Variety,
				result[0].Microorganism.Variety)
			assert.Equal(t, mockSample.Sequencer.Brand,
				result[0].Sequencer.Brand)
			assert.Equal(t, mockSample.Laboratory.Name,
				result[0].Laboratory.Name)
			assert.Equal(t, mockSample.HealthService.Name,
				result[0].HealthService.Name)
		}
	})

	t.Run("Success - Filtered samples by origin code", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		sample1 := testmodels.CreateMockSample()
		sample1.OriginCode = "CAB-001"
		seedSampleDeps(t, database, &sample1)
		seedSample(t, database, sample1, time.Now().UTC())

		sample2 := sample1
		sample2.ID = uuid.Must(uuid.NewV7())
		sample2.OriginCode = "OTHER-999"
		seedSample(t, database, sample2, time.Now().UTC().Add(time.Second))

		result, total, err := sampleRepo.GetSamples(ctx, "cab", uuid.Nil, 0, 0)

		assert.NoError(t, err)
		assert.Zero(t, total)
		assert.Len(t, result, 1)
		assert.Equal(t, sample1.ID, result[0].ID)
		assert.Equal(t, sample1.OriginCode, result[0].OriginCode)
	})

	t.Run("Success - Filtered samples by user", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		sample1 := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &sample1)
		seedSample(t, database, sample1, time.Now().UTC())

		otherUser := testmodels.NewAdminLoginUser()
		otherUser.ID = uuid.Must(uuid.NewV7())
		otherUser.CountryID = sample1.CountryID
		seedUser(t, database, otherUser)

		sample2 := sample1
		sample2.ID = uuid.Must(uuid.NewV7())
		sample2.OriginCode = "B02"
		sample2.UserID = otherUser.ID
		seedSample(t, database, sample2, time.Now().UTC().Add(time.Second))

		result, total, err := sampleRepo.GetSamples(
			ctx, "", sample1.UserID, 0, 0)

		assert.NoError(t, err)
		assert.Zero(t, total)
		assert.Len(t, result, 1)
		assert.Equal(t, sample1.ID, result[0].ID)
	})

	t.Run("Error", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)
		dropSamplesTable(t, database)

		samples, total, err := sampleRepo.GetSamples(
			ctx, "", uuid.Nil, 0, 0)

		assert.Empty(t, samples)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("Success - Pagination", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		base := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &base)

		now := time.Now().UTC()
		first := base
		first.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, first, now)

		second := base
		second.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, second, now.Add(time.Second))

		third := base
		third.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, third, now.Add(2*time.Second))

		samples, total, err := sampleRepo.GetSamples(ctx, "", uuid.Nil, 2, 0)
		assert.NoError(t, err)
		assert.Len(t, samples, 2)
		assert.Equal(t, int64(3), total)

		samples, total, err = sampleRepo.GetSamples(ctx, "", uuid.Nil, 2, 2)
		assert.NoError(t, err)
		assert.Len(t, samples, 1)
		assert.Equal(t, int64(3), total)

		samples, total, err = sampleRepo.GetSamples(ctx, "", uuid.Nil, 0, 0)
		assert.NoError(t, err)
		assert.Len(t, samples, 3)
		assert.Equal(t, int64(0), total)

		samples, total, err = sampleRepo.GetSamples(ctx, "", uuid.Nil, 2, 10)
		assert.NoError(t, err)
		assert.Empty(t, samples)
		assert.Equal(t, int64(3), total)
	})

	t.Run("Success - Ordered newest first", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		base := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &base)

		oldest := base
		oldest.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, oldest,
			time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC))

		middle := base
		middle.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, middle,
			time.Date(2022, time.January, 1, 0, 0, 0, 0, time.UTC))

		newest := base
		newest.ID = uuid.Must(uuid.NewV7())
		seedSample(t, database, newest,
			time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC))

		samples, _, err := sampleRepo.GetSamples(ctx, "", uuid.Nil, 2, 0)
		assert.NoError(t, err)
		assert.Len(t, samples, 2)
		assert.Equal(t, newest.ID, samples[0].ID)
		assert.Equal(t, middle.ID, samples[1].ID)

		samples, _, err = sampleRepo.GetSamples(ctx, "", uuid.Nil, 0, 0)
		assert.NoError(t, err)
		assert.Len(t, samples, 3)
		assert.Equal(t, newest.ID, samples[0].ID)
		assert.Equal(t, oldest.ID, samples[2].ID)
	})
}

func TestGetSampleByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		mockSample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &mockSample)
		seedSample(t, database, mockSample, time.Now().UTC())

		resultSample, err := sampleRepo.GetSampleByID(ctx, mockSample.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, resultSample) {
			assert.Equal(t, mockSample.ID, resultSample.ID)
			assert.Equal(t, mockSample.OriginCode, resultSample.OriginCode)
			assert.Equal(t, mockSample.User.Username,
				resultSample.User.Username)
			assert.Equal(t, mockSample.Country.Code,
				resultSample.Country.Code)
			assert.Equal(t, mockSample.HealthService.Name,
				resultSample.HealthService.Name)
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		resultSample, err := sampleRepo.GetSampleByID(ctx, uuid.New())

		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, resultSample)
	})

	t.Run("Error", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)
		dropSamplesTable(t, database)

		sample, err := sampleRepo.GetSampleByID(ctx, uuid.New())

		assert.Nil(t, sample)
		assert.Error(t, err)
	})
}

func TestCreateSample(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Pre-set ID", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		mockSample := testmodels.CreateMockSample()
		preID := uuid.Must(uuid.NewV7())
		mockSample.ID = preID
		seedSampleDeps(t, database, &mockSample)

		err := sampleRepo.CreateSample(ctx, &mockSample)
		assert.NoError(t, err)
		assert.Equal(t, preID, mockSample.ID)
		assert.False(t, mockSample.CreatedAt.IsZero())
		assert.False(t, mockSample.UpdatedAt.IsZero())

		var originCode string
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT origin_code FROM samples WHERE id = $1`,
			mockSample.ID).Scan(&originCode)
		assert.NoError(t, err)
		assert.Equal(t, mockSample.OriginCode, originCode)
	})

	t.Run("Success - Auto-Generated UUIDv7", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		mockSample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &mockSample)
		mockSample.ID = uuid.Nil
		mockSample.Gender = nil
		mockSample.DateOfBirth = nil
		mockSample.Fastq1 = nil
		mockSample.Fastq2 = nil
		mockSample.Fasta = nil

		err := sampleRepo.CreateSample(ctx, &mockSample)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, mockSample.ID)
		assert.False(t, mockSample.CreatedAt.IsZero())
		assert.False(t, mockSample.UpdatedAt.IsZero())
	})

	t.Run("Error", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)
		dropSamplesTable(t, database)

		err := sampleRepo.CreateSample(ctx, &models.Sample{})

		assert.Error(t, err)
	})
}

func TestUpdateSample(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		mockSample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &mockSample)
		seedSample(t, database, mockSample, time.Now().UTC())

		sampleToUpdate := mockSample
		sampleToUpdate.OriginCode = "Updated Origin Code"

		err := sampleRepo.UpdateSample(ctx, &sampleToUpdate)
		assert.NoError(t, err)

		var originCode string
		err = database.SQLDB().QueryRowContext(ctx,
			`SELECT origin_code FROM samples WHERE id = $1`,
			mockSample.ID).Scan(&originCode)
		assert.NoError(t, err)
		assert.Equal(t, "Updated Origin Code", originCode)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		err := sampleRepo.UpdateSample(ctx, &models.Sample{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)
		dropSamplesTable(t, database)

		err := sampleRepo.UpdateSample(ctx, &models.Sample{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestDeleteSample(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		mockSample := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &mockSample)
		seedSample(t, database, mockSample, time.Now().UTC())

		err := sampleRepo.DeleteSample(ctx, &mockSample)
		assert.NoError(t, err)

		result, err := sampleRepo.GetSampleByID(ctx, mockSample.ID)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
		assert.Nil(t, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		err := sampleRepo.DeleteSample(ctx, &models.Sample{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)
		dropSamplesTable(t, database)

		err := sampleRepo.DeleteSample(ctx, &models.Sample{ID: uuid.New()})

		assert.Error(t, err)
	})
}

func TestDeleteUserCascadeSamples(t *testing.T) {
	ctx := context.Background()

	database := newSampleTestDB(t)
	sampleRepo := repositories.NewSampleRepo(database)
	userRepo := repositories.NewUserRepo(database)

	mockSample := testmodels.CreateMockSample()
	seedSampleDeps(t, database, &mockSample)
	seedSample(t, database, mockSample, time.Now().UTC())

	err := userRepo.DeleteUser(ctx, &mockSample.User)
	assert.NoError(t, err)

	result, err := sampleRepo.GetSampleByID(ctx, mockSample.ID)
	assert.ErrorIs(t, err, repositories.ErrNotFound)
	assert.Nil(t, result)
}

func TestCreateSamples(t *testing.T) {
	ctx := context.Background()

	countSamples := func(t *testing.T, database db.Database) int64 {
		t.Helper()

		var count int64
		err := database.SQLDB().QueryRowContext(ctx,
			"SELECT COUNT(*) FROM samples").Scan(&count)
		assert.NoError(t, err)
		return count
	}

	t.Run("Success", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		base := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &base)
		seedSample(t, database, base, time.Now().UTC())

		a := base
		a.ID = uuid.Must(uuid.NewV7())
		b := base
		b.ID = uuid.Must(uuid.NewV7())

		err := sampleRepo.CreateSamples(ctx, []models.Sample{a, b})

		assert.NoError(t, err)
		assert.Equal(t, int64(3), countSamples(t, database))
	})

	t.Run("Rollback - duplicate id", func(t *testing.T) {
		database := newSampleTestDB(t)
		sampleRepo := repositories.NewSampleRepo(database)

		base := testmodels.CreateMockSample()
		seedSampleDeps(t, database, &base)
		seedSample(t, database, base, time.Now().UTC())

		a := base
		a.ID = uuid.Must(uuid.NewV7())
		b := base
		b.ID = a.ID

		err := sampleRepo.CreateSamples(ctx, []models.Sample{a, b})

		assert.Error(t, err)
		assert.Equal(t, int64(1), countSamples(t, database))
	})
}
