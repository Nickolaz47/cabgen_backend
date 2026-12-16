package services

import (
	"context"
	"errors"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ElapsedTimeRepository interface {
	GetElapsedTimes(ctx context.Context) ([]models.ElapsedTime, error)
	GetElapsedTimesByStep(ctx context.Context, step models.AnalysisStep) (
		[]models.ElapsedTime, error)
	GetElapsedTimesByAnalysisID(ctx context.Context, analysisID uuid.UUID) (
		[]models.ElapsedTime, error)
	GetElapsedTimeByID(ctx context.Context, id uuid.UUID) (
		*models.ElapsedTime, error)
	GetTotalElapsedTimeByAnalysisID(ctx context.Context, analysisID uuid.UUID) (
		int64, error)
	GetElapsedTimeStatsByStep(ctx context.Context, step models.AnalysisStep) (
		[]models.StepElapsedTime, error)
	CreateElapsedTime(ctx context.Context, elapsedTime *models.ElapsedTime) error
	UpdateElapsedTime(ctx context.Context, elapsedTime *models.ElapsedTime) error
	DeleteElapsedTime(ctx context.Context, elapsedTime *models.ElapsedTime) error
}

type ElapsedTimeService struct {
	Repo   ElapsedTimeRepository
	Logger *zap.Logger
}

func NewElapsedTimeService(repo ElapsedTimeRepository,
	logger *zap.Logger) *ElapsedTimeService {
	return &ElapsedTimeService{
		Repo:   repo,
		Logger: logger,
	}
}

func (s *ElapsedTimeService) FindAll(ctx context.Context) (
	[]models.ElapsedTime, error) {
	elapsedTimes, err := s.Repo.GetElapsedTimes(ctx)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "FindAll", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	return elapsedTimes, nil
}

func (s *ElapsedTimeService) FindByStep(ctx context.Context,
	step models.AnalysisStep) ([]models.ElapsedTime, error) {
	if !step.IsValid() {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "FindByStep",
			logging.ValidationError, apperrors.ErrInvalidValue,
			zap.String("step", string(step)),
		)...)
		return nil, apperrors.ErrInvalidValue
	}

	elapsedTimes, err := s.Repo.GetElapsedTimesByStep(ctx, step)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "FindByStep", logging.DatabaseError, err,
			zap.String("step", string(step)),
		)...)
		return nil, apperrors.ErrInternal
	}

	return elapsedTimes, nil
}

func (s *ElapsedTimeService) FindByAnalysisID(ctx context.Context,
	analysisID uuid.UUID) ([]models.ElapsedTime, error) {
	elapsedTimes, err := s.Repo.GetElapsedTimesByAnalysisID(ctx, analysisID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "FindByAnalysisID",
			logging.DatabaseError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	return elapsedTimes, nil
}

func (s *ElapsedTimeService) FindByID(ctx context.Context,
	id uuid.UUID) (*models.ElapsedTime, error) {
	elapsedTime, err := s.Repo.GetElapsedTimeByID(ctx, id)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "FindByID",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "FindByID", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	return elapsedTime, nil
}

func (s *ElapsedTimeService) GetTotalByAnalysisID(ctx context.Context,
	analysisID uuid.UUID) (int64, error) {
	total, err := s.Repo.GetTotalElapsedTimeByAnalysisID(ctx, analysisID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "GetTotalByAnalysisID",
			logging.DatabaseError, err,
			zap.String("analysis_id", analysisID.String()),
		)...)
		return 0, apperrors.ErrInternal
	}

	return total, nil
}

func (s *ElapsedTimeService) GetStatsByStep(ctx context.Context,
	step models.AnalysisStep) ([]models.StepElapsedTime, error) {
	if step != "" && !step.IsValid() {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "GetStatsByStep",
			logging.ValidationError, apperrors.ErrInvalidValue,
			zap.String("step", string(step)),
		)...)
		return nil, apperrors.ErrInvalidValue
	}

	stats, err := s.Repo.GetElapsedTimeStatsByStep(ctx, step)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "GetStatsByStep",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	return stats, nil
}

func (s *ElapsedTimeService) Delete(ctx context.Context, id uuid.UUID) error {
	elapsedTime, err := s.Repo.GetElapsedTimeByID(ctx, id)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "Delete",
			logging.DatabaseNotFoundError, err,
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "Delete", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteElapsedTime(ctx, elapsedTime); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"ElapsedTimeService", "Delete",
				logging.DatabaseNotFoundError, err,
			)...)
			return apperrors.ErrNotFound
		}

		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"ElapsedTimeService", "Delete", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	return nil
}
