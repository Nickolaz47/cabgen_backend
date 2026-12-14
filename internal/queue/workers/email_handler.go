package workers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

type EmailService interface {
	SendAdminAlertEmail(ctx context.Context, newUserID uuid.UUID) error
	SendWelcomeEmail(ctx context.Context, userID uuid.UUID) error
	SendAnalysisDoneEmail(ctx context.Context, analysisID uuid.UUID) error
	SendAdminTicketEmail(ctx context.Context, ticketID uuid.UUID) error
	SendFinishedTicketEmail(ctx context.Context, ticketID uuid.UUID) error
	SendTicketConfirmationEmail(ctx context.Context, ticketID uuid.UUID,
		token string) error
	SendTicketReplyUserEmail(ctx context.Context,
		ticketID, messageID uuid.UUID) error
	SendTicketReplyAdminEmail(ctx context.Context,
		ticketID, messageID uuid.UUID) error
	SendPasswordResetEmail(ctx context.Context, userEmail, userName,
		token string) error
	SendUserDeletedEmail(ctx context.Context, userEmail, userName string) error
	SendEmailUpdateConfirmation(ctx context.Context, userEmail, userName,
		oldEmail, newEmail, token string) error
	SendCustomEmail(ctx context.Context, userID uuid.UUID,
		subject, body string) error
	SendDirectEmail(ctx context.Context, recipientEmail, language,
		subject, body string) error
}

type EmailTaskHandler struct {
	EmailService EmailService
	Logger       *zap.Logger
}

func NewEmailTaskHandler(emailService EmailService,
	logger *zap.Logger) *EmailTaskHandler {
	return &EmailTaskHandler{
		EmailService: emailService,
		Logger:       logger,
	}
}

func (h *EmailTaskHandler) ProcessTask(ctx context.Context,
	t *asynq.Task) error {
	if taskID, ok := asynq.GetTaskID(ctx); ok {
		ctx = logging.WithRequestID(ctx, taskID)
	}

	switch t.Type() {

	case tasks.TaskTypeAdminAlertEmail:
		var p tasks.AdminAlertEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("new_user_id", p.NewUserID.String()))
		return h.execute(ctx, t, h.EmailService.SendAdminAlertEmail(ctx,
			p.NewUserID))

	case tasks.TaskTypeWelcomeEmail:
		var p tasks.WelcomeEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("user_id", p.UserID.String()))
		return h.execute(ctx, t, h.EmailService.SendWelcomeEmail(ctx, p.UserID))

	case tasks.TaskTypeAnalysisDoneEmail:
		var p tasks.AnalysisDoneEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("analysis_id", p.AnalysisID.String()))
		return h.execute(ctx, t, h.EmailService.SendAnalysisDoneEmail(ctx,
			p.AnalysisID))

	case tasks.TaskTypeAdminTicketEmail:
		var p tasks.AdminTicketEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("ticket_id", p.TicketID.String()))
		return h.execute(ctx, t, h.EmailService.SendAdminTicketEmail(ctx,
			p.TicketID))

	case tasks.TaskTypeFinishedTicketEmail:
		var p tasks.FinishedTicketEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("ticket_id", p.TicketID.String()))
		return h.execute(ctx, t, h.EmailService.SendFinishedTicketEmail(ctx,
			p.TicketID))

	case tasks.TaskTypeTicketConfirmationEmail:
		var p tasks.TicketConfirmationEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("ticket_id", p.TicketID.String()))
		return h.execute(ctx, t, h.EmailService.SendTicketConfirmationEmail(
			ctx, p.TicketID, p.Token))

	case tasks.TaskTypeTicketReplyUserEmail:
		var p tasks.TicketReplyUserEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("ticket_id", p.TicketID.String()),
			zap.String("message_id", p.MessageID.String()))
		return h.execute(ctx, t, h.EmailService.SendTicketReplyUserEmail(ctx,
			p.TicketID, p.MessageID))

	case tasks.TaskTypeTicketReplyAdminEmail:
		var p tasks.TicketReplyAdminEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("ticket_id", p.TicketID.String()),
			zap.String("message_id", p.MessageID.String()))
		return h.execute(ctx, t, h.EmailService.SendTicketReplyAdminEmail(ctx,
			p.TicketID, p.MessageID))

	case tasks.TaskTypePasswordResetEmail:
		var p tasks.PasswordResetEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("email", p.Email))
		return h.execute(ctx, t, h.EmailService.SendPasswordResetEmail(ctx,
			p.Email, p.Name, p.Token))

	case tasks.TaskTypeUserDeletedEmail:
		var p tasks.UserDeletedEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("email", p.Email))
		return h.execute(ctx, t, h.EmailService.SendUserDeletedEmail(ctx,
			p.Email, p.Name))

	case tasks.TaskTypeEmailUpdateConfirmation:
		var p tasks.EmailUpdateConfirmationPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("email", p.Email),
			zap.String("new_email", p.NewEmail))
		return h.execute(ctx, t, h.EmailService.SendEmailUpdateConfirmation(
			ctx, p.Email, p.Name, p.OldEmail, p.NewEmail, p.Token))

	case tasks.TaskTypeCustomEmail:
		var p tasks.CustomEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("user_id", p.UserID.String()))
		return h.execute(ctx, t, h.EmailService.SendCustomEmail(ctx,
			p.UserID, p.Subject, p.Body))

	case tasks.TaskTypeDirectEmail:
		var p tasks.DirectEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("json unmarshal failed: %w", asynq.SkipRetry)
		}
		h.logTaskStart(ctx, t, zap.String("email", p.Email))
		return h.execute(ctx, t, h.EmailService.SendDirectEmail(ctx,
			p.Email, p.Language, p.Subject, p.Body))

	default:
		return fmt.Errorf("unknown task type: %s", t.Type())
	}
}

func (h *EmailTaskHandler) logTaskStart(ctx context.Context,
	t *asynq.Task, fields ...zap.Field) {
	h.Logger.Info("Task started", logging.ServiceInfoLogging(ctx,
		"EmailTaskHandler", "ProcessTask", "TASK_STARTED",
		append([]zap.Field{zap.String("task_type", t.Type())}, fields...)...,
	)...)
}

func (h *EmailTaskHandler) execute(ctx context.Context, t *asynq.Task,
	err error) error {
	if err != nil {
		h.Logger.Error("Task failed", logging.ServiceLogging(ctx,
			"EmailTaskHandler", "ProcessTask", logging.SendEmailError, err)...)
		return err
	}

	h.Logger.Info("Task completed", logging.ServiceInfoLogging(ctx,
		"EmailTaskHandler", "ProcessTask", "TASK_COMPLETED",
		zap.String("task_type", t.Type()),
	)...)
	return nil
}
