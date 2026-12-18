package services_test

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/pipeline"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestAnalysisRunnerRun(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context,
				task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo,
				error) {
				assert.Equal(t, tasks.TaskTypeAnalysisDoneEmail,
					task.Type())
				return &asynq.TaskInfo{ID: "t1", Queue: "emails"}, nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{}, enqueuer,
			zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusDone, updated.Status)
		assert.NotNil(t, updated.StartedAt)
		assert.NotNil(t, updated.FinishedAt)
		assert.Nil(t, updated.ErrorMessage)
		assert.NotNil(t, updated.FastQC1)
		assert.NotNil(t, updated.FastQC2)
		assert.Empty(t, updated.Step)
	})

	t.Run("Skip - Not Found", func(t *testing.T) {
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisRunnerService(repo, nil, nil, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, uuid.New())

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len(),
			"orphan task must be skipped with a warning")
	})

	t.Run("Skip - Not Pending", func(t *testing.T) {
		analysis := testmodels.CreateMockAnalysis()
		analysis.Status = models.AnalysisStatusRunning
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				return &analysis, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAnalysisRunnerService(repo, nil, &mocks.MockCabgenPipeline{},
			&mocks.MockCommander{}, &mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, analysis.ID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal on Get", func(t *testing.T) {
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisRunnerService(repo, nil, nil, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, uuid.New())

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - DB Internal on Update", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2

		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisRunnerService(repo, nil, nil, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - FastQC", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		var steps []models.AnalysisStep
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				steps = append(steps, analysis.Step)
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunFastQCFunc: func(_ context.Context, read1, read2,
				outputDir string) (string, string, error) {
				return "", "", errors.New("fastqc crashed")
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrFastQC.Error())
		assert.NotContains(t, *updated.ErrorMessage, "fastqc crashed")
		assert.Contains(t, steps, models.StepFastQC)
		assert.Equal(t, models.StepFastQC, updated.Step)
	})

	t.Run("Error - FastQC Input Error Preserved", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunFastQCFunc: func(_ context.Context, read1, read2,
				outputDir string) (string, string, error) {
				return "", "", pipeline.ErrCorruptedInput
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrCorruptedInput.Error())
		assert.NotContains(t, *updated.ErrorMessage,
			pipeline.ErrFastQC.Error())
	})

	t.Run("Error - Unicycler Input Error Preserved", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = nil
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunUnicyclerFunc: func(_ context.Context, threads int,
				read1, read2, spadesPath, outputDir, outputFile string) (
				string, error) {
				return "", pipeline.ErrInvalidFormat
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrInvalidFormat.Error())
		assert.NotContains(t, *updated.ErrorMessage,
			pipeline.ErrUnicycler.Error())
	})

	t.Run("Error - Bakta", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		relFasta := createTestFasta(t, rootDir, mock.UserID,
			mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
		mock.Sample.Fastq1 = nil
		mock.Sample.Fastq2 = nil
		mock.Sample.Fasta = &relFasta

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunBaktaFunc: func(_ context.Context, threads int,
				assembly, outputDir string) error {
				return errors.New("bakta crashed")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrBakta.Error())
		assert.NotContains(t, *updated.ErrorMessage, "bakta crashed")
	})

	t.Run("Error - Kraken2", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		relFasta := createTestFasta(t, rootDir, mock.UserID,
			mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
		mock.Sample.Fastq1 = nil
		mock.Sample.Fastq2 = nil
		mock.Sample.Fasta = &relFasta

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunKraken2Func: func(_ context.Context, threads int,
				assembly, outputDir string) (*pipeline.KrakenSpecies,
				*pipeline.KrakenSpecies, error) {
				return nil, nil, errors.New("kraken2 crashed")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrKraken2.Error())
		assert.NotContains(t, *updated.ErrorMessage, "kraken2 crashed")
	})

	t.Run("Error - Species", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		relFasta := createTestFasta(t, rootDir, mock.UserID,
			mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
		mock.Sample.Fastq1 = nil
		mock.Sample.Fastq2 = nil
		mock.Sample.Fasta = &relFasta

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunKraken2Func: func(_ context.Context, threads int,
				assembly, outputDir string) (*pipeline.KrakenSpecies,
				*pipeline.KrakenSpecies, error) {
				return &pipeline.KrakenSpecies{
					Name: "Escherichia coli", Count: 100,
				}, nil, nil
			},
			ProcessSpeciesFunc: func(_ context.Context, threads int,
				sampleID, mostCommon, assemblyPath, outputDir string) (
				*pipeline.SpeciesResult, error) {
				return nil, errors.New("species crashed")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrSpecies.Error())
		assert.NotContains(t, *updated.ErrorMessage, "species crashed")
	})

	t.Run("Error - Unknown Type", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = "NONSENSE"
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}

		emailCalls := 0
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, task *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				emailCalls++
				return nil, nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil,
			&mocks.MockCabgenPipeline{}, &mocks.MockCommander{}, enqueuer,
			zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrUnknownAnalysisType.Error())
		assert.Equal(t, 0, emailCalls,
			"email should not be enqueued on non-final failure")
	})

	t.Run("Error - Prepare Folders", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil,
			&mocks.MockCabgenPipeline{}, &mocks.MockCommander{}, &mocks.MockTaskQueue{},
			zap.NewNop(), services.AnalysisRunnerConfig{RootDir: "/nonexistent_root_no_perms/x", AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrPrepareFolders.Error())
	})

	t.Run("Error - Unicycler", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = nil
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		var steps []models.AnalysisStep
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				steps = append(steps, analysis.Step)
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunUnicyclerFunc: func(_ context.Context, threads int,
				read1, read2, spadesPath, outputDir, outputFile string) (
				string, error) {
				return "", errors.New("spades missing")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrUnicycler.Error())
		assert.NotContains(t, *updated.ErrorMessage,
			"spades missing")
		assert.Contains(t, steps, models.StepUnicycler)
		assert.Equal(t, models.StepUnicycler, updated.Step)
	})

	t.Run("Error - Enqueue", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context,
				_ *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo,
				error) {
				return nil, errors.New("redis down")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisRunnerService(repo, nil,
			&mocks.MockCabgenPipeline{}, &mocks.MockCommander{}, enqueuer, mockLogger,
			services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Cancelled ctx mid-run - Finalize and Email Survive",
		func(t *testing.T) {
			rootDir := t.TempDir()
			mock := testmodels.CreateMockAnalysis()
			mock.Type = models.AnalysisTypeFastQC
			mock.Status = models.AnalysisStatusPending
			fq1, fq2 := "r1.fq", "r2.fq"
			mock.Sample.Fastq1 = &fq1
			mock.Sample.Fastq2 = &fq2
			createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
			createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			var finalCtx context.Context
			updated := (*models.Analysis)(nil)
			repo := &mocks.MockAnalysisRepository{
				GetAnalysisByIDFunc: func(_ context.Context,
					_ uuid.UUID) (*models.Analysis, error) {
					mockCopy := mock
					return &mockCopy, nil
				},
				UpdateAnalysisFunc: func(c context.Context,
					analysis *models.Analysis) error {
					finalCtx = c
					updated = analysis
					return nil
				},
			}
			pl := &mocks.MockCabgenPipeline{
				RunFastQCFunc: func(_ context.Context, _, _,
					_ string) (string, string, error) {
					cancel()
					return "fastqc1.html", "fastqc2.html", nil
				},
			}
			enqueuer := &mocks.MockTaskQueue{
				EnqueueContextFunc: func(c context.Context,
					task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo,
					error) {
					assert.NoError(t, c.Err())
					assert.Equal(t, tasks.TaskTypeAnalysisDoneEmail,
						task.Type())
					return &asynq.TaskInfo{ID: "t1", Queue: "emails"}, nil
				},
			}

			svc := services.NewAnalysisRunnerService(repo, nil, pl,
				&mocks.MockCommander{}, enqueuer, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
			err := svc.Run(ctx, mock.ID)

			assert.NoError(t, err)
			if assert.NotNil(t, updated) {
				assert.Equal(t, models.AnalysisStatusDone, updated.Status)
			}
			if assert.NotNil(t, finalCtx) {
				assert.NoError(t, finalCtx.Err())
			}
		})
}

func writeAbricateOutput(outputFile string) error {
	line := "file\tseq1\t1\t100\t+\tgene\t1-100/100\t=\t0/0\t95.0\t98.0\tresfinder\tAF123\tproduct"
	return os.WriteFile(outputFile, []byte(line+"\n"), 0644)
}

func newResfinderRef(t *testing.T) string {
	t.Helper()
	ref := strings.Repeat("P", 10000) + "\n" +
		strings.Join([]string{"blaTEM", "", "", "", "", "", "", "",
			"", "", "", "", "", "", "", "", "Ampicillin"}, "\t") + "\n"
	path := filepath.Join(t.TempDir(), "resfinder_ref.txt")
	if err := os.WriteFile(path, []byte(ref), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func createTestFasta(t *testing.T, rootDir string,
	userID, sampleID uuid.UUID, fileName, content string) string {
	t.Helper()
	fullPath := filepath.Join(rootDir, "uploads", "users",
		userID.String(), "samples", sampleID.String(), fileName)
	os.MkdirAll(filepath.Dir(fullPath), 0755)
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return fileName
}

func createTestFastq(t *testing.T, rootDir string,
	userID, sampleID uuid.UUID, fileName string) {
	t.Helper()
	fullPath := filepath.Join(rootDir, "uploads", "users",
		userID.String(), "samples", sampleID.String(), fileName)
	os.MkdirAll(filepath.Dir(fullPath), 0755)
	if err := os.WriteFile(fullPath, []byte("@read\nATCG\n+\nIIII\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestAnalysisRunnerGenome(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Existing FASTA", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		relFasta := createTestFasta(t, rootDir, mock.UserID,
			mock.SampleID, "contigs.fasta", ">seq1\nATCGATCG\n")
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &relFasta

		unicyclerCalled := false
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunUnicyclerFunc: func(_ context.Context, threads int,
				read1, read2, spadesPath, outputDir, outputFile string) (
				string, error) {
				unicyclerCalled = true
				return "assembly.fa", nil
			},
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.False(t, unicyclerCalled,
			"Unicycler should not run when Fasta already present")
	})

	t.Run("Success - FASTA Only Copies to AssemblyDir", func(t *testing.T) {
		rootDir := t.TempDir()
		fastaContent := ">seq1\nATCGATCG\n"

		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		relFasta := createTestFasta(t, rootDir, mock.UserID,
			mock.SampleID, "user_genome.fasta", fastaContent)
		mock.Sample.Fastq1 = nil
		mock.Sample.Fastq2 = nil
		mock.Sample.Fasta = &relFasta

		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)

		analysisDir := filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(),
			"analyses", mock.ID.String())
		assert.NoDirExists(t, filepath.Join(analysisDir, "assembly"))

		sampleFasta := filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(),
			"user_genome.fasta")
		assert.FileExists(t, sampleFasta)

		content, err := os.ReadFile(sampleFasta)
		assert.NoError(t, err)
		assert.Equal(t, fastaContent, string(content))
	})

	t.Run("Success - FASTA Already in AssemblyDir Skips Copy", func(t *testing.T) {
		rootDir := t.TempDir()
		fastaContent := ">seq1\nACGTACGT\n"

		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		mock.Sample.Fastq1 = nil
		mock.Sample.Fastq2 = nil

		assemblyDir := filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(),
			"analyses", mock.ID.String(), "assembly")
		os.MkdirAll(assemblyDir, 0755)
		fastaInAssembly := filepath.Join(assemblyDir, "assembly.fasta")
		if err := os.WriteFile(fastaInAssembly,
			[]byte(fastaContent), 0644); err != nil {
			t.Fatal(err)
		}
		relFasta := "assembly.fasta"
		mock.Sample.Fasta = &relFasta

		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl,
			&mocks.MockCommander{}, &mocks.MockTaskQueue{},
			zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)

		sampleFasta := filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(),
			"assembly.fasta")
		assert.FileExists(t, sampleFasta)
		assert.NoDirExists(t, filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(),
			"analyses", mock.ID.String(), "assembly"))

		content, err := os.ReadFile(sampleFasta)
		assert.NoError(t, err)
		assert.Equal(t, fastaContent, string(content))
	})

	t.Run("Success - No FASTA", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = nil

		unicyclerCalled := false
		var capturedOutputFile string
		var persistedSample *models.Sample
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
			UpdateSampleFunc: func(_ context.Context,
				sample *models.Sample) error {
				persistedSample = sample
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunUnicyclerFunc: func(_ context.Context, threads int,
				read1, read2, spadesPath, outputDir, outputFile string) (
				string, error) {
				unicyclerCalled = true
				capturedOutputFile = outputFile
				return "assembly.fa", nil
			},
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.True(t, unicyclerCalled)
		assert.NotNil(t, persistedSample)
		assert.Contains(t, *persistedSample.Fasta, "assembly.fa")
		assert.False(t, filepath.IsAbs(*persistedSample.Fasta),
			"persisted path should be relative")
		assert.Equal(t, mock.Sample.OriginCode+"_assembly.fasta",
			capturedOutputFile)
	})

	t.Run("Success - FASTA not found, fallback to reads", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		fasta := "uploads/users/" + mock.UserID.String() +
			"/samples/" + mock.SampleID.String() + "/genome.fasta"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &fasta

		unicyclerCalled := false
		var persistedSample *models.Sample
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
			UpdateSampleFunc: func(_ context.Context,
				sample *models.Sample) error {
				persistedSample = sample
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunUnicyclerFunc: func(_ context.Context, threads int,
				read1, read2, spadesPath, outputDir, outputFile string) (
				string, error) {
				unicyclerCalled = true
				return "assembly.fa", nil
			},
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.True(t, unicyclerCalled,
			"Unicycler should run when FASTA file is missing")
		assert.NotNil(t, persistedSample)
		assert.Contains(t, *persistedSample.Fasta, "assembly.fa")
		assert.False(t, filepath.IsAbs(*persistedSample.Fasta),
			"persisted path should be relative")

		found := false
		for _, entry := range logs.All() {
			if strings.Contains(entry.Message, "FASTA file not found") {
				found = true
				break
			}
		}
		assert.True(t, found, "should warn about missing FASTA file")
	})

	t.Run("Error - No input files", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		mock.Sample.Fastq1 = nil
		mock.Sample.Fastq2 = nil
		mock.Sample.Fasta = nil

		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil,
			&mocks.MockCabgenPipeline{}, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
	})

	t.Run("Error - Abricate", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		fasta := "contigs.fasta"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &fasta

		updated := (*models.Analysis)(nil)
		var steps []models.AnalysisStep
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				steps = append(steps, analysis.Step)
				return nil
			},
		}
		var failedDB string
		pl := &mocks.MockCabgenPipeline{
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				if failedDB == "" {
					failedDB = db
				}
				return errors.New("abricate segfault")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrAbricate.Error())
		assert.NotEmpty(t, failedDB,
			"at least one DB should have failed")
		assert.NotContains(t, *updated.ErrorMessage,
			"abricate segfault")
		assert.Contains(t, steps, models.StepAbricate)
		assert.Equal(t, models.StepAbricate, updated.Step)
	})

	t.Run("Error - CheckM2", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		fasta := "contigs.fasta"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &fasta

		updated := (*models.Analysis)(nil)
		var steps []models.AnalysisStep
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				steps = append(steps, analysis.Step)
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunCheckM2Func: func(_ context.Context, threads int,
				assemblyDir, outputDir string) (
				*pipeline.CheckM2Result, error) {
				return nil, fmt.Errorf("checkm2 db corrupt")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrCheckM2.Error())
		assert.NotContains(t, *updated.ErrorMessage,
			"checkm2 db corrupt")
		assert.Contains(t, steps, models.StepCheckM2)
		assert.Equal(t, models.StepCheckM2, updated.Step)
	})

	t.Run("Error - ProcessResfinder", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		fasta := "contigs.fasta"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &fasta

		updated := (*models.Analysis)(nil)
		var steps []models.AnalysisStep
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				steps = append(steps, analysis.Step)
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				line := "file\tseq1\t1\t100\t+\tgene\t1-100/100\t=\t0/0\t95.0\t98.0\tresfinder\tAF123\tproduct"
				return os.WriteFile(outputFile,
					[]byte(line+"\n"), 0644)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, steps, models.StepAbricate)
		assert.Equal(t, models.StepAbricate, updated.Step)
	})

	t.Run("Warning - CalculateCoverage", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		fasta := "contigs.fasta"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &fasta

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunCheckM2Func: func(_ context.Context, threads int,
				assemblyDir, outputDir string) (
				*pipeline.CheckM2Result, error) {
				return &pipeline.CheckM2Result{
					Completeness: "99.5", Contamination: "0.5",
					GenomeSize: "5000000", Contigs: "745", N50: "100000",
				}, nil
			},
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusDone, updated.Status)
		assert.GreaterOrEqual(t, logs.Len(), 1)
	})

	t.Run("Success - Secondary Species Written When Contamination > 5%",
		func(t *testing.T) {
			rootDir := t.TempDir()
			mock := testmodels.CreateMockAnalysis()
			mock.Type = models.AnalysisTypeGenome
			mock.Status = models.AnalysisStatusPending
			relFasta := createTestFasta(t, rootDir, mock.UserID,
				mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
			mock.Sample.Fastq1 = nil
			mock.Sample.Fastq2 = nil
			mock.Sample.Fasta = &relFasta

			updated := (*models.Analysis)(nil)
			repo := &mocks.MockAnalysisRepository{
				GetAnalysisByIDFunc: func(_ context.Context,
					_ uuid.UUID) (*models.Analysis, error) {
					mockCopy := mock
					return &mockCopy, nil
				},
				UpdateAnalysisFunc: func(_ context.Context,
					analysis *models.Analysis) error {
					updated = analysis
					return nil
				},
			}
			pl := &mocks.MockCabgenPipeline{
				Config: pipeline.ToolsConfig{
					ResfinderDBPath: newResfinderRef(t),
				},
				RunCheckM2Func: func(_ context.Context, threads int,
					assemblyDir, outputDir string) (
					*pipeline.CheckM2Result, error) {
					return &pipeline.CheckM2Result{
						Completeness: "99.5", Contamination: "8.0",
						GenomeSize: "5000000", Contigs: "745", N50: "100000",
					}, nil
				},
				RunAbricateFunc: func(_ context.Context, threads int,
					db, input, outputFile string) error {
					return writeAbricateOutput(outputFile)
				},
			}

			svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
				&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
			err := svc.Run(ctx, mock.ID)

			assert.NoError(t, err)
			assert.NotNil(t, updated)
			assert.Equal(t, models.AnalysisStatusDone, updated.Status)

			var results models.AnalysisResults
			assert.NoError(t, json.Unmarshal(updated.Metrics, &results))
			assert.NotEmpty(t, results.SecondarySpeciesName)
			assert.Equal(t, "Klebsiella pneumoniae",
				results.SecondarySpeciesName)
		})

	t.Run("Success - Secondary Species Not Written When Contamination <= 5%",
		func(t *testing.T) {
			rootDir := t.TempDir()
			mock := testmodels.CreateMockAnalysis()
			mock.Type = models.AnalysisTypeGenome
			mock.Status = models.AnalysisStatusPending
			relFasta := createTestFasta(t, rootDir, mock.UserID,
				mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
			mock.Sample.Fastq1 = nil
			mock.Sample.Fastq2 = nil
			mock.Sample.Fasta = &relFasta

			updated := (*models.Analysis)(nil)
			repo := &mocks.MockAnalysisRepository{
				GetAnalysisByIDFunc: func(_ context.Context,
					_ uuid.UUID) (*models.Analysis, error) {
					mockCopy := mock
					return &mockCopy, nil
				},
				UpdateAnalysisFunc: func(_ context.Context,
					analysis *models.Analysis) error {
					updated = analysis
					return nil
				},
			}
			pl := &mocks.MockCabgenPipeline{
				Config: pipeline.ToolsConfig{
					ResfinderDBPath: newResfinderRef(t),
				},
				RunCheckM2Func: func(_ context.Context, threads int,
					assemblyDir, outputDir string) (
					*pipeline.CheckM2Result, error) {
					return &pipeline.CheckM2Result{
						Completeness: "99.5", Contamination: "0.5",
						GenomeSize: "5000000", Contigs: "745", N50: "100000",
					}, nil
				},
				RunAbricateFunc: func(_ context.Context, threads int,
					db, input, outputFile string) error {
					return writeAbricateOutput(outputFile)
				},
			}

			svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
				&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
			err := svc.Run(ctx, mock.ID)

			assert.NoError(t, err)
			assert.NotNil(t, updated)
			assert.Equal(t, models.AnalysisStatusDone, updated.Status)

			var results models.AnalysisResults
			assert.NoError(t, json.Unmarshal(updated.Metrics, &results))
			assert.Empty(t, results.SecondarySpeciesName)
		})
}

func TestAnalysisRunnerComplete(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeComplete
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		fasta := "contigs.fasta"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &fasta

		fastqcCalled := false
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunFastQCFunc: func(_ context.Context, read1, read2,
				outputDir string) (string, string, error) {
				fastqcCalled = true
				return "qc1.html", "qc2.html", nil
			},
			RunAbricateFunc: func(_ context.Context, threads int,
				db, input, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.True(t, fastqcCalled,
			"Complete should call FastQC first")
	})

	t.Run("Error - FastQC", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeComplete
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		fasta := "contigs.fasta"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = &fasta

		updated := (*models.Analysis)(nil)
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				updated = analysis
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunFastQCFunc: func(_ context.Context, read1, read2,
				outputDir string) (string, string, error) {
				return "", "", errors.New("fastqc timeout")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
		assert.NotNil(t, updated.ErrorMessage)
		assert.Contains(t, *updated.ErrorMessage,
			pipeline.ErrFastQC.Error())
	})
}

func TestAnalysisRunnerPrepareFolders(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2

		root := t.TempDir()
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				_ *models.Analysis) error {
				return nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil,
			&mocks.MockCabgenPipeline{}, &mocks.MockCommander{}, &mocks.MockTaskQueue{},
			zap.NewNop(), services.AnalysisRunnerConfig{RootDir: root, AnalysisConcurrency: 4})
		err := svc.Run(context.Background(), mock.ID)

		assert.NoError(t, err)
		analysisDir := filepath.Join(root, "uploads", "users",
			mock.UserID.String(), "samples",
			mock.SampleID.String(), "analyses",
			mock.ID.String())

		assert.DirExists(t, filepath.Join(analysisDir, "qc"))
		assert.NoDirExists(t, filepath.Join(analysisDir, "assembly"))
		assert.NoDirExists(t, filepath.Join(analysisDir, "amr"))
		assert.NoDirExists(t, filepath.Join(analysisDir, "report"))
		assert.FileExists(t, filepath.Join(analysisDir,
			mock.Sample.OriginCode+"_FASTQC_results.zip"))
	})
}

func TestAnalysisRunnerZipResults(t *testing.T) {
	ctx := context.Background()

	newRepo := func(updated **models.Analysis, mock models.Analysis) *mocks.MockAnalysisRepository {
		return &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.Analysis, error) {
				mockCopy := mock
				return &mockCopy, nil
			},
			UpdateAnalysisFunc: func(_ context.Context,
				analysis *models.Analysis) error {
				*updated = analysis
				return nil
			},
		}
	}

	t.Run("Success - Creates Zip and Sets ResultsZipPath", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		mock.ResultsZipPath = nil
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2

		updated := (*models.Analysis)(nil)
		repo := newRepo(&updated, mock)
		pl := &mocks.MockCabgenPipeline{
			RunFastQCFunc: func(_ context.Context, read1, read2,
				outputDir string) (string, string, error) {
				p1 := filepath.Join(outputDir, "reads1_fastqc.html")
				p2 := filepath.Join(outputDir, "reads2_fastqc.html")
				if err := os.WriteFile(p1, []byte("<html>"), 0644); err != nil {
					return "", "", err
				}
				if err := os.WriteFile(p2, []byte("<html>"), 0644); err != nil {
					return "", "", err
				}
				return p1, p2, nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, task *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				return &asynq.TaskInfo{ID: "t1", Queue: "emails"}, nil
			},
		}
		rootDir := t.TempDir()

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{}, enqueuer,
			zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusDone, updated.Status)
		assert.NotNil(t, updated.ResultsZipPath)

		analysisDir := filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(),
			"analyses", mock.ID.String())
		expectedZip := filepath.Join(analysisDir,
			mock.Sample.OriginCode+"_FASTQC_results.zip")
		assert.Equal(t, expectedZip, *updated.ResultsZipPath)
		assert.FileExists(t, expectedZip)
		assert.NoDirExists(t, filepath.Join(analysisDir, "assembly"))
		assert.NoDirExists(t, filepath.Join(analysisDir, "amr"))

		zr, err := zip.OpenReader(expectedZip)
		assert.NoError(t, err)
		defer zr.Close()

		var names []string
		for _, f := range zr.File {
			names = append(names, f.Name)
		}
		assert.Contains(t, names, filepath.Join(mock.ID.String(),
			"qc", "reads1_fastqc.html"))
		assert.Contains(t, names, filepath.Join(mock.ID.String(),
			"qc", "reads2_fastqc.html"))
	})

	t.Run("Warning - Zip Failure Does Not Fail Analysis", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		mock.ResultsZipPath = nil
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2

		updated := (*models.Analysis)(nil)
		repo := newRepo(&updated, mock)
		pl := &mocks.MockCabgenPipeline{
			RunFastQCFunc: func(_ context.Context, read1, read2,
				outputDir string) (string, string, error) {
				dir := filepath.Dir(outputDir)
				if err := os.RemoveAll(dir); err != nil {
					return "", "", err
				}
				return "", "", nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, mockLogger, services.AnalysisRunnerConfig{RootDir: t.TempDir(), AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.NotNil(t, updated)
		assert.Equal(t, models.AnalysisStatusDone, updated.Status)
		assert.Nil(t, updated.ResultsZipPath)
		assert.GreaterOrEqual(t, logs.Len(), 1)
	})

	t.Run("Unwraps user errors and classifies timeout vs infra", func(t *testing.T) {
		tests := []struct {
			name     string
			ctxFn    func() context.Context
			setup    func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline
			wantMsg  string
			wantStep models.AnalysisStep
		}{
			{
				name: "FastQC wrapped corrupted input unwraps to bare sentinel",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeFastQC
					fq1, fq2 := "r1.fq", "r2.fq"
					mock.Sample.Fastq1, mock.Sample.Fastq2 = &fq1, &fq2
					return &mocks.MockCabgenPipeline{
						RunFastQCFunc: func(context.Context, string, string, string) (string, string, error) {
							return "", "", fmt.Errorf("%w: command 'fastqc' failed. Error: ZLIB EOF",
								pipeline.ErrCorruptedInput)
						},
					}
				},
				wantMsg:  pipeline.ErrCorruptedInput.Error(),
				wantStep: models.StepFastQC,
			},
			{
				name: "Unicycler wrapped missing file unwraps without leaking path",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					fq1, fq2 := "r1.fq", "r2.fq"
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = &fq1, &fq2, nil
					return &mocks.MockCabgenPipeline{
						RunUnicyclerFunc: func(context.Context, int, string, string, string, string, string) (string, error) {
							return "", fmt.Errorf("%w: Error: could not find /app/uploads/r2.fastq.gz",
								pipeline.ErrFileNotFound)
						},
					}
				},
				wantMsg:  pipeline.ErrFileNotFound.Error(),
				wantStep: models.StepUnicycler,
			},
			{
				name: "Bakta wrapped invalid fasta unwraps",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					relFasta := createTestFasta(t, rootDir, mock.UserID, mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = nil, nil, &relFasta
					return &mocks.MockCabgenPipeline{
						RunBaktaFunc: func(context.Context, int, string, string) error {
							return fmt.Errorf("%w: duplicate contig id", pipeline.ErrInvalidFasta)
						},
					}
				},
				wantMsg:  pipeline.ErrInvalidFasta.Error(),
				wantStep: models.StepBakta,
			},
			{
				name: "CheckM2 wrapped no genes found unwraps",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					relFasta := createTestFasta(t, rootDir, mock.UserID, mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = nil, nil, &relFasta
					return &mocks.MockCabgenPipeline{
						RunCheckM2Func: func(context.Context, int, string, string) (*pipeline.CheckM2Result, error) {
							return nil, fmt.Errorf("%w: Empty checkm2 result", pipeline.ErrNoGenesFound)
						},
					}
				},
				wantMsg:  pipeline.ErrNoGenesFound.Error(),
				wantStep: models.StepCheckM2,
			},
			{
				name: "Kraken2 wrapped empty reads unwraps",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					relFasta := createTestFasta(t, rootDir, mock.UserID, mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = nil, nil, &relFasta
					return &mocks.MockCabgenPipeline{
						RunKraken2Func: func(context.Context, int, string, string) (*pipeline.KrakenSpecies, *pipeline.KrakenSpecies, error) {
							return nil, nil, fmt.Errorf("%w: Empty Kraken report", pipeline.ErrEmptyReads)
						},
					}
				},
				wantMsg:  pipeline.ErrEmptyReads.Error(),
				wantStep: models.StepKraken2,
			},
			{
				name: "ABRicate wrapped invalid fasta unwraps",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					relFasta := createTestFasta(t, rootDir, mock.UserID, mock.SampleID, "contigs.fasta", ">seq1\nATCG\n")
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = nil, nil, &relFasta
					return &mocks.MockCabgenPipeline{
						RunAbricateFunc: func(context.Context, int, string, string, string) error {
							return fmt.Errorf("%w: invalid fasta", pipeline.ErrInvalidFasta)
						},
					}
				},
				wantMsg:  pipeline.ErrInvalidFasta.Error(),
				wantStep: models.StepAbricate,
			},
			{
				name: "Genome with no input files returns ErrFileNotFound",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = nil, nil, nil
					return &mocks.MockCabgenPipeline{}
				},
				wantMsg: pipeline.ErrFileNotFound.Error(),
			},
			{
				name: "Context deadline exceeded becomes ErrAnalysisTimeout",
				ctxFn: func() context.Context {
					dCtx, cancel := context.WithDeadline(context.Background(),
						time.Now().Add(-time.Second))
					defer cancel()
					return dCtx
				},
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					fq1, fq2 := "r1.fq", "r2.fq"
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = &fq1, &fq2, nil
					return &mocks.MockCabgenPipeline{
						RunUnicyclerFunc: func(context.Context, int, string, string, string, string, string) (string, error) {
							return "", errors.New("signal: killed")
						},
					}
				},
				wantMsg:  pipeline.ErrAnalysisTimeout.Error(),
				wantStep: models.StepUnicycler,
			},
			{
				name: "Infra error falls back to standard step error",
				setup: func(rootDir string, mock *models.Analysis) pipeline.CabgenPipeline {
					mock.Type = models.AnalysisTypeGenome
					fq1, fq2 := "r1.fq", "r2.fq"
					mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = &fq1, &fq2, nil
					return &mocks.MockCabgenPipeline{
						RunUnicyclerFunc: func(context.Context, int, string, string, string, string, string) (string, error) {
							return "", errors.New("Command 'unicycler' failed: MemoryError: Cannot allocate memory")
						},
					}
				},
				wantMsg:  pipeline.ErrUnicycler.Error(),
				wantStep: models.StepUnicycler,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				rootDir := t.TempDir()
				mock := testmodels.CreateMockAnalysis()
				mock.Status = models.AnalysisStatusPending
				pl := tc.setup(rootDir, &mock)

				runCtx := ctx
				if tc.ctxFn != nil {
					runCtx = tc.ctxFn()
				}

				updated := (*models.Analysis)(nil)
				repo := newRepo(&updated, mock)

				svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
					&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
				err := svc.Run(runCtx, mock.ID)

				assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
				if assert.NotNil(t, updated) {
					assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
					assert.Equal(t, tc.wantStep, updated.Step)
					if assert.NotNil(t, updated.ErrorMessage) {
						assert.Equal(t, tc.wantMsg, *updated.ErrorMessage)
					}
				}
			})
		}
	})

	t.Run("Error - FastQC UpdateAnalysis DB Error Returns ErrFastQC", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1, mock.Sample.Fastq2 = &fq1, &fq2

		var calls int
		var updated *models.Analysis
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(context.Context, uuid.UUID) (*models.Analysis, error) {
				m := mock
				return &m, nil
			},
			UpdateAnalysisFunc: func(_ context.Context, a *models.Analysis) error {
				calls++
				if calls == 3 {
					return errors.New("db write error")
				}
				cp := *a
				updated = &cp
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunFastQCFunc: func(context.Context, string, string, string) (string, string, error) {
				return "out1.html", "out2.html", nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		if assert.NotNil(t, updated) {
			assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
			if assert.NotNil(t, updated.ErrorMessage) {
				assert.Equal(t, pipeline.ErrFastQC.Error(), *updated.ErrorMessage)
			}
		}
	})

	t.Run("Error - Genome CopyFile Failure Returns ErrPrepareFolders", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		fastaName := "contigs.fasta"
		mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = nil, nil, &fastaName

		// Creating a directory at the FASTA path makes os.Stat pass and CopyFile fail.
		fastaDir := filepath.Join(rootDir, "uploads", "users",
			mock.UserID.String(), "samples", mock.SampleID.String(), fastaName)
		assert.NoError(t, os.MkdirAll(fastaDir, 0755))

		updated := (*models.Analysis)(nil)
		repo := newRepo(&updated, mock)

		svc := services.NewAnalysisRunnerService(repo, nil, &mocks.MockCabgenPipeline{},
			&mocks.MockCommander{}, &mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		if assert.NotNil(t, updated) {
			assert.Equal(t, models.AnalysisStatusFailed, updated.Status)
			if assert.NotNil(t, updated.ErrorMessage) {
				assert.Equal(t, pipeline.ErrPrepareFolders.Error(), *updated.ErrorMessage)
			}
		}
	})
}

func TestAnalysisRunnerElapsedTimeRecording(t *testing.T) {
	ctx := context.Background()
	newRepo := func(updated **models.Analysis, mock models.Analysis) *mocks.MockAnalysisRepository {
		return &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(context.Context, uuid.UUID) (*models.Analysis, error) {
				m := mock
				return &m, nil
			},
			UpdateAnalysisFunc: func(_ context.Context, a *models.Analysis) error {
				cp := *a
				*updated = &cp
				return nil
			},
		}
	}

	t.Run("FastQC records StepFastQC", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1, mock.Sample.Fastq2 = &fq1, &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := newRepo(&updated, mock)

		var recorded []models.ElapsedTime
		etRepo := &mocks.MockElapsedTimeRepository{
			CreateElapsedTimeFunc: func(_ context.Context, et *models.ElapsedTime) error {
				recorded = append(recorded, *et)
				return nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, etRepo, &mocks.MockCabgenPipeline{},
			&mocks.MockCommander{}, &mocks.MockTaskQueue{}, zap.NewNop(),
			services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.Len(t, recorded, 1)
		assert.Equal(t, models.StepFastQC, recorded[0].Step)
		assert.GreaterOrEqual(t, recorded[0].Duration, int64(0))
		if assert.NotNil(t, recorded[0].AnalysisID) {
			assert.Equal(t, mock.ID, *recorded[0].AnalysisID)
		}
	})

	t.Run("Complete from reads records all 8 steps in order", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeComplete
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1, mock.Sample.Fastq2, mock.Sample.Fasta = &fq1, &fq2, nil
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := newRepo(&updated, mock)

		var steps []models.AnalysisStep
		etRepo := &mocks.MockElapsedTimeRepository{
			CreateElapsedTimeFunc: func(_ context.Context, et *models.ElapsedTime) error {
				steps = append(steps, et.Step)
				assert.GreaterOrEqual(t, et.Duration, int64(0))
				if assert.NotNil(t, et.AnalysisID) {
					assert.Equal(t, mock.ID, *et.AnalysisID)
				}
				return nil
			},
		}

		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunAbricateFunc: func(_ context.Context, _ int,
				_, _, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, etRepo, pl,
			&mocks.MockCommander{}, &mocks.MockTaskQueue{}, zap.NewNop(),
			services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.Equal(t, []models.AnalysisStep{
			models.StepFastQC,
			models.StepUnicycler,
			models.StepBakta,
			models.StepCheckM2,
			models.StepKraken2,
			models.StepSpecies,
			models.StepAbricate,
			models.StepCoverage,
		}, steps)
	})

	t.Run("CreateElapsedTime error logs warning without failing analysis", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1, mock.Sample.Fastq2 = &fq1, &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := newRepo(&updated, mock)

		etRepo := &mocks.MockElapsedTimeRepository{
			CreateElapsedTimeFunc: func(_ context.Context, _ *models.ElapsedTime) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAnalysisRunnerService(repo, etRepo, &mocks.MockCabgenPipeline{},
			&mocks.MockCommander{}, &mocks.MockTaskQueue{}, mockLogger,
			services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, updated) {
			assert.Equal(t, models.AnalysisStatusDone, updated.Status)
		}
		assert.GreaterOrEqual(t, logs.Len(), 1)
	})

	t.Run("Failed step does not record elapsed time for failed step", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1, mock.Sample.Fastq2 = &fq1, &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		updated := (*models.Analysis)(nil)
		repo := newRepo(&updated, mock)

		var recorded []models.ElapsedTime
		etRepo := &mocks.MockElapsedTimeRepository{
			CreateElapsedTimeFunc: func(_ context.Context, et *models.ElapsedTime) error {
				recorded = append(recorded, *et)
				return nil
			},
		}
		pl := &mocks.MockCabgenPipeline{
			RunFastQCFunc: func(context.Context, string, string, string) (string, string, error) {
				return "", "", errors.New("fastqc failed")
			},
		}

		svc := services.NewAnalysisRunnerService(repo, etRepo, pl,
			&mocks.MockCommander{}, &mocks.MockTaskQueue{}, zap.NewNop(),
			services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.ErrorIs(t, err, pipeline.ErrAnalysisRun)
		assert.Empty(t, recorded)
	})
}

func TestAnalysisRunnerFilenameSanitization(t *testing.T) {
	ctx := context.Background()

	t.Run("Unicycler output sanitizes OriginCode with spaces and parentheses", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		mock.Sample.OriginCode = "B380.16 (CBAS1071)"
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = nil
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		var capturedOutputFile string
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(context.Context, uuid.UUID) (*models.Analysis, error) {
				m := mock
				return &m, nil
			},
			UpdateAnalysisFunc: func(context.Context, *models.Analysis) error { return nil },
			UpdateSampleFunc:   func(context.Context, *models.Sample) error { return nil },
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunUnicyclerFunc: func(_ context.Context, _ int,
				_, _, _, _, outputFile string) (string, error) {
				capturedOutputFile = outputFile
				return outputFile, nil
			},
			RunAbricateFunc: func(_ context.Context, _ int,
				_, _, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.Equal(t, "B380.16_CBAS1071_assembly.fasta", capturedOutputFile)
	})

	t.Run("Pre-existing FASTA with spaces and parentheses is sanitized on copy to AssemblyDir", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		relFasta := createTestFasta(t, rootDir, mock.UserID,
			mock.SampleID, "B380.16 (CBAS1071)_assembly.fasta", ">seq1\nATCG\n")
		mock.Sample.Fastq1 = nil
		mock.Sample.Fastq2 = nil
		mock.Sample.Fasta = &relFasta

		var baktaInputPath string
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(context.Context, uuid.UUID) (*models.Analysis, error) {
				m := mock
				return &m, nil
			},
			UpdateAnalysisFunc: func(context.Context, *models.Analysis) error { return nil },
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunBaktaFunc: func(_ context.Context, _ int, assembly, _ string) error {
				baktaInputPath = assembly
				assert.FileExists(t, assembly)
				return nil
			},
			RunAbricateFunc: func(_ context.Context, _ int,
				_, _, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.Equal(t, "B380.16_CBAS1071_assembly.fasta", filepath.Base(baktaInputPath))
	})

	t.Run("Unicycler falls back to SampleID when sanitized OriginCode is empty", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeGenome
		mock.Status = models.AnalysisStatusPending
		mock.Sample.OriginCode = "() "
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		mock.Sample.Fasta = nil
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		var capturedOutputFile string
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(context.Context, uuid.UUID) (*models.Analysis, error) {
				m := mock
				return &m, nil
			},
			UpdateAnalysisFunc: func(context.Context, *models.Analysis) error { return nil },
			UpdateSampleFunc:   func(context.Context, *models.Sample) error { return nil },
		}
		pl := &mocks.MockCabgenPipeline{
			Config: pipeline.ToolsConfig{
				ResfinderDBPath: newResfinderRef(t),
			},
			RunUnicyclerFunc: func(_ context.Context, _ int,
				_, _, _, _, outputFile string) (string, error) {
				capturedOutputFile = outputFile
				return outputFile, nil
			},
			RunAbricateFunc: func(_ context.Context, _ int,
				_, _, outputFile string) error {
				return writeAbricateOutput(outputFile)
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, pl, &mocks.MockCommander{},
			&mocks.MockTaskQueue{}, zap.NewNop(), services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		assert.Equal(t, mock.SampleID.String()+"_assembly.fasta", capturedOutputFile)
	})

	t.Run("ZIP filename sanitizes OriginCode with spaces and parentheses", func(t *testing.T) {
		rootDir := t.TempDir()
		mock := testmodels.CreateMockAnalysis()
		mock.Type = models.AnalysisTypeFastQC
		mock.Status = models.AnalysisStatusPending
		mock.Sample.OriginCode = "B380.16 (CBAS1071)"
		fq1, fq2 := "r1.fq", "r2.fq"
		mock.Sample.Fastq1 = &fq1
		mock.Sample.Fastq2 = &fq2
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq1)
		createTestFastq(t, rootDir, mock.UserID, mock.SampleID, fq2)

		var updated *models.Analysis
		repo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(context.Context, uuid.UUID) (*models.Analysis, error) {
				m := mock
				return &m, nil
			},
			UpdateAnalysisFunc: func(_ context.Context, a *models.Analysis) error {
				cp := *a
				updated = &cp
				return nil
			},
		}

		svc := services.NewAnalysisRunnerService(repo, nil, &mocks.MockCabgenPipeline{},
			&mocks.MockCommander{}, &mocks.MockTaskQueue{}, zap.NewNop(),
			services.AnalysisRunnerConfig{RootDir: rootDir, AnalysisConcurrency: 4})
		err := svc.Run(ctx, mock.ID)

		assert.NoError(t, err)
		if assert.NotNil(t, updated) && assert.NotNil(t, updated.ResultsZipPath) {
			assert.Equal(t, "B380.16_CBAS1071_FASTQC_results.zip",
				filepath.Base(*updated.ResultsZipPath))
		}
	})
}
