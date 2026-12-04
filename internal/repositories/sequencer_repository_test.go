package repositories_test

import (
	"context"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
)

const sequencersMigrationsDir = "../migrations"

func newSequencerTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), sequencersMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedSequencer(t *testing.T, database db.Database, ID uuid.UUID,
	model, brand string, isActive bool) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO sequencers (id, model, brand, is_active)
         VALUES ($1, $2, $3, $4)`,
		ID, model, brand, isActive)
	if err != nil {
		t.Fatalf("failed to seed sequencer: %v", err)
	}
}

func dropSequencersTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS sequencers CASCADE")
	if err != nil {
		t.Fatalf("failed to drop sequencers table: %v", err)
	}
}

func assertSequencer(t *testing.T, expected, actual models.Sequencer) {
	t.Helper()

	assert.Equal(t, expected.ID, actual.ID)
	assert.Equal(t, expected.Model, actual.Model)
	assert.Equal(t, expected.Brand, actual.Brand)
	assert.Equal(t, expected.IsActive, actual.IsActive)
}

func TestNewSequencerRepo(t *testing.T) {
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	assert.NotEmpty(t, repo)
}

func TestGetSequencers(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	seq1 := testmodels.NewSequencer(uuid.NewString(), "MiSeq", "Illumina", true)
	seq2 := testmodels.NewSequencer(uuid.NewString(), "NextSeq 550", "Illumina", true)
	seedSequencer(t, database, seq1.ID, seq1.Model, seq1.Brand, seq1.IsActive)
	seedSequencer(t, database, seq2.ID, seq2.Model, seq2.Brand, seq2.IsActive)

	t.Run("Success", func(t *testing.T) {
		sequencers, err := repo.GetSequencers(ctx)

		assert.NoError(t, err)
		assert.Len(t, sequencers, 2)
		assertSequencer(t, seq1, sequencers[0])
		assertSequencer(t, seq2, sequencers[1])
	})

	t.Run("Error", func(t *testing.T) {
		dropSequencersTable(t, database)

		sequencers, err := repo.GetSequencers(ctx)

		assert.Empty(t, sequencers)
		assert.Error(t, err)
	})
}

func TestGetActiveSequencers(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	active := testmodels.NewSequencer(uuid.NewString(), "MiSeq", "Illumina", true)
	inactive := testmodels.NewSequencer(uuid.NewString(), "MinION", "Nanopore", false)
	seedSequencer(t, database, active.ID, active.Model, active.Brand, active.IsActive)
	seedSequencer(t, database, inactive.ID, inactive.Model, inactive.Brand, inactive.IsActive)

	t.Run("Success", func(t *testing.T) {
		sequencers, err := repo.GetActiveSequencers(ctx)

		assert.NoError(t, err)
		assert.Len(t, sequencers, 1)
		assertSequencer(t, active, sequencers[0])
	})

	t.Run("Error", func(t *testing.T) {
		dropSequencersTable(t, database)

		sequencers, err := repo.GetActiveSequencers(ctx)

		assert.Empty(t, sequencers)
		assert.Error(t, err)
	})
}

func TestGetSequencerByID(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	seq := testmodels.NewSequencer(uuid.NewString(), "MiSeq", "Illumina", true)
	seedSequencer(t, database, seq.ID, seq.Model, seq.Brand, seq.IsActive)

	t.Run("Success", func(t *testing.T) {
		result, err := repo.GetSequencerByID(ctx, seq.ID)

		assert.NoError(t, err)
		assertSequencer(t, seq, *result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		result, err := repo.GetSequencerByID(ctx, uuid.New())

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropSequencersTable(t, database)

		result, err := repo.GetSequencerByID(ctx, seq.ID)

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}

func TestGetSequencersByBrandOrModel(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	seq1 := testmodels.NewSequencer(uuid.NewString(), "MiSeq", "Illumina", true)
	seq2 := testmodels.NewSequencer(uuid.NewString(), "NextSeq 550", "Illumina", true)
	seedSequencer(t, database, seq1.ID, seq1.Model, seq1.Brand, seq1.IsActive)
	seedSequencer(t, database, seq2.ID, seq2.Model, seq2.Brand, seq2.IsActive)

	t.Run("Success - Brand", func(t *testing.T) {
		sequencers, err := repo.GetSequencersByBrandOrModel(ctx, "illumina")

		assert.NoError(t, err)
		assert.Len(t, sequencers, 2)
	})

	t.Run("Success - Model", func(t *testing.T) {
		sequencers, err := repo.GetSequencersByBrandOrModel(ctx, "mis")

		assert.NoError(t, err)
		assert.Len(t, sequencers, 1)
		assertSequencer(t, seq1, sequencers[0])
	})

	t.Run("Error", func(t *testing.T) {
		dropSequencersTable(t, database)

		sequencers, err := repo.GetSequencersByBrandOrModel(ctx, "illumina")

		assert.Empty(t, sequencers)
		assert.Error(t, err)
	})
}

func TestGetSequencerDuplicate(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	seq := testmodels.NewSequencer(uuid.NewString(), "MiSeq", "Illumina", true)
	seedSequencer(t, database, seq.ID, seq.Model, seq.Brand, seq.IsActive)

	t.Run("Success - With ID", func(t *testing.T) {
		result, err := repo.GetSequencerDuplicate(ctx, seq.Model, uuid.New())

		assert.NoError(t, err)
		assertSequencer(t, seq, *result)
	})

	t.Run("Success - Without ID", func(t *testing.T) {
		result, err := repo.GetSequencerDuplicate(ctx, seq.Model, uuid.UUID{})

		assert.NoError(t, err)
		assertSequencer(t, seq, *result)
	})

	t.Run("Success - Own ID excluded", func(t *testing.T) {
		result, err := repo.GetSequencerDuplicate(ctx, seq.Model, seq.ID)

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		result, err := repo.GetSequencerDuplicate(ctx, "MinION", uuid.UUID{})

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropSequencersTable(t, database)

		result, err := repo.GetSequencerDuplicate(ctx, seq.Model, uuid.UUID{})

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}

func TestCreateSequencer(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	t.Run("Success", func(t *testing.T) {
		sequencer := models.Sequencer{
			Model: "MiSeq", Brand: "Illumina", IsActive: true,
		}

		err := repo.CreateSequencer(ctx, &sequencer)

		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, sequencer.ID,
			"ID should be generated by the database")

		result, err := repo.GetSequencerByID(ctx, sequencer.ID)

		assert.NoError(t, err)
		assertSequencer(t, sequencer, *result)
	})

	t.Run("Error", func(t *testing.T) {
		dropSequencersTable(t, database)

		err := repo.CreateSequencer(ctx, &models.Sequencer{})

		assert.Error(t, err)
	})
}

func TestUpdateSequencer(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	seq := testmodels.NewSequencer(uuid.NewString(), "MySeq", "Illumina", true)
	seedSequencer(t, database, seq.ID, seq.Model, seq.Brand, seq.IsActive)

	t.Run("Success", func(t *testing.T) {
		toUpdate := models.Sequencer{
			ID: seq.ID, Model: "MiSeq", Brand: "Illumina", IsActive: false,
		}

		err := repo.UpdateSequencer(ctx, &toUpdate)

		assert.NoError(t, err)

		result, err := repo.GetSequencerByID(ctx, seq.ID)

		assert.NoError(t, err)
		assertSequencer(t, toUpdate, *result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		toUpdate := models.Sequencer{ID: uuid.New(), Model: "NovaSeq"}

		err := repo.UpdateSequencer(ctx, &toUpdate)

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropSequencersTable(t, database)

		toUpdate := models.Sequencer{ID: seq.ID, Model: "MiSeq"}
		err := repo.UpdateSequencer(ctx, &toUpdate)

		assert.Error(t, err)
	})
}

func TestDeleteSequencer(t *testing.T) {
	ctx := context.Background()
	database := newSequencerTestDB(t)
	repo := repositories.NewSequencerRepo(database)

	seq := testmodels.NewSequencer(uuid.NewString(), "MiSeq", "Illumina", true)
	seedSequencer(t, database, seq.ID, seq.Model, seq.Brand, seq.IsActive)

	t.Run("Success", func(t *testing.T) {
		err := repo.DeleteSequencer(ctx, &seq)

		assert.NoError(t, err)

		result, err := repo.GetSequencerByID(ctx, seq.ID)

		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		err := repo.DeleteSequencer(ctx, &models.Sequencer{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error", func(t *testing.T) {
		dropSequencersTable(t, database)

		err := repo.DeleteSequencer(ctx, &seq)

		assert.Error(t, err)
	})
}
