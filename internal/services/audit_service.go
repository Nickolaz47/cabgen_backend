package services

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"go.uber.org/zap"
)

type AuditRepository interface {
	GetAuditLogs(ctx context.Context, auditFilter dtos.AuditFilter) (
		[]models.Audit, error)
	CreateAudit(ctx context.Context, audit *models.Audit) error
}

type AuditService struct {
	AuditRepo AuditRepository
	UserRepo  UserRepository
	Logger    *zap.Logger
}

func NewAuditService(
	auditRepo AuditRepository,
	userRepo UserRepository,
	logger *zap.Logger,
) *AuditService {
	return &AuditService{
		AuditRepo: auditRepo,
		UserRepo:  userRepo,
		Logger:    logger,
	}
}

func (s *AuditService) FindAll(ctx context.Context,
	auditFilter dtos.AuditFilter) ([]models.AuditResponse, error) {
	auditLogs, err := s.AuditRepo.GetAuditLogs(ctx, auditFilter)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuditService", "FindAll", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	responses := make([]models.AuditResponse, len(auditLogs))
	for i := range auditLogs {
		responses[i] = auditLogs[i].ToResponse()
	}
	return responses, nil
}

func (s *AuditService) FindAuditSelectOptions(ctx context.Context) (
	*models.AuditSelectOptionsResponse, error) {
	users, _, err := s.UserRepo.GetUsers(ctx, dtos.AdminUserFilter{}, 0, 0)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuditService", "FindAuditSelectOptions", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	userOptions := make([]models.SelectOption, len(users))
	for i, user := range users {
		userOptions[i] = models.SelectOption{
			Label: user.Username,
			Value: user.ID.String(),
		}
	}

	return &models.AuditSelectOptionsResponse{
		Events: models.AuditEventSelectOptions(),
		Users:  userOptions,
	}, nil
}

func (s *AuditService) Create(ctx context.Context,
	input *dtos.AuditInput) error {
	audit := models.Audit{
		Event:    input.Event,
		Source:   input.Source,
		Status:   input.Status,
		Metadata: input.Metadata,
		UserID:   input.UserID,
	}

	if err := s.AuditRepo.CreateAudit(ctx, &audit); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuditService", "Create", logging.CreateAuditError, err,
		)...)
		return apperrors.ErrInternal
	}

	return nil
}
