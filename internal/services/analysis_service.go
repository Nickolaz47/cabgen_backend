package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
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

type AnalysisService interface {
	FindAll(ctx context.Context, userID uuid.UUID, filter models.AnalysisFilter,
		offset int, language string) (
		[]models.AnalysisResponse, int, error)
	FindByID(ctx context.Context, analysisID, userID uuid.UUID,
		language string) (*models.AnalysisResponse, error)
	FindManyByIDs(ctx context.Context, analysisIDs []uuid.UUID,
		userID uuid.UUID, language string) ([]models.AnalysisResponse, error)
	Create(ctx context.Context, input models.AnalysisCreateDTO,
		language string) (*models.AnalysisResponse, error)
	CreateBatch(ctx context.Context,
		input models.AnalysisCreateBatchDTO, language string) (
		[]models.AnalysisResponse, error)
	Update(ctx context.Context, analysisID uuid.UUID,
		input models.AdminAnalysisUpdateInput, language string) (
		*models.AnalysisResponse, error)
	Delete(ctx context.Context, analysisID, userID uuid.UUID) error
	DownloadZip(ctx context.Context, analysisID, userID uuid.UUID) (string,
		error)
	DownloadBatchTSV(ctx context.Context, analysisIDs []uuid.UUID,
		userID uuid.UUID, language string) ([]models.AnalysisResponse, error)
	DownloadDashboardTSV(ctx context.Context) ([]models.Analysis, error)
}

type analysisService struct {
	Repo       AnalysisRepository
	SampleRepo SampleRepository
	UserRepo   UserRepository
	Tasks      TaskQueue

	Logger  *zap.Logger
	RootDir string
}

func NewAnalysisService(
	repo AnalysisRepository,
	sampleRepo SampleRepository,
	userRepo UserRepository,
	taskQueue TaskQueue,

	logger *zap.Logger,
	rootDir string,
) AnalysisService {
	return &analysisService{
		Repo:       repo,
		SampleRepo: sampleRepo,
		UserRepo:   userRepo,
		Tasks:      taskQueue,

		Logger:  logger,
		RootDir: rootDir,
	}
}

func (s *analysisService) getAnalysisFolderPath(
	userID, sampleID, analysisID uuid.UUID) string {
	return filepath.Join(
		s.RootDir,
		"uploads",
		"users", userID.String(),
		"samples", sampleID.String(),
		"analyses", analysisID.String(),
	)
}

func (s *analysisService) rollbackScheduledTasks(
	ctx context.Context, scheduled []*asynq.TaskInfo) {
	for _, info := range scheduled {
		DeleteScheduledTask(ctx, s.Tasks, s.Logger,
			"AnalysisService", "CreateBatch",
			tasks.QueueAnalysis, info.ID)
	}
}

func sampleDisplayName(sample *models.Sample) string {
	if sample == nil {
		return ""
	}

	return sample.OriginCode
}

func wrapBatchSampleError(err error, sampleID uuid.UUID,
	sample *models.Sample) error {
	return &apperrors.AnalysisBatchSampleError{
		SampleID:   sampleID,
		SampleName: sampleDisplayName(sample),
		Err:        err,
	}
}

func (s *analysisService) validateAnalysisCreation(ctx context.Context,
	analysisType models.AnalysisType, sampleID, userID uuid.UUID) (
	*models.Analysis, *models.Sample, *models.User, error) {
	sample, err := s.SampleRepo.GetSampleByID(ctx, sampleID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AnalysisService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, nil, nil, apperrors.ErrSampleNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AnalysisService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, nil, nil, apperrors.ErrInternal
	}

	if sample.Fastq1 == nil && sample.Fastq2 == nil &&
		sample.Fasta == nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AnalysisService", "Create",
				logging.MissingFileError, apperrors.ErrMissingFiles,
			)...)
		return nil, sample, nil, apperrors.ErrMissingFiles
	}

	switch analysisType {
	case models.AnalysisTypeFastQC, models.AnalysisTypeComplete:
		if sample.Fastq1 == nil {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AnalysisService", "Create",
					logging.MissingFileError, apperrors.ErrMissingFastq1,
				)...)
			return nil, sample, nil, apperrors.ErrMissingFastq1
		}
		if sample.Fastq2 == nil {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AnalysisService", "Create",
					logging.MissingFileError, apperrors.ErrMissingFastq2,
				)...)
			return nil, sample, nil, apperrors.ErrMissingFastq2
		}
	case models.AnalysisTypeGenome:
		if (sample.Fastq1 == nil || sample.Fastq2 == nil) &&
			sample.Fasta == nil {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AnalysisService", "Create",
					logging.MissingFileError, apperrors.ErrMissingFiles,
				)...)
			return nil, sample, nil, apperrors.ErrMissingFiles
		}
	}

	user, err := s.UserRepo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AnalysisService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, sample, nil, apperrors.ErrUserNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AnalysisService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, sample, nil, apperrors.ErrInternal
	}

	analysisToCreate := models.Analysis{
		Type:     analysisType,
		Status:   models.AnalysisStatusPending,
		SampleID: sample.ID,
		UserID:   userID,
	}

	count, err := s.Repo.CountAnalysesBySample(ctx, analysisToCreate.SampleID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Create",
			logging.DatabaseError, err,
		)...)
		return nil, sample, nil, apperrors.ErrInternal
	}

	if count >= apperrors.MaxAnalysesPerSample {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Create",
			logging.AnalysisSampleLimitError, apperrors.ErrAnalysisSampleLimit,
		)...)
		return nil, sample, nil, apperrors.ErrAnalysisSampleLimit
	}

	id, err := uuid.NewV7()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Create", logging.GenerateIDError, err,
		)...)
		return nil, sample, nil, apperrors.ErrInternal
	}
	analysisToCreate.ID = id

	return &analysisToCreate, sample, user, nil
}

func (s *analysisService) FindAll(ctx context.Context, userID uuid.UUID,
	filter models.AnalysisFilter, offset int, language string) (
	[]models.AnalysisResponse, int, error) {
	analyses, total, err := s.Repo.GetAnalyses(ctx, userID, filter,
		ListPageLimit, offset)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "FindAll",
			logging.DatabaseError, err,
		)...)
		return nil, 0, apperrors.ErrInternal
	}

	responses := make([]models.AnalysisResponse, len(analyses))
	for i, analysis := range analyses {
		responses[i] = analysis.ToResponse(language)
	}

	return responses, TotalPages(total), nil
}

func (s *analysisService) FindManyByIDs(ctx context.Context,
	analysisIDs []uuid.UUID, userID uuid.UUID, language string) (
	[]models.AnalysisResponse, error) {
	if len(analysisIDs) > models.AnalysesByBatch {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "FindManyByIDs",
			logging.ExceededDownloadLimitError, apperrors.ErrExceededDownloadLimit,
		)...)
		return nil, apperrors.ErrExceededDownloadLimit
	}

	if len(analysisIDs) == 0 {
		return []models.AnalysisResponse{}, nil
	}

	analyses, err := s.Repo.GetAnalysesByIDs(ctx, analysisIDs, userID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "FindManyByIDs",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	var responses []models.AnalysisResponse
	for _, a := range analyses {
		responses = append(responses, a.ToResponse(language))
	}
	return responses, nil
}

func (s *analysisService) FindByID(ctx context.Context, analysisID,
	userID uuid.UUID, language string) (
	*models.AnalysisResponse, error) {
	analysis, err := s.Repo.GetAnalysisByID(ctx, analysisID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "FindByID", logging.DatabaseNotFoundError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "FindByID",
			logging.DatabaseError, err, zap.String("analysis_id", analysisID.String()))...)
		return nil, apperrors.ErrInternal
	}

	if userID != uuid.Nil && userID != analysis.UserID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "FindByID", logging.Unauthorized, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return nil, apperrors.ErrUnauthorized
	}

	response := analysis.ToResponse(language)
	return &response, nil
}

func (s *analysisService) Create(ctx context.Context,
	input models.AnalysisCreateDTO, language string) (
	*models.AnalysisResponse, error) {
	analysis, sample, user, err := s.validateAnalysisCreation(ctx,
		input.Type, input.SampleID, input.UserID)
	if err != nil {
		return nil, err
	}

	task, err := tasks.NewAnalysisProcessTask(analysis.ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Create", logging.AsynqTaskError,
			err,
		)...)
		return nil, apperrors.ErrInternal
	}

	info, err := s.Tasks.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueAnalysis), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Create",
			logging.RedisDispatchError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"AnalysisService", "Create",
		logging.TaskEnqueuedSuccess, zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
	)...)

	analysis.TaskID = &info.ID

	if err := s.Repo.CreateAnalysis(ctx, analysis); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AnalysisService", "Create",
				logging.DatabaseError, err,
			)...)
		DeleteScheduledTask(ctx, s.Tasks, s.Logger,
			"AnalysisService", "Create", tasks.QueueAnalysis, info.ID)
		return nil, apperrors.ErrInternal
	}

	analysis.Sample = *sample
	analysis.User = *user

	response := analysis.ToResponse(language)
	return &response, nil
}

func (s *analysisService) CreateBatch(ctx context.Context,
	input models.AnalysisCreateBatchDTO, language string) (
	[]models.AnalysisResponse, error) {
	if len(input.SampleIDs) > models.MaxAnalysesCreateBatch {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "CreateBatch",
			logging.ExceededAnalysisBatchError, apperrors.ErrExceededAnalysisBatch,
		)...)
		return nil, apperrors.ErrExceededAnalysisBatch
	}

	seenSampleIDs := make(map[uuid.UUID]struct{}, len(input.SampleIDs))
	for _, sampleID := range input.SampleIDs {
		if _, exists := seenSampleIDs[sampleID]; exists {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "CreateBatch",
				logging.AnalysisRunError, apperrors.ErrDuplicateSample,
				zap.String("sample_id", sampleID.String()),
			)...)
			return nil, wrapBatchSampleError(apperrors.ErrDuplicateSample, sampleID,
				nil)
		}
		seenSampleIDs[sampleID] = struct{}{}
	}

	analysesToCreate := make([]models.Analysis, len(input.SampleIDs))
	samplesByID := make(map[uuid.UUID]*models.Sample, len(input.SampleIDs))
	userByID := make(map[uuid.UUID]*models.User, 1)
	for i, sampleID := range input.SampleIDs {
		analysis, sample, user, err := s.validateAnalysisCreation(ctx,
			input.Type, sampleID, input.UserID)
		if err != nil {
			return nil, wrapBatchSampleError(err, sampleID, sample)
		}

		analysesToCreate[i] = *analysis
		samplesByID[sample.ID] = sample
		userByID[user.ID] = user
	}

	scheduled := make([]*asynq.TaskInfo, 0, len(analysesToCreate))
	for i := range analysesToCreate {
		task, err := tasks.NewAnalysisProcessTask(analysesToCreate[i].ID)
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "CreateBatch",
				logging.AsynqTaskError, err,
				zap.String("analysis_id", analysesToCreate[i].ID.String()),
			)...)
			s.rollbackScheduledTasks(ctx, scheduled)
			return nil, apperrors.ErrInternal
		}

		info, err := s.Tasks.EnqueueContext(ctx, task,
			asynq.Queue(tasks.QueueAnalysis), asynq.ProcessIn(CommitGrace))
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "CreateBatch",
				logging.RedisDispatchError, err,
				zap.String("analysis_id", analysesToCreate[i].ID.String()),
			)...)
			s.rollbackScheduledTasks(ctx, scheduled)
			return nil, apperrors.ErrInternal
		}
		s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
			"AnalysisService", "CreateBatch",
			logging.TaskEnqueuedSuccess,
			zap.String("task_id", info.ID),
			zap.String("queue", info.Queue),
			zap.String("analysis_id", analysesToCreate[i].ID.String()),
		)...)
		analysesToCreate[i].TaskID = &info.ID
		scheduled = append(scheduled, info)
	}

	if err := s.Repo.CreateBatchAnalyses(ctx, analysesToCreate); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AnalysisService", "CreateBatch",
				logging.DatabaseError, err,
			)...)
		s.rollbackScheduledTasks(ctx, scheduled)
		return nil, apperrors.ErrInternal
	}

	responses := make([]models.AnalysisResponse, len(analysesToCreate))
	for i := range analysesToCreate {
		analysesToCreate[i].Sample = *samplesByID[analysesToCreate[i].SampleID]
		analysesToCreate[i].User = *userByID[analysesToCreate[i].UserID]
		responses[i] = analysesToCreate[i].ToResponse(language)
	}

	return responses, nil
}

func (s *analysisService) Update(ctx context.Context, analysisID uuid.UUID,
	input models.AdminAnalysisUpdateInput, language string) (
	*models.AnalysisResponse, error) {
	analysis, err := s.Repo.GetAnalysisByID(ctx, analysisID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "Update", logging.DatabaseNotFoundError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Update", logging.DatabaseError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	if input.Status != nil &&
		!analysis.Status.CanTransitionTo(*input.Status) {
		return nil, apperrors.ErrInvalidStatusTransition
	}

	validations.ApplyAnalysisUpdate(analysis, &input)

	var info *asynq.TaskInfo
	var queue string
	switch analysis.Status {
	case models.AnalysisStatusDone, models.AnalysisStatusFailed:
		task, err := tasks.NewAnalysisDoneEmailTask(analysis.ID)
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "Update", logging.AsynqTaskError,
				err,
				zap.String("analysis_id", analysisID.String()),
			)...)
			return nil, apperrors.ErrInternal
		}

		info, err = s.Tasks.EnqueueContext(ctx, task,
			asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "Update",
				logging.RedisDispatchError, err,
				zap.String("analysis_id", analysisID.String()),
			)...)
			return nil, apperrors.ErrInternal
		}
		s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
			"AnalysisService", "Update",
			logging.TaskEnqueuedSuccess, zap.String("task_id", info.ID),
			zap.String("queue", info.Queue),
			zap.String("analysis_id", analysisID.String()),
		)...)
		queue = tasks.QueueEmail

	case models.AnalysisStatusPending:
		task, err := tasks.NewAnalysisProcessTask(analysis.ID)
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "Update", logging.AsynqTaskError,
				err,
				zap.String("analysis_id", analysisID.String()),
			)...)
			return nil, apperrors.ErrInternal
		}

		info, err = s.Tasks.EnqueueContext(ctx, task,
			asynq.Queue(tasks.QueueAnalysis), asynq.ProcessIn(CommitGrace))
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "Update",
				logging.RedisDispatchError, err,
				zap.String("analysis_id", analysisID.String()),
			)...)
			return nil, apperrors.ErrInternal
		}
		s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
			"AnalysisService", "Update",
			logging.TaskEnqueuedSuccess, zap.String("task_id", info.ID),
			zap.String("queue", info.Queue),
			zap.String("analysis_id", analysisID.String()),
		)...)
		analysis.TaskID = &info.ID
		queue = tasks.QueueAnalysis
	}

	if err := s.Repo.UpdateAnalysis(ctx, analysis); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AnalysisService", "Update",
				logging.DatabaseError, err,
				zap.String("analysis_id", analysisID.String()),
			)...)
		if info != nil {
			DeleteScheduledTask(ctx, s.Tasks, s.Logger,
				"AnalysisService", "Update", queue, info.ID)
		}
		return nil, apperrors.ErrInternal
	}

	// Cancel the previously scheduled run only after the new status is
	// persisted; the old TaskID is not the one just created above.
	if analysis.Status == models.AnalysisStatusFailed &&
		info != nil && queue == tasks.QueueEmail {
		if analysis.TaskID != nil {
			if err := s.Tasks.CancelProcessing(*analysis.TaskID); err != nil {
				s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
					"AnalysisService", "Update",
					logging.RedisDispatchError, err,
					zap.String("analysis_id", analysisID.String()),
				)...)
			}
		}
	}

	response := analysis.ToResponse(language)
	return &response, nil
}

func (s *analysisService) Delete(ctx context.Context,
	analysisID, userID uuid.UUID) error {
	analysis, err := s.Repo.GetAnalysisByID(ctx, analysisID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "Delete", logging.DatabaseNotFoundError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Delete", logging.DatabaseError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if userID != uuid.Nil && userID != analysis.UserID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "Delete", logging.Unauthorized, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return apperrors.ErrUnauthorized
	}

	if analysis.Status == models.AnalysisStatusRunning {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Delete", logging.DatabaseError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return apperrors.ErrDeleteRunningAnalysis
	}

	if err := s.Repo.DeleteAnalysis(ctx, analysis); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "Delete", logging.DatabaseError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return apperrors.ErrInternal
	}

	uploadDir := s.getAnalysisFolderPath(analysis.UserID, analysis.SampleID,
		analysisID)
	if err := os.RemoveAll(uploadDir); err != nil {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "Delete", logging.DeleteFolderError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
	}

	return nil
}

func (s *analysisService) DownloadZip(ctx context.Context, analysisID,
	userID uuid.UUID) (string, error) {
	analysis, err := s.Repo.GetAnalysisByID(ctx, analysisID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadZip", logging.DatabaseNotFoundError,
			err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return "", apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadZip", logging.DatabaseError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return "", apperrors.ErrInternal
	}

	if userID != uuid.Nil && userID != analysis.UserID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadZip", logging.Unauthorized, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return "", apperrors.ErrUnauthorized
	}

	zipPath := ""
	if analysis.Status == models.AnalysisStatusDone &&
		analysis.ResultsZipPath != nil {
		zipPath = *analysis.ResultsZipPath
	}

	if zipPath == "" {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadZip", logging.MissingFileError,
			apperrors.ErrZipNotFound,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return "", apperrors.ErrZipNotFound
	}

	if _, err := os.Stat(zipPath); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadZip", logging.MissingFileError,
			apperrors.ErrZipNotFound,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return "", apperrors.ErrZipNotFound
	}

	return zipPath, nil
}

func (s *analysisService) DownloadBatchTSV(ctx context.Context,
	analysisIDs []uuid.UUID, userID uuid.UUID, language string) (
	[]models.AnalysisResponse, error) {
	if len(analysisIDs) > models.AnalysesByBatch {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadBatchTSV",
			logging.ExceededDownloadLimitError, apperrors.ErrExceededDownloadLimit,
		)...)
		return nil, apperrors.ErrExceededDownloadLimit
	}

	if len(analysisIDs) == 0 {
		return []models.AnalysisResponse{}, nil
	}

	analyses, err := s.Repo.GetAnalysesByIDs(ctx, analysisIDs, userID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadBatchTSV",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	for _, a := range analyses {
		if a.Type == models.AnalysisTypeFastQC {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AnalysisService", "DownloadBatchTSV",
				logging.ExceededDownloadLimitError, apperrors.ErrFastQCDownload,
			)...)
			return nil, apperrors.ErrFastQCDownload
		}
	}

	var responses []models.AnalysisResponse
	for _, a := range analyses {
		responses = append(responses, a.ToResponse(language))
	}
	return responses, nil
}

func (s *analysisService) DownloadDashboardTSV(ctx context.Context) (
	[]models.Analysis, error) {
	analyses, err := s.Repo.GetDashboardAnalyses(ctx)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadDashboardTSV",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if len(analyses) == 0 {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AnalysisService", "DownloadDashboardTSV",
			logging.DatabaseNotFoundError, apperrors.ErrNoDashboardData,
		)...)
		return nil, apperrors.ErrNoDashboardData
	}

	return analyses, nil
}
