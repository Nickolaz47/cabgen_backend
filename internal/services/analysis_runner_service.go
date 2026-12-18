package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/pipeline"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

const SecondarySpeciesContaminationThreshold = 5.0

var (
	versionsOnce sync.Once
	versions     []pipeline.ToolVersion
)

type AnalysisRunnerFolders struct {
	QCDir       string
	AssemblyDir string
	AMRDir      string
}

type AnalysisRunnerConfig struct {
	RootDir             string
	AnalysisConcurrency int
}

type AnalysisRunnerService struct {
	Repo            AnalysisRepository
	ElapsedTimeRepo ElapsedTimeRepository
	Pipeline        pipeline.CabgenPipeline
	Commander       pipeline.Commander
	AsynqClient     TaskQueue
	Logger          *zap.Logger
	Config          AnalysisRunnerConfig
}

func NewAnalysisRunnerService(
	repo AnalysisRepository,
	elapsedTimeRepo ElapsedTimeRepository,
	pipeline pipeline.CabgenPipeline,
	commander pipeline.Commander,
	asynqClient TaskQueue,
	logger *zap.Logger,
	cfg AnalysisRunnerConfig) *AnalysisRunnerService {
	if cfg.AnalysisConcurrency <= 0 {
		cfg.AnalysisConcurrency = 1
	}
	return &AnalysisRunnerService{
		Repo:            repo,
		ElapsedTimeRepo: elapsedTimeRepo,
		Pipeline:        pipeline,
		Commander:       commander,
		AsynqClient:     asynqClient,
		Logger:          logger,
		Config:          cfg,
	}
}

func (s *AnalysisRunnerService) prepareFolders(ctx context.Context,
	userID, sampleID, analysisID string) (*AnalysisRunnerFolders, error) {
	rootDir := filepath.Join(s.Config.RootDir, "uploads", "users", userID,
		"samples", sampleID, "analyses", analysisID)

	qcDir := filepath.Join(rootDir, "qc")
	assemblyDir := filepath.Join(rootDir, "assembly")
	amrDir := filepath.Join(rootDir, "amr")

	for _, dir := range []string{qcDir, assemblyDir, amrDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "prepareFolders",
				logging.CreateFolderError, err,
			)...)
			return nil, apperrors.ErrCreateFolder
		}
	}

	return &AnalysisRunnerFolders{
		QCDir: qcDir, AssemblyDir: assemblyDir, AMRDir: amrDir,
	}, nil
}

func (s *AnalysisRunnerService) getVersions(ctx context.Context,
) {
	versionsOnce.Do(func() {
		versions = pipeline.GetBioinfoProgramVersions(ctx, s.Commander)
	})
}

func (s *AnalysisRunnerService) runFastQC(ctx context.Context,
	analysis *models.Analysis, outputDir string) error {
	s.updateStep(ctx, analysis, models.StepFastQC)
	s.Logger.Info("Started FastQC step",
		logging.ServiceInfoLogging(ctx, "AnalysisRunnerService", "runFastQC",
			"CabgenPipeline",
			zap.String("analysis_id", analysis.ID.String()),
			zap.String("step", string(models.StepFastQC)))...,
	)

	fastq1Path, ok := utils.ResolveSampleFilePath(
		s.Config.RootDir,
		analysis.UserID.String(),
		analysis.SampleID.String(),
		*analysis.Sample.Fastq1,
		"fastq", "",
	)
	if !ok {
		s.Logger.Error("Failed FastQC step - file not found",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runFastQC",
				logging.MissingFileError,
				fmt.Errorf("fastq1 file not found: %s", *analysis.Sample.Fastq1),
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		return pipeline.ErrFileNotFound
	}
	fastq2Path, ok := utils.ResolveSampleFilePath(
		s.Config.RootDir,
		analysis.UserID.String(),
		analysis.SampleID.String(),
		*analysis.Sample.Fastq2,
		"fastq", "",
	)
	if !ok {
		s.Logger.Error("Failed FastQC step - file not found",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runFastQC",
				logging.MissingFileError,
				fmt.Errorf("fastq2 file not found: %s", *analysis.Sample.Fastq2),
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		return pipeline.ErrFileNotFound
	}

	stepStart := time.Now()
	fastqc1, fastqc2, err := s.Pipeline.RunFastQC(
		ctx, fastq1Path, fastq2Path, outputDir)
	if err != nil {
		s.Logger.Error("Failed FastQC step",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runFastQC",
				logging.AnalysisRunError, err,
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		if userErr := pipeline.ExtractUserError(err); userErr != nil {
			return userErr
		}
		return pipeline.ErrFastQC
	}
	s.recordElapsedTime(ctx, analysis.ID, models.StepFastQC, stepStart)

	analysis.FastQC1 = &fastqc1
	analysis.FastQC2 = &fastqc2
	if err := s.Repo.UpdateAnalysis(ctx, analysis); err != nil {
		s.Logger.Error("Failed to update analysis in FastQC step",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runFastQC",
				logging.DatabaseError, err,
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		return pipeline.ErrFastQC
	}

	return nil
}

func (s *AnalysisRunnerService) runGenome(ctx context.Context,
	analysis *models.Analysis, results *models.AnalysisResults,
	folders *AnalysisRunnerFolders) error {
	s.Logger.Info("Started Genome step",
		logging.ServiceInfoLogging(ctx, "AnalysisRunnerService", "runGenome",
			"CabgenPipeline",
			zap.String("analysis_id", analysis.ID.String()),
			zap.String("step", string(models.StepUnicycler)))...,
	)

	// Using 80% of total cores
	threads := int(math.Round(
		(float64(runtime.NumCPU()) * 0.8) /
			float64(s.Config.AnalysisConcurrency)))
	var assemblyPath *string

	if analysis.Sample.Fasta != nil {
		resolved, ok := utils.ResolveSampleFilePath(
			s.Config.RootDir,
			analysis.UserID.String(),
			analysis.SampleID.String(),
			*analysis.Sample.Fasta,
			"fasta", analysis.ID.String(),
		)
		if !ok {
			s.Logger.Warn("FASTA file not found, falling back to reads",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.MissingFileError, fmt.Errorf("file not found"),
					zap.String("analysis_id", analysis.ID.String()),
					zap.String("fasta", *analysis.Sample.Fasta),
				)...)
			analysis.Sample.Fasta = nil
		} else {
			safeName := utils.SanitizeFilename(
				filepath.Base(*analysis.Sample.Fasta))
			if safeName == "" {
				safeName = analysis.SampleID.String() + "_assembly.fasta"
			}
			dst := filepath.Join(folders.AssemblyDir, safeName)
			if resolved != dst {
				if err := utils.CopyFile(resolved, dst); err != nil {
					s.Logger.Error("Failed to copy assembly for genome step",
						logging.ServiceLogging(ctx,
							"AnalysisRunnerService", "runGenome",
							logging.CopyFileError, err,
							zap.String("analysis_id", analysis.ID.String()),
						)...)
					return pipeline.ErrPrepareFolders
				}
			}
			assemblyPath = &dst
		}
	}

	if analysis.Sample.Fastq1 != nil && analysis.Sample.Fastq2 != nil &&
		analysis.Sample.Fasta == nil {
		s.updateStep(ctx, analysis, models.StepUnicycler)

		fastq1Path, ok := utils.ResolveSampleFilePath(
			s.Config.RootDir,
			analysis.UserID.String(),
			analysis.SampleID.String(),
			*analysis.Sample.Fastq1,
			"fastq", "",
		)
		if !ok {
			s.Logger.Error("Failed Genome step - file not found",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.MissingFileError,
					fmt.Errorf("fastq1 file not found: %s", *analysis.Sample.Fastq1),
					zap.String("analysis_id", analysis.ID.String()),
				)...)
			return pipeline.ErrFileNotFound
		}
		fastq2Path, ok := utils.ResolveSampleFilePath(
			s.Config.RootDir,
			analysis.UserID.String(),
			analysis.SampleID.String(),
			*analysis.Sample.Fastq2,
			"fastq", "",
		)
		if !ok {
			s.Logger.Error("Failed Genome step - file not found",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.MissingFileError,
					fmt.Errorf("fastq2 file not found: %s", *analysis.Sample.Fastq2),
					zap.String("analysis_id", analysis.ID.String()),
				)...)
			return pipeline.ErrFileNotFound
		}

		safeOrigin := utils.SanitizeFilename(analysis.Sample.OriginCode)
		if safeOrigin == "" {
			safeOrigin = analysis.SampleID.String()
		}
		assemblyOutPath := fmt.Sprintf("%s_assembly.fasta", safeOrigin)
		unicyclerStart := time.Now()
		assembly, err := s.Pipeline.RunUnicycler(ctx, threads,
			fastq1Path, fastq2Path,
			s.Pipeline.GetConfig().SpadesPath, folders.AssemblyDir,
			assemblyOutPath)
		if err != nil {
			s.Logger.Error("Failed Genome step - Unicycler",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.AnalysisRunError, err,
					zap.String("analysis_id", analysis.ID.String()),
				)...)
			if userErr := pipeline.ExtractUserError(err); userErr != nil {
				return userErr
			}
			return pipeline.ErrUnicycler
		}
		s.recordElapsedTime(ctx, analysis.ID, models.StepUnicycler, unicyclerStart)
		assemblyPath = &assembly
		assemblyFileName := filepath.Base(assembly)
		analysis.Sample.Fasta = &assemblyFileName

		if err := s.Repo.UpdateSample(ctx, &analysis.Sample); err != nil {
			s.Logger.Warn("Failed to persist assembly path to sample",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.AnalysisRunError, err,
					zap.String("analysis_id", analysis.ID.String()),
				)...)
		}
	}

	if assemblyPath == nil {
		s.Logger.Error("Failed Genome step - no input files",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runGenome",
				logging.MissingFileError,
				fmt.Errorf("no input files: need FASTA or FASTQ pair"),
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		return pipeline.ErrFileNotFound
	}

	baktaOutDir := filepath.Join(folders.AssemblyDir, "bakta")
	s.updateStep(ctx, analysis, models.StepBakta)
	baktaStart := time.Now()
	if err := s.Pipeline.RunBakta(ctx, threads, *assemblyPath,
		baktaOutDir); err != nil {
		s.Logger.Error("Failed Genome step - Bakta",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runGenome",
				logging.AnalysisRunError, err,
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		if userErr := pipeline.ExtractUserError(err); userErr != nil {
			return userErr
		}
		return pipeline.ErrBakta
	}
	s.recordElapsedTime(ctx, analysis.ID, models.StepBakta, baktaStart)

	checkm2Output := filepath.Join(folders.AssemblyDir, "checkm2_output")
	s.updateStep(ctx, analysis, models.StepCheckM2)
	checkm2Start := time.Now()
	checkm2Result, err := s.Pipeline.RunCheckM2(ctx, threads,
		folders.AssemblyDir, checkm2Output)
	if err != nil {
		s.Logger.Error("Failed Genome step - CheckM2",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runGenome",
				logging.AnalysisRunError, err,
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		if userErr := pipeline.ExtractUserError(err); userErr != nil {
			return userErr
		}
		return pipeline.ErrCheckM2
	}
	s.recordElapsedTime(ctx, analysis.ID, models.StepCheckM2, checkm2Start)

	if checkm2Result != nil {
		results.CheckM2Completeness = checkm2Result.Completeness
		results.CheckM2Contamination = checkm2Result.Contamination
		results.CheckM2GenomeSize = checkm2Result.GenomeSize
		results.CheckM2Contigs = checkm2Result.Contigs
		results.CheckM2N50 = checkm2Result.N50
	}

	s.updateStep(ctx, analysis, models.StepKraken2)
	kraken2Start := time.Now()
	krakenResult1, krakenResult2, err := s.Pipeline.RunKraken2(ctx, threads,
		*assemblyPath, folders.AssemblyDir)
	if err != nil {
		s.Logger.Error("Failed Genome step - Kraken2",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "runGenome",
				logging.AnalysisRunError, err,
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		if userErr := pipeline.ExtractUserError(err); userErr != nil {
			return userErr
		}
		return pipeline.ErrKraken2
	}
	s.recordElapsedTime(ctx, analysis.ID, models.StepKraken2, kraken2Start)

	if krakenResult1 != nil {
		s.updateStep(ctx, analysis, models.StepSpecies)
		speciesStart := time.Now()
		speciesResult, err := s.Pipeline.ProcessSpecies(ctx, threads,
			analysis.SampleID.String(), krakenResult1.Name, *assemblyPath,
			folders.AssemblyDir)
		if err != nil {
			s.Logger.Error("Failed Genome step - Species",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.AnalysisRunError, err,
					zap.String("analysis_id", analysis.ID.String()),
				)...)
			return pipeline.ErrSpecies
		}
		s.recordElapsedTime(ctx, analysis.ID, models.StepSpecies, speciesStart)

		if speciesResult != nil {
			results.PrimarySpeciesName = speciesResult.DisplayName
			results.MLST = speciesResult.MLSTSpecies
			results.PoliMutations = speciesResult.PoliMutations
			results.OtherMutations = speciesResult.OtherMutations
		}
	}

	if krakenResult2 != nil {
		contamination, err := strconv.ParseFloat(
			results.CheckM2Contamination, 32)
		if err != nil {
			s.Logger.Warn("Invalid CheckM2 contamination value",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.AnalysisRunError, err,
					zap.String("analysis_id", analysis.ID.String()),
					zap.String("contamination", results.CheckM2Contamination),
				)...)
		}
		if contamination > SecondarySpeciesContaminationThreshold {
			results.SecondarySpeciesName = krakenResult2.Name
		}
	}

	abricateInput := filepath.Join(baktaOutDir, "genome.fna")
	abricateDBs := map[string]string{
		"resfinder": filepath.Join(folders.AMRDir, fmt.Sprintf(
			"%s_outAbricateRes", analysis.SampleID.String())),
		"vfdb": filepath.Join(folders.AMRDir, fmt.Sprintf(
			"%s_outAbricateVFDB", analysis.SampleID.String())),
		"plasmidfinder": filepath.Join(folders.AMRDir, fmt.Sprintf(
			"%s_outAbricatePlasmid", analysis.SampleID.String())),
	}
	s.updateStep(ctx, analysis, models.StepAbricate)
	abricateStart := time.Now()
	for db, outputFile := range abricateDBs {
		if err := s.Pipeline.RunAbricate(ctx, threads, db, abricateInput,
			outputFile); err != nil {
			s.Logger.Error("Failed Genome step - Abricate",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.AnalysisRunError, err,
					zap.String("analysis_id", analysis.ID.String()),
					zap.String("db", db),
				)...)
			if userErr := pipeline.ExtractUserError(err); userErr != nil {
				return userErr
			}
			return pipeline.ErrAbricate
		}

		rawResult, err := pipeline.GetAbricateResult(outputFile, db)
		if err != nil {
			s.Logger.Error("Failed Genome step - Abricate Result",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.AnalysisRunError, err,
					zap.String("analysis_id", analysis.ID.String()),
					zap.String("db", db),
				)...)
			return pipeline.ErrAbricate
		}

		switch db {
		case "resfinder":
			genes, err := pipeline.ProcessResfinder(rawResult,
				s.Pipeline.GetConfig().ResfinderDBPath)
			if err != nil {
				s.Logger.Error("Failed Genome step - ProcessResfinder",
					logging.ServiceLogging(ctx,
						"AnalysisRunnerService", "runGenome",
						logging.AnalysisRunError, err,
						zap.String("analysis_id", analysis.ID.String()),
					)...)
				return pipeline.ErrAbricate
			}
			results.AcquiredResistance = genes
		case "vfdb":
			results.VFDB = pipeline.ProcessVFDB(rawResult)
		case "plasmidfinder":
			results.PlasmidFinder = pipeline.ProcessPlasmidFinder(rawResult)
		}
	}
	s.recordElapsedTime(ctx, analysis.ID, models.StepAbricate, abricateStart)

	genomeSize, _ := strconv.Atoi(results.CheckM2GenomeSize)
	if analysis.Sample.Fastq1 != nil && analysis.Sample.Fastq2 != nil &&
		genomeSize > 0 {
		s.updateStep(ctx, analysis, models.StepCoverage)
		fastq1Path, ok := utils.ResolveSampleFilePath(
			s.Config.RootDir,
			analysis.UserID.String(),
			analysis.SampleID.String(),
			*analysis.Sample.Fastq1,
			"fastq", "",
		)
		if !ok {
			s.Logger.Error("Failed Genome step - Coverage file not found",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.MissingFileError,
					fmt.Errorf("fastq1 file not found: %s", *analysis.Sample.Fastq1),
					zap.String("analysis_id", analysis.ID.String()),
				)...)
			return pipeline.ErrFileNotFound
		}
		fastq2Path, ok := utils.ResolveSampleFilePath(
			s.Config.RootDir,
			analysis.UserID.String(),
			analysis.SampleID.String(),
			*analysis.Sample.Fastq2,
			"fastq", "",
		)
		if !ok {
			s.Logger.Error("Failed Genome step - Coverage file not found",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.MissingFileError,
					fmt.Errorf("fastq2 file not found: %s", *analysis.Sample.Fastq2),
					zap.String("analysis_id", analysis.ID.String()),
				)...)
			return pipeline.ErrFileNotFound
		}
		coverageStart := time.Now()
		coverage, err := pipeline.CalculateCoverage(
			fastq1Path, fastq2Path, int64(genomeSize))
		if err != nil {
			s.Logger.Error("Failed Genome step - CalculateCoverage",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "runGenome",
					logging.AnalysisRunError, err,
					zap.String("analysis_id", analysis.ID.String()),
				)...)
		} else {
			s.recordElapsedTime(ctx, analysis.ID, models.StepCoverage, coverageStart)
			results.Coverage = coverage
		}
	}

	return nil
}

func (s *AnalysisRunnerService) runComplete(ctx context.Context,
	analysis *models.Analysis, results *models.AnalysisResults,
	folders *AnalysisRunnerFolders) error {

	if err := s.runFastQC(ctx, analysis, folders.QCDir); err != nil {
		return err
	}

	if err := s.runGenome(ctx, analysis, results, folders); err != nil {
		return err
	}

	return nil
}

func (s *AnalysisRunnerService) updateStep(ctx context.Context,
	analysis *models.Analysis, step models.AnalysisStep) {
	analysis.Step = step
	if err := s.Repo.UpdateAnalysis(ctx, analysis); err != nil {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "updateStep",
			logging.DatabaseError, err,
		)...)
	}
}

func (s *AnalysisRunnerService) recordElapsedTime(ctx context.Context,
	analysisID uuid.UUID, step models.AnalysisStep, start time.Time) {
	if s.ElapsedTimeRepo == nil {
		return
	}
	et := models.ElapsedTime{
		Step:       step,
		Duration:   time.Since(start).Milliseconds(),
		AnalysisID: &analysisID,
	}
	if err := s.ElapsedTimeRepo.CreateElapsedTime(ctx, &et); err != nil {
		s.Logger.Warn("Failed to record step elapsed time",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "recordElapsedTime",
				logging.DatabaseError, err,
				zap.String("analysis_id", analysisID.String()),
				zap.String("step", string(step)),
			)...)
	}
}

func (s *AnalysisRunnerService) finalizeAnalysis(ctx context.Context,
	analysis *models.Analysis, results *models.AnalysisResults, runErr error) {
	finished := time.Now()
	analysis.FinishedAt = &finished

	results.Versions = versions

	if runErr != nil {
		analysis.Status = models.AnalysisStatusFailed
		msg := runErr.Error()
		analysis.ErrorMessage = &msg
	} else {
		analysis.Status = models.AnalysisStatusDone
		analysis.Step = ""
	}

	jsonData, err := json.Marshal(results)
	if err != nil {
		s.Logger.Warn("Failed to marshal analysis results",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "finalizeAnalysis",
				logging.AnalysisRunError, err,
				zap.String("analysis_id", analysis.ID.String()),
			)...)
	} else {
		analysis.Metrics = jsonData
	}

	if analysis.Status == models.AnalysisStatusDone {
		s.zipAnalysisResults(ctx, analysis)
	}

	if err := s.Repo.UpdateAnalysis(ctx, analysis); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "Run",
			logging.DatabaseError, err,
		)...)
	}
}

func (s *AnalysisRunnerService) zipAnalysisResults(ctx context.Context,
	analysis *models.Analysis) {
	analysisFolder := filepath.Join(s.Config.RootDir, "uploads", "users",
		analysis.UserID.String(), "samples", analysis.SampleID.String(),
		"analyses", analysis.ID.String())

	zipName := utils.SanitizeFilename(analysis.Sample.OriginCode) + "_" +
		string(analysis.Type) + "_results.zip"
	zipPath := filepath.Join(analysisFolder, zipName)
	if err := utils.ZipSubdirectories(analysisFolder,
		[]string{"qc", "assembly", "amr"}, zipPath); err != nil {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "zipAnalysisResults",
			logging.CreateFolderError, err,
		)...)
		return
	}

	analysis.ResultsZipPath = &zipPath

	assemblySafeToDelete := s.persistAssemblyForReuse(ctx, analysis,
		analysisFolder)

	if err := os.RemoveAll(filepath.Join(analysisFolder, "amr")); err != nil {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "zipAnalysisResults",
			logging.DeleteFolderError, err,
			zap.String("analysis_id", analysis.ID.String()),
		)...)
	}

	if assemblySafeToDelete {
		if err := os.RemoveAll(filepath.Join(analysisFolder, "assembly")); err != nil {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "zipAnalysisResults",
				logging.DeleteFolderError, err,
				zap.String("analysis_id", analysis.ID.String()),
			)...)
		}
	}
}

func (s *AnalysisRunnerService) persistAssemblyForReuse(ctx context.Context,
	analysis *models.Analysis, analysisFolder string) bool {
	if analysis.Sample.Fasta == nil {
		return true
	}

	sampleDir := filepath.Join(s.Config.RootDir, "uploads", "users",
		analysis.UserID.String(), "samples", analysis.SampleID.String())
	samplePath := filepath.Join(sampleDir, *analysis.Sample.Fasta)
	if _, err := os.Stat(samplePath); err == nil {
		return true
	}

	assemblyPath := filepath.Join(analysisFolder, "assembly",
		*analysis.Sample.Fasta)
	if _, err := os.Stat(assemblyPath); err != nil {
		return true
	}

	if err := utils.CopyFile(assemblyPath, samplePath); err != nil {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "persistAssemblyForReuse",
			logging.CopyFileError, err,
			zap.String("analysis_id", analysis.ID.String()),
			zap.String("sample_id", analysis.SampleID.String()),
		)...)
		return false
	}

	return true
}

func (s *AnalysisRunnerService) Run(ctx context.Context,
	analysisID uuid.UUID) error {
	analysis, err := s.Repo.GetAnalysisByID(ctx, analysisID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "Run", logging.OrphanTaskSkip,
			fmt.Errorf("analysis %s no longer exists", analysisID),
			zap.String("analysis_id", analysisID.String()),
		)...)
		return nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "Run",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if analysis.Status != models.AnalysisStatusPending {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "Run", logging.OrphanTaskSkip,
			fmt.Errorf("analysis %s is no longer pending", analysisID),
			zap.String("analysis_id", analysisID.String()),
			zap.String("status", string(analysis.Status)),
		)...)
		return nil
	}

	s.getVersions(ctx)

	start := time.Now()
	analysis.Status = models.AnalysisStatusRunning
	analysis.StartedAt = &start
	if err := s.Repo.UpdateAnalysis(ctx, analysis); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisRunnerService", "Run",
			logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	var results models.AnalysisResults

	var runErr error
	folders, err := s.prepareFolders(ctx, analysis.UserID.String(),
		analysis.SampleID.String(), analysis.ID.String())
	if err != nil {
		s.Logger.Error("Failed to prepare folders",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "Run",
				logging.CreateFolderError, err,
				zap.String("analysis_id", analysisID.String()),
			)...)
		runErr = pipeline.ErrPrepareFolders
	} else {
		s.Logger.Info("Analysis started",
			logging.ServiceInfoLogging(ctx, "AnalysisRunnerService", "Run",
				"CabgenPipeline",
				zap.String("analysis_id", analysisID.String()),
				zap.String("type", string(analysis.Type)))...,
		)

		switch analysis.Type {
		case models.AnalysisTypeFastQC:
			runErr = s.runFastQC(ctx, analysis, folders.QCDir)
		case models.AnalysisTypeGenome:
			runErr = s.runGenome(ctx, analysis, &results, folders)
		case models.AnalysisTypeComplete:
			runErr = s.runComplete(ctx, analysis, &results, folders)
		default:
			s.Logger.Error("Unknown analysis type",
				logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "Run",
					logging.AnalysisRunError,
					fmt.Errorf("unknown type: %s", analysis.Type),
					zap.String("analysis_id", analysisID.String()),
					zap.String("type", string(analysis.Type)),
				)...)
			runErr = pipeline.ErrUnknownAnalysisType
		}
	}

	if runErr != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		runErr = pipeline.ErrAnalysisTimeout
	}

	// Detach from task deadline so finalize + email survive a timeout kill.
	ctx = context.WithoutCancel(ctx)

	s.finalizeAnalysis(ctx, analysis, &results, runErr)

	shouldEnqueueEmail := runErr == nil
	if !shouldEnqueueEmail {
		if retryCount, ok := asynq.GetRetryCount(ctx); ok {
			if maxRetry, ok := asynq.GetMaxRetry(ctx); ok {
				shouldEnqueueEmail = retryCount >= maxRetry
			}
		}
	}

	if shouldEnqueueEmail {
		task, err := tasks.NewAnalysisDoneEmailTask(analysisID)
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "Run", logging.AsynqTaskError, err,
			)...)
		} else {
			info, err := s.AsynqClient.EnqueueContext(ctx, task,
				asynq.Queue(tasks.QueueEmail))
			if err != nil {
				s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
					"AnalysisRunnerService", "Run",
					logging.RedisDispatchError, err,
				)...)
			} else {
				s.Logger.Info("Redis Task Info",
					logging.ServiceInfoLogging(ctx,
						"AnalysisRunnerService", "Run",
						logging.TaskEnqueuedSuccess,
						zap.String("task_id", info.ID),
						zap.String("queue", info.Queue),
					)...)
			}
		}
	}

	if runErr != nil {
		s.Logger.Error("Analysis failed",
			logging.ServiceLogging(ctx,
				"AnalysisRunnerService", "Run",
				logging.AnalysisRunError, runErr,
				zap.String("analysis_id", analysisID.String()),
				zap.Duration("duration", time.Since(start)),
			)...)
		return pipeline.ErrAnalysisRun
	}

	s.Logger.Info("Analysis completed",
		logging.ServiceInfoLogging(ctx, "AnalysisRunnerService", "Run",
			"CabgenPipeline",
			zap.String("analysis_id", analysisID.String()),
			zap.Duration("duration", time.Since(start)))...,
	)

	return nil
}
