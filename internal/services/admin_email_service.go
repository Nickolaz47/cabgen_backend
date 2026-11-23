package services

import (
	"context"
	"errors"

	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AdminEmailService interface {
	SendToUser(ctx context.Context, userID uuid.UUID,
		input models.AdminSendEmailInput) error
	SendToAllUsers(ctx context.Context,
		input models.AdminSendEmailInput) error
	SendDirect(ctx context.Context, input models.AdminDirectEmailInput,
		language string) error
}

type adminEmailService struct {
	UserRepo  repositories.UserRepository
	TaskQueue TaskQueue
	Logger    *zap.Logger
}

func NewAdminEmailService(
	userRepo repositories.UserRepository, taskQueue TaskQueue,
	logger *zap.Logger) AdminEmailService {
	return &adminEmailService{
		UserRepo:  userRepo,
		TaskQueue: taskQueue,
		Logger:    logger,
	}
}

func (s *adminEmailService) enqueueCustomEmail(ctx context.Context,
	userID uuid.UUID, input models.AdminSendEmailInput) (
	*asynq.TaskInfo, error) {
	task, err := tasks.NewCustomEmailTask(userID, input.Subject, input.Body)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AdminEmailService", "enqueueCustomEmail",
			logging.AsynqTaskError, err,
			zap.String("user_id", userID.String()),
		)...)
		return nil, ErrInternal
	}

	info, err := s.TaskQueue.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AdminEmailService", "enqueueCustomEmail",
			logging.RedisDispatchError, err,
			zap.String("user_id", userID.String()),
		)...)
		return nil, ErrInternal
	}

	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"AdminEmailService", "enqueueCustomEmail",
		logging.TaskEnqueuedSuccess,
		zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
		zap.String("user_id", userID.String()),
	)...)
	return info, nil
}

func (s *adminEmailService) SendToUser(ctx context.Context,
	userID uuid.UUID, input models.AdminSendEmailInput) error {
	if _, err := s.UserRepo.GetUserByID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"AdminEmailService", "SendToUser",
				logging.ExternalRepositoryNotFoundError, err,
				zap.String("user_id", userID.String()),
			)...)
			return ErrUserNotFound
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AdminEmailService", "SendToUser",
			logging.DatabaseError, err,
			zap.String("user_id", userID.String()),
		)...)
		return ErrInternal
	}

	_, err := s.enqueueCustomEmail(ctx, userID, input)
	return err
}

func (s *adminEmailService) SendToAllUsers(ctx context.Context,
	input models.AdminSendEmailInput) error {
	active := true
	users, _, err := s.UserRepo.GetUsers(ctx, models.AdminUserFilter{
		Active: &active,
	}, 0, 0)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AdminEmailService", "SendToAllUsers",
			logging.DatabaseError, err,
		)...)
		return ErrInternal
	}

	if len(users) == 0 {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AdminEmailService", "SendToAllUsers",
			logging.ExternalRepositoryNotFoundError, ErrNotFound,
		)...)
		return ErrNotFound
	}

	var scheduled []*asynq.TaskInfo
	for _, user := range users {
		info, err := s.enqueueCustomEmail(ctx, user.ID, input)
		if err != nil {
			for _, scheduledInfo := range scheduled {
				DeleteScheduledTask(ctx, s.TaskQueue, s.Logger,
					"AdminEmailService", "SendToAllUsers",
					tasks.QueueEmail, scheduledInfo.ID)
			}
			return err
		}
		scheduled = append(scheduled, info)
	}

	return nil
}

func (s *adminEmailService) SendDirect(ctx context.Context,
	input models.AdminDirectEmailInput, language string) error {
	task, err := tasks.NewDirectEmailTask(input.Email, language,
		input.Subject, input.Body)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AdminEmailService", "SendDirect",
			logging.AsynqTaskError, err,
		)...)
		return ErrInternal
	}

	info, err := s.TaskQueue.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AdminEmailService", "SendDirect",
			logging.RedisDispatchError, err,
		)...)
		return ErrInternal
	}

	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"AdminEmailService", "SendDirect",
		logging.TaskEnqueuedSuccess,
		zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
	)...)
	return nil
}
