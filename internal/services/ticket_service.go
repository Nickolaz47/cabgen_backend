package services

import (
	"context"
	"errors"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/security"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

type TicketRepository interface {
	GetTickets(ctx context.Context, filter dtos.TicketFilter) (
		[]models.Ticket, error)
	GetTicketByID(ctx context.Context, id uuid.UUID) (*models.Ticket, error)
	GetTicketByTokenHash(ctx context.Context,
		tokenHash string) (*models.Ticket, error)
	CreateTicket(ctx context.Context, ticket *models.Ticket) error
	UpdateTicket(ctx context.Context, ticket *models.Ticket) error
	DeleteTicket(ctx context.Context, ticket *models.Ticket) error
	UnassignTicketsByAdminID(ctx context.Context, adminID uuid.UUID) error
	CreateTicketMessage(ctx context.Context, msg *models.TicketMessage) error
	GetTicketMessagesByTicketID(ctx context.Context,
		ticketID uuid.UUID) ([]models.TicketMessage, error)
	GetTicketMessageByID(ctx context.Context,
		id uuid.UUID) (*models.TicketMessage, error)
}

type TicketService struct {
	Repo        TicketRepository
	AsynqClient TaskQueue
	Logger      *zap.Logger
}

func NewTicketService(
	repo TicketRepository,
	asynqClient TaskQueue,
	logger *zap.Logger,
) *TicketService {
	return &TicketService{
		Repo:        repo,
		AsynqClient: asynqClient,
		Logger:      logger,
	}
}

func (s *TicketService) FindAll(ctx context.Context, filter dtos.TicketFilter) (
	[]models.Ticket, error) {
	tickets, err := s.Repo.GetTickets(ctx, filter)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "FindAll", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	return tickets, nil
}

func (s *TicketService) FindByID(ctx context.Context, ID uuid.UUID) (
	*models.Ticket, error) {
	ticket, err := s.Repo.GetTicketByID(ctx, ID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"TicketService", "FindByID", logging.DatabaseNotFoundError, err,
				zap.String("ticket_id", ID.String()),
			)...)
			return nil, apperrors.ErrNotFound
		}

		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "FindByID", logging.DatabaseError, err,
			zap.String("ticket_id", ID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	return ticket, nil
}

func (s *TicketService) Create(ctx context.Context,
	input dtos.CreateTicketInput, language string) (*models.Ticket, error) {
	ticket := models.Ticket{
		Name:        input.Name,
		Email:       input.Email,
		Institution: input.Institution,
		Subject:     input.Subject,
		Message:     input.Message,
		Status:      models.TicketStatusOpen,
		Language:    translation.ParseLanguage(language),
	}

	// Pre-generated so the tasks can reference the ticket before insertion
	id, err := uuid.NewV7()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Create", logging.GenerateIDError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	ticket.ID = id

	rawToken, err := security.GenerateSecureToken()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Create", logging.GenerateIDError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	ticket.AccessTokenHash = security.HashToken(rawToken)

	adminTask, err := tasks.NewAdminTicketEmailTask(ticket.ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Create", logging.AsynqTaskError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	confirmTask, err := tasks.NewTicketConfirmationEmailTask(ticket.ID,
		rawToken)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Create", logging.AsynqTaskError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	adminInfo, err := s.AsynqClient.EnqueueContext(ctx, adminTask,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Create", logging.RedisDispatchError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"TicketService", "Create", logging.TaskEnqueuedSuccess,
		zap.String("task_id", adminInfo.ID),
		zap.String("queue", adminInfo.Queue),
	)...)

	confirmInfo, err := s.AsynqClient.EnqueueContext(ctx, confirmTask,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Create", logging.RedisDispatchError, err,
		)...)
		DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
			"TicketService", "Create", tasks.QueueEmail, adminInfo.ID)
		return nil, apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"TicketService", "Create", logging.TaskEnqueuedSuccess,
		zap.String("task_id", confirmInfo.ID),
		zap.String("queue", confirmInfo.Queue),
	)...)

	if err := s.Repo.CreateTicket(ctx, &ticket); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Create", logging.DatabaseError, err,
		)...)
		DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
			"TicketService", "Create", tasks.QueueEmail, adminInfo.ID)
		DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
			"TicketService", "Create", tasks.QueueEmail, confirmInfo.ID)
		return nil, apperrors.ErrInternal
	}

	return &ticket, nil
}

func (s *TicketService) Assign(ctx context.Context, ticketID,
	adminID uuid.UUID) (*models.Ticket, error) {
	ticket, err := s.Repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"TicketService", "Assign", logging.DatabaseNotFoundError, err,
				zap.String("ticket_id", ticketID.String()),
			)...)
			return nil, apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Assign", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	if ticket.Status != models.TicketStatusOpen {
		s.Logger.Warn("Business Rule Violation", logging.ServiceLogging(ctx,
			"TicketService", "Assign", logging.TicketStatusError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrTicketIsNotOpen
	}

	ticket.AdminID = &adminID
	ticket.Status = models.TicketStatusInProgress

	if err := s.Repo.UpdateTicket(ctx, ticket); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Assign", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	updatedTicket, err := s.Repo.GetTicketByID(ctx, ticket.ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Assign", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	return updatedTicket, nil
}

func (s *TicketService) Resolve(ctx context.Context, ticketID uuid.UUID) (
	*models.Ticket, error) {
	ticket, err := s.Repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"TicketService", "Resolve", logging.DatabaseNotFoundError, err,
				zap.String("ticket_id", ticketID.String()),
			)...)
			return nil, apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Resolve", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	if ticket.Status == models.TicketStatusResolved {
		s.Logger.Warn("Business Rule Violation", logging.ServiceLogging(ctx,
			"TicketService", "Resolve", logging.TicketStatusError,
			apperrors.ErrTicketAlreadyResolvedStatus)...)
		return nil, apperrors.ErrTicketAlreadyResolvedStatus
	}

	ticket.Status = models.TicketStatusResolved

	task, err := tasks.NewFinishedTicketEmailTask(ticket.ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Resolve", logging.AsynqTaskError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	info, err := s.AsynqClient.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Resolve", logging.RedisDispatchError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"TicketService", "Resolve", logging.TaskEnqueuedSuccess,
		zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
		zap.String("ticket_id", ticketID.String()),
	)...)

	if err := s.Repo.UpdateTicket(ctx, ticket); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Resolve", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
			"TicketService", "Resolve", tasks.QueueEmail, info.ID)
		return nil, apperrors.ErrInternal
	}

	return ticket, nil
}

func (s *TicketService) Delete(ctx context.Context, ticketID uuid.UUID) error {
	ticket, err := s.Repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"TicketService", "Delete", logging.DatabaseNotFoundError, err,
				zap.String("ticket_id", ticketID.String()),
			)...)
			return apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Delete", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if ticket.Status == models.TicketStatusInProgress {
		err := errors.New("cannot delete a ticket that is currently in progress")
		s.Logger.Warn("Business Rule Violation", logging.ServiceLogging(ctx,
			"TicketService", "Delete", logging.DeleteActiveTicketError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return apperrors.ErrDeleteActiveTicket
	}

	if err := s.Repo.DeleteTicket(ctx, ticket); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "Delete", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return apperrors.ErrInternal
	}

	return nil
}

func (s *TicketService) FindMessagesByTicketID(ctx context.Context,
	ticketID uuid.UUID) ([]models.TicketMessage, error) {
	if _, err := s.getTicketByID(ctx, "FindMessagesByTicketID",
		ticketID); err != nil {
		return nil, err
	}

	msgs, err := s.Repo.GetTicketMessagesByTicketID(ctx, ticketID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "FindMessagesByTicketID", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	return msgs, nil
}

func (s *TicketService) FindByToken(ctx context.Context,
	rawToken string) (*models.Ticket, error) {
	tokenHash := security.HashToken(rawToken)

	ticket, err := s.Repo.GetTicketByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"TicketService", "FindByToken", logging.DatabaseNotFoundError, err,
			)...)
			return nil, apperrors.ErrNotFound
		}

		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "FindByToken", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	msgs, err := s.Repo.GetTicketMessagesByTicketID(ctx, ticket.ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "FindByToken", logging.DatabaseError, err,
			zap.String("ticket_id", ticket.ID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}
	ticket.Messages = msgs

	return ticket, nil
}

func (s *TicketService) ReplyAsAdmin(ctx context.Context, ticketID,
	adminID uuid.UUID, input dtos.CreateTicketMessageInput) (
	*models.TicketMessage, error) {
	ticket, err := s.getTicketByID(ctx, "ReplyAsAdmin", ticketID)
	if err != nil {
		return nil, err
	}

	if ticket.Status == models.TicketStatusResolved {
		s.Logger.Warn("Business Rule Violation", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsAdmin", logging.TicketStatusError,
			apperrors.ErrTicketResolvedReply,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrTicketResolvedReply
	}

	msgID, err := uuid.NewV7()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsAdmin", logging.GenerateIDError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	task, err := tasks.NewTicketReplyUserEmailTask(ticket.ID, msgID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsAdmin", logging.AsynqTaskError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	info, err := s.AsynqClient.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsAdmin", logging.RedisDispatchError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"TicketService", "ReplyAsAdmin", logging.TaskEnqueuedSuccess,
		zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
		zap.String("ticket_id", ticketID.String()),
	)...)

	if ticket.Status == models.TicketStatusOpen {
		ticket.AdminID = &adminID
		ticket.Status = models.TicketStatusInProgress
		if err := s.Repo.UpdateTicket(ctx, ticket); err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"TicketService", "ReplyAsAdmin", logging.DatabaseError, err,
				zap.String("ticket_id", ticketID.String()),
			)...)
			DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
				"TicketService", "ReplyAsAdmin", tasks.QueueEmail, info.ID)
			return nil, apperrors.ErrInternal
		}
	}

	msg := models.TicketMessage{
		ID:         msgID,
		TicketID:   ticket.ID,
		SenderType: models.TicketMessageSenderAdmin,
		AdminID:    &adminID,
		Message:    input.Message,
	}

	if err := s.Repo.CreateTicketMessage(ctx, &msg); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsAdmin", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
			"TicketService", "ReplyAsAdmin", tasks.QueueEmail, info.ID)
		return nil, apperrors.ErrInternal
	}

	createdMsg, err := s.Repo.GetTicketMessageByID(ctx, msg.ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsAdmin", logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
			zap.String("message_id", msg.ID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	return createdMsg, nil
}

func (s *TicketService) ReplyAsUser(ctx context.Context, rawToken string,
	input dtos.CreateTicketMessageInput) (*models.TicketMessage, string, error) {
	tokenHash := security.HashToken(rawToken)

	ticket, err := s.Repo.GetTicketByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"TicketService", "ReplyAsUser", logging.DatabaseNotFoundError, err,
			)...)
			return nil, "", apperrors.ErrNotFound
		}

		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsUser", logging.DatabaseError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	if ticket.Status == models.TicketStatusResolved {
		s.Logger.Warn("Business Rule Violation", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsUser", logging.TicketStatusError,
			apperrors.ErrTicketResolvedReply,
			zap.String("ticket_id", ticket.ID.String()),
		)...)
		return nil, "", apperrors.ErrTicketResolvedReply
	}

	msgID, err := uuid.NewV7()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsUser", logging.GenerateIDError, err,
			zap.String("ticket_id", ticket.ID.String()),
		)...)
		return nil, "", apperrors.ErrInternal
	}

	task, err := tasks.NewTicketReplyAdminEmailTask(ticket.ID, msgID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsUser", logging.AsynqTaskError, err,
			zap.String("ticket_id", ticket.ID.String()),
		)...)
		return nil, "", apperrors.ErrInternal
	}

	info, err := s.AsynqClient.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsUser", logging.RedisDispatchError, err,
			zap.String("ticket_id", ticket.ID.String()),
		)...)
		return nil, "", apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"TicketService", "ReplyAsUser", logging.TaskEnqueuedSuccess,
		zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
		zap.String("ticket_id", ticket.ID.String()),
	)...)

	msg := models.TicketMessage{
		ID:         msgID,
		TicketID:   ticket.ID,
		SenderType: models.TicketMessageSenderCollaborator,
		Message:    input.Message,
	}

	if err := s.Repo.CreateTicketMessage(ctx, &msg); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", "ReplyAsUser", logging.DatabaseError, err,
			zap.String("ticket_id", ticket.ID.String()),
		)...)
		DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
			"TicketService", "ReplyAsUser", tasks.QueueEmail, info.ID)
		return nil, "", apperrors.ErrInternal
	}

	return &msg, ticket.Name, nil
}

func (s *TicketService) getTicketByID(ctx context.Context, funcName string,
	ticketID uuid.UUID) (*models.Ticket, error) {
	ticket, err := s.Repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"TicketService", funcName, logging.DatabaseNotFoundError, err,
				zap.String("ticket_id", ticketID.String()),
			)...)
			return nil, apperrors.ErrNotFound
		}

		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"TicketService", funcName, logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}

	return ticket, nil
}
