package services

import (
	"context"
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/email"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"go.uber.org/zap"
)

type EmailUpdateRepository interface {
	CreateRequest(ctx context.Context, req *models.EmailUpdateRequest) error
	GetByToken(ctx context.Context, token string) (*models.EmailUpdateRequest, error)
	DeleteRequestsByUserID(ctx context.Context, userID uuid.UUID) error
}

type EmailServiceConfig struct {
	SenderEmail string
	FrontendURL string
}

type EmailService struct {
	UserRepo          UserRepository
	AnalysisRepo      AnalysisRepository
	TicketRepo        TicketRepository
	PasswordResetRepo PasswordResetRepository
	EmailUpdateRepo   EmailUpdateRepository
	EmailSender       email.EmailSender
	Logger            *zap.Logger
	Config            EmailServiceConfig
}

func NewEmailService(
	userRepo UserRepository,
	analysisRepo AnalysisRepository,
	ticketRepo TicketRepository,
	passwordResetRepo PasswordResetRepository,
	emailUpdateRepo EmailUpdateRepository,
	emailSender email.EmailSender,
	logger *zap.Logger,
	cfg EmailServiceConfig) *EmailService {
	return &EmailService{
		UserRepo:          userRepo,
		AnalysisRepo:      analysisRepo,
		TicketRepo:        ticketRepo,
		PasswordResetRepo: passwordResetRepo,
		EmailUpdateRepo:   emailUpdateRepo,
		EmailSender:       emailSender,
		Logger:            logger,
		Config:            cfg,
	}
}

func (s *EmailService) getLocalizer(language string) *i18n.Localizer {
	return i18n.NewLocalizer(translation.Bundle, language)
}

func (s *EmailService) localize(localizer *i18n.Localizer, messageID string,
	data map[string]any) string {
	cfg := &i18n.LocalizeConfig{MessageID: messageID}
	if data != nil {
		cfg.TemplateData = data
	}

	msg, err := localizer.Localize(cfg)
	if err != nil {
		s.Logger.Error("Missing translation key",
			zap.String("messageID", messageID),
			zap.Error(err))
		return messageID
	}

	return msg
}

func (s *EmailService) localizeBody(localizer *i18n.Localizer,
	messageID string, data map[string]any) string {
	body := s.localize(localizer, messageID, escapeData(data))
	websiteURL := strings.TrimRight(s.Config.FrontendURL, "/")
	footer := s.localize(localizer, "email.noreply.footer", escapeData(map[string]any{
		"WebsiteURL": websiteURL,
	}))

	if idx := strings.LastIndex(body, "</div>"); idx != -1 {
		return body[:idx] + "\n" + footer + "\n" + body[idx:]
	}
	return body + "\n" + footer
}

func escapeData(data map[string]any) map[string]any {
	if data == nil {
		return nil
	}

	safe := make(map[string]any, len(data))
	for key, value := range data {
		if text, ok := value.(string); ok {
			safe[key] = html.EscapeString(text)
			continue
		}
		safe[key] = value
	}
	return safe
}

func (s *EmailService) SendAdminAlertEmail(ctx context.Context,
	newUserID uuid.UUID) error {
	newUser, err := s.UserRepo.GetUserByID(ctx, newUserID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendAdminAlertEmail", logging.OrphanTaskSkip,
			fmt.Errorf("new user %s no longer exists", newUserID),
			zap.String("user_id", newUserID.String()),
		)...)
		return nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendAdminAlertEmail", logging.DatabaseError, err,
		)...)
		return fmt.Errorf("Failed to fetch new user: %v", err)
	}

	admin, isActive := models.Admin, true
	filter := dtos.AdminUserFilter{
		UserRole: admin,
		Active:   &isActive,
	}

	admins, _, err := s.UserRepo.GetUsers(ctx, filter, 0, 0)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendActivationUserEmail",
			logging.DatabaseError, err,
		)...)
		return fmt.Errorf("Failed to get admins: %v", err)
	}

	for _, a := range admins {
		if a.Email == "" {
			continue
		}

		localizer := s.getLocalizer(a.Language)
		subject := s.localize(localizer, "email.admin_alert.subject",
			map[string]any{"Username": newUser.Username})
		body := s.localizeBody(localizer, "email.admin_alert.body",
			map[string]any{"Username": newUser.Username})

		cfg := email.EmailConfig{
			Sender:    s.Config.SenderEmail,
			Recipient: a.Email,
			Subject:   subject,
			Body:      body,
		}
		if err := email.SendEmail(cfg, s.EmailSender); err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"EmailService", "SendAdminAlertEmail", logging.SendEmailError,
				fmt.Errorf("Failed to send alert to %s: %v", a.Email, err),
			)...)
		} else {
			s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
				"EmailService", "SendAdminAlertEmail", logging.EmailSentSuccess,
				zap.String("recipient", a.Email),
			)...)
		}
	}

	return nil
}

func (s *EmailService) SendWelcomeEmail(ctx context.Context,
	userID uuid.UUID) error {
	user, err := s.UserRepo.GetUserByID(ctx, userID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendWelcomeEmail", logging.OrphanTaskSkip,
			fmt.Errorf("user %s no longer exists", userID),
			zap.String("user_id", userID.String()),
		)...)
		return nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendWelcomeEmail", logging.DatabaseError, err,
		)...)
		return fmt.Errorf("Failed to fetch user: %v", err)
	}

	localizer := s.getLocalizer(user.Language)
	subject := s.localize(localizer, "email.welcome.subject", nil)
	body := s.localizeBody(localizer, "email.welcome.body", map[string]any{
		"Name": user.Name,
	})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: user.Email,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendWelcomeEmail", logging.SendEmailError,
			fmt.Errorf("Failed to send welcome to %s: %v", user.Email, err),
		)...)
		return fmt.Errorf("Failed to send welcome email to %s: %v", user.Email,
			err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendWelcomeEmail", logging.EmailSentSuccess,
		zap.String("recipient", user.Email),
	)...)

	return nil
}

func (s *EmailService) SendAnalysisDoneEmail(ctx context.Context,
	analysisID uuid.UUID) error {
	analysis, err := s.AnalysisRepo.GetAnalysisByID(ctx, analysisID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendAnalysisDoneEmail", logging.OrphanTaskSkip,
			fmt.Errorf("analysis %s no longer exists", analysisID),
			zap.String("analysis_id", analysisID.String()),
		)...)
		return nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendAnalysisDoneEmail", logging.DatabaseError, err,
		)...)
		return fmt.Errorf("Failed to fetch analysis: %v", err)
	}

	if analysis.Status == models.AnalysisStatusPending ||
		analysis.Status == models.AnalysisStatusRunning {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendAnalysisDoneEmail", logging.OrphanTaskSkip,
			fmt.Errorf("analysis %s is not in a final status", analysisID),
			zap.String("analysis_id", analysisID.String()),
			zap.String("status", string(analysis.Status)),
		)...)
		return nil
	}

	localizer := s.getLocalizer(analysis.User.Language)
	subject := s.localize(localizer, "email.analysis_done.subject", nil)

	statusText := s.localize(localizer, "email.analysis_done.status_done", nil)
	if analysis.Status == models.AnalysisStatusFailed {
		statusText = s.localize(localizer, "email.analysis_done.status_failed", nil)
	}

	body := s.localizeBody(localizer, "email.analysis_done.body", map[string]any{
		"Name":             analysis.User.Name,
		"SampleOriginCode": analysis.Sample.OriginCode,
		"StatusText":       statusText,
	})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: analysis.User.Email,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendAnalysisDoneEmail", logging.SendEmailError,
			fmt.Errorf("Failed to send analysis email to %s: %v",
				analysis.User.Email, err),
		)...)
		return fmt.Errorf("Failed to send analysis email to %s: %v",
			analysis.User.Email, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendAnalysisDoneEmail", logging.EmailSentSuccess,
		zap.String("recipient", analysis.User.Email),
		zap.String("analysis_id", analysisID.String()),
	)...)

	return nil
}

func (s *EmailService) SendAdminTicketEmail(ctx context.Context,
	ticketID uuid.UUID) error {
	ticket, err := s.TicketRepo.GetTicketByID(ctx, ticketID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendAdminTicketEmail", logging.OrphanTaskSkip,
			fmt.Errorf("ticket %s no longer exists", ticketID),
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendAdminTicketEmail", logging.DatabaseError, err,
		)...)
		return fmt.Errorf("Failed to fetch ticket: %v", err)
	}

	admin, isActive := models.Admin, true
	filter := dtos.AdminUserFilter{
		UserRole: admin,
		Active:   &isActive,
	}

	admins, _, err := s.UserRepo.GetUsers(ctx, filter, 0, 0)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendAdminTicketEmail",
			logging.DatabaseError, err,
		)...)
		return fmt.Errorf("Failed to get admins: %v", err)
	}

	for _, a := range admins {
		if a.Email == "" {
			continue
		}

		localizer := s.getLocalizer(a.Language)
		subject := s.localize(localizer, "email.admin_ticket.subject",
			map[string]any{"Name": ticket.Name})
		body := s.localizeBody(localizer, "email.admin_ticket.body",
			map[string]any{
				"Name":    ticket.Name,
				"Email":   ticket.Email,
				"Subject": ticket.Subject,
				"Message": ticket.Message,
			})

		cfg := email.EmailConfig{
			Sender:    s.Config.SenderEmail,
			Recipient: a.Email,
			Subject:   subject,
			Body:      body,
		}

		if err := email.SendEmail(cfg, s.EmailSender); err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"EmailService", "SendAdminTicketEmail", logging.SendEmailError,
				fmt.Errorf("Failed to send ticket email to %s: %v",
					a.Email, err),
			)...)
		} else {
			s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
				"EmailService", "SendAdminTicketEmail", logging.EmailSentSuccess,
				zap.String("recipient", a.Email),
			)...)
		}
	}

	return nil
}

func (s *EmailService) SendFinishedTicketEmail(ctx context.Context,
	ticketID uuid.UUID) error {
	ticket, err := s.TicketRepo.GetTicketByID(ctx, ticketID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendFinishedTicketEmail", logging.OrphanTaskSkip,
			fmt.Errorf("ticket %s no longer exists", ticketID),
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendFinishedTicketEmail", logging.DatabaseError,
			err)...)
		return fmt.Errorf("Failed to fetch ticket: %v", err)
	}

	localizer := s.getLocalizer(ticket.Language)
	subject := s.localize(localizer, "email.finished_ticket.subject",
		map[string]any{"Subject": ticket.Subject})
	body := s.localizeBody(localizer, "email.finished_ticket.body",
		map[string]any{
			"Name":    ticket.Name,
			"Subject": ticket.Subject,
			"Message": ticket.Message,
		})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: ticket.Email,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendFinishedTicketEmail", logging.SendEmailError,
			fmt.Errorf("Failed to send ticket email to %s: %v", ticket.Email,
				err),
		)...)
		return fmt.Errorf("Failed to send ticket email to %s: %v",
			ticket.Email, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendFinishedTicketEmail", logging.EmailSentSuccess,
		zap.String("recipient", ticket.Email),
		zap.String("ticket_id", ticketID.String()),
	)...)

	return nil
}

func (s *EmailService) SendTicketConfirmationEmail(ctx context.Context,
	ticketID uuid.UUID) error {
	ticket, err := s.getTicketForEmail(ctx, "SendTicketConfirmationEmail",
		ticketID)
	if err != nil {
		return err
	}
	if ticket == nil {
		return nil
	}

	ticketURL := fmt.Sprintf("%s/tickets/%s",
		strings.TrimRight(s.Config.FrontendURL, "/"), ticket.AccessToken)
	localizer := s.getLocalizer(ticket.Language)
	subject := s.localize(localizer, "email.ticket_confirmation.subject",
		map[string]any{"Subject": ticket.Subject})
	body := s.localizeBody(localizer, "email.ticket_confirmation.body",
		map[string]any{
			"Name":      ticket.Name,
			"Subject":   ticket.Subject,
			"TicketURL": ticketURL,
		})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: ticket.Email,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendTicketConfirmationEmail",
			logging.SendEmailError,
			fmt.Errorf("Failed to send ticket confirmation email to %s: %v",
				ticket.Email, err),
		)...)
		return fmt.Errorf(
			"Failed to send ticket confirmation email to %s: %v",
			ticket.Email, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendTicketConfirmationEmail", logging.EmailSentSuccess,
		zap.String("recipient", ticket.Email),
		zap.String("ticket_id", ticketID.String()),
	)...)

	return nil
}

func (s *EmailService) SendTicketReplyUserEmail(ctx context.Context,
	ticketID, messageID uuid.UUID) error {
	ticket, msg, err := s.getTicketAndMessageForEmail(ctx,
		"SendTicketReplyUserEmail", ticketID, messageID)
	if err != nil || ticket == nil || msg == nil {
		return err
	}

	ticketURL := fmt.Sprintf("%s/tickets/%s",
		strings.TrimRight(s.Config.FrontendURL, "/"), ticket.AccessToken)
	localizer := s.getLocalizer(ticket.Language)
	subject := s.localize(localizer, "email.ticket_reply_user.subject",
		map[string]any{"Subject": ticket.Subject})
	body := s.localizeBody(localizer, "email.ticket_reply_user.body",
		map[string]any{
			"Name":      ticket.Name,
			"Subject":   ticket.Subject,
			"Message":   msg.Message,
			"TicketURL": ticketURL,
		})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: ticket.Email,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendTicketReplyUserEmail", logging.SendEmailError,
			fmt.Errorf("Failed to send ticket reply email to %s: %v",
				ticket.Email, err),
		)...)
		return fmt.Errorf("Failed to send ticket reply email to %s: %v",
			ticket.Email, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendTicketReplyUserEmail", logging.EmailSentSuccess,
		zap.String("recipient", ticket.Email),
		zap.String("ticket_id", ticketID.String()),
		zap.String("message_id", messageID.String()),
	)...)

	return nil
}

func (s *EmailService) SendTicketReplyAdminEmail(ctx context.Context,
	ticketID, messageID uuid.UUID) error {
	ticket, msg, err := s.getTicketAndMessageForEmail(ctx,
		"SendTicketReplyAdminEmail", ticketID, messageID)
	if err != nil || ticket == nil || msg == nil {
		return err
	}

	ticketURL := fmt.Sprintf("%s/admin/tickets/%s",
		strings.TrimRight(s.Config.FrontendURL, "/"), ticket.ID)

	if ticket.Admin != nil && ticket.Admin.Email != "" {
		return s.sendTicketReplyAdminSingle(ctx, ticket.Admin.Email,
			ticket.Admin.Language, ticket, msg, ticketURL)
	}

	adminRole, isActive := models.Admin, true
	admins, _, err := s.UserRepo.GetUsers(ctx, dtos.AdminUserFilter{
		UserRole: adminRole,
		Active:   &isActive,
	}, 0, 0)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendTicketReplyAdminEmail",
			logging.DatabaseError, err,
		)...)
		return fmt.Errorf("Failed to get admins: %v", err)
	}

	for _, a := range admins {
		if a.Email == "" {
			continue
		}
		_ = s.sendTicketReplyAdminSingle(ctx, a.Email, a.Language,
			ticket, msg, ticketURL)
	}

	return nil
}

func (s *EmailService) sendTicketReplyAdminSingle(ctx context.Context,
	recipientEmail, language string, ticket *models.Ticket,
	msg *models.TicketMessage, ticketURL string) error {
	localizer := s.getLocalizer(language)
	subject := s.localize(localizer, "email.ticket_reply_admin.subject",
		map[string]any{"Subject": ticket.Subject})
	body := s.localizeBody(localizer, "email.ticket_reply_admin.body",
		map[string]any{
			"Name":      ticket.Name,
			"Email":     ticket.Email,
			"Subject":   ticket.Subject,
			"Message":   msg.Message,
			"TicketURL": ticketURL,
		})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: recipientEmail,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendTicketReplyAdminEmail",
			logging.SendEmailError,
			fmt.Errorf("Failed to send ticket reply email to %s: %v",
				recipientEmail, err),
		)...)
		return fmt.Errorf("Failed to send ticket reply email to %s: %v",
			recipientEmail, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendTicketReplyAdminEmail", logging.EmailSentSuccess,
		zap.String("recipient", recipientEmail),
		zap.String("ticket_id", ticket.ID.String()),
		zap.String("message_id", msg.ID.String()),
	)...)

	return nil
}

func (s *EmailService) getTicketForEmail(ctx context.Context, funcName string,
	ticketID uuid.UUID) (*models.Ticket, error) {
	ticket, err := s.TicketRepo.GetTicketByID(ctx, ticketID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", funcName, logging.OrphanTaskSkip,
			fmt.Errorf("ticket %s no longer exists", ticketID),
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", funcName, logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
		)...)
		return nil, fmt.Errorf("Failed to fetch ticket: %v", err)
	}

	return ticket, nil
}

func (s *EmailService) getTicketAndMessageForEmail(ctx context.Context,
	funcName string, ticketID, messageID uuid.UUID) (*models.Ticket,
	*models.TicketMessage, error) {
	ticket, err := s.getTicketForEmail(ctx, funcName, ticketID)
	if err != nil || ticket == nil {
		return nil, nil, err
	}

	msg, err := s.TicketRepo.GetTicketMessageByID(ctx, messageID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", funcName, logging.OrphanTaskSkip,
			fmt.Errorf("ticket message %s no longer exists", messageID),
			zap.String("ticket_id", ticketID.String()),
			zap.String("message_id", messageID.String()),
		)...)
		return nil, nil, nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", funcName, logging.DatabaseError, err,
			zap.String("ticket_id", ticketID.String()),
			zap.String("message_id", messageID.String()),
		)...)
		return nil, nil, fmt.Errorf("Failed to fetch ticket message: %v", err)
	}

	if msg.TicketID != ticketID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", funcName, logging.OrphanTaskSkip,
			fmt.Errorf("ticket message %s does not belong to ticket %s",
				messageID, ticketID),
			zap.String("ticket_id", ticketID.String()),
			zap.String("message_id", messageID.String()),
		)...)
		return nil, nil, nil
	}

	return ticket, msg, nil
}

func (s *EmailService) SendPasswordResetEmail(ctx context.Context, userEmail,
	userName, token string) error {
	if _, err := s.PasswordResetRepo.GetByToken(ctx, token); errors.Is(err,
		apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendPasswordResetEmail", logging.OrphanTaskSkip,
			fmt.Errorf("password reset token %s does not exist", token),
		)...)
		return nil
	} else if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendPasswordResetEmail", logging.DatabaseError,
			err)...)
		return fmt.Errorf("Failed to check reset token: %v", err)
	}

	frontendURL := s.Config.FrontendURL
	resetLink := fmt.Sprintf("%s/reset-password?token=%s", frontendURL, token)

	language := "en"
	if s.UserRepo != nil {
		if user, err := s.UserRepo.GetUserByEmail(ctx, userEmail); err == nil {
			language = user.Language
		}
	}

	localizer := s.getLocalizer(language)
	subject := s.localize(localizer, "email.password_reset.subject", nil)
	body := s.localizeBody(localizer, "email.password_reset.body", map[string]any{
		"Name":      userName,
		"ResetLink": resetLink,
	})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: userEmail,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendPasswordResetEmail", logging.SendEmailError,
			fmt.Errorf("Failed to send reset email to %s: %v", userEmail, err),
		)...)
		return fmt.Errorf("Failed to send reset email to %s: %v", userEmail, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendPasswordResetEmail", logging.EmailSentSuccess,
		zap.String("recipient", userEmail),
	)...)

	return nil
}

func (s *EmailService) SendUserDeletedEmail(ctx context.Context, userEmail,
	userName string) error {
	language := "en"
	if s.UserRepo != nil {
		user, err := s.UserRepo.GetUserByEmail(ctx, userEmail)
		if err == nil {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"EmailService", "SendUserDeletedEmail", logging.OrphanTaskSkip,
				fmt.Errorf("user %s was not deleted", user.ID),
				zap.String("user_id", user.ID.String()),
			)...)
			return nil
		}
		if !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"EmailService", "SendUserDeletedEmail",
				logging.DatabaseError, err)...)
		}
	}

	localizer := s.getLocalizer(language)
	subject := s.localize(localizer, "email.user_deleted.subject", nil)
	body := s.localizeBody(localizer, "email.user_deleted.body", map[string]any{
		"Name": userName,
	})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: userEmail,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendUserDeletedEmail", logging.SendEmailError,
			fmt.Errorf("Failed to send deletion email to %s: %v", userEmail, err),
		)...)
		return fmt.Errorf("Failed to send deletion email to %s: %v", userEmail, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendUserDeletedEmail", logging.EmailSentSuccess,
		zap.String("recipient", userEmail),
	)...)

	return nil
}

func (s *EmailService) SendEmailUpdateConfirmation(ctx context.Context,
	userEmail, userName, oldEmail, newEmail, token string) error {
	if _, err := s.EmailUpdateRepo.GetByToken(ctx, token); errors.Is(err,
		apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendEmailUpdateConfirmation",
			logging.OrphanTaskSkip,
			fmt.Errorf("email update request %s does not exist", token),
		)...)
		return nil
	} else if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendEmailUpdateConfirmation",
			logging.DatabaseError, err)...)
		return fmt.Errorf("Failed to check email update request: %v", err)
	}

	frontendURL := s.Config.FrontendURL
	confirmLink := fmt.Sprintf("%s/confirm-email-update?token=%s",
		frontendURL, token)

	language := "en"
	if s.UserRepo != nil {
		if user, err := s.UserRepo.GetUserByEmail(ctx, userEmail); err == nil {
			language = user.Language
		}
	}

	localizer := s.getLocalizer(language)
	subject := s.localize(localizer, "email.email_update_confirmation.subject", nil)
	body := s.localizeBody(localizer, "email.email_update_confirmation.body",
		map[string]any{
			"Name":        userName,
			"OldEmail":    oldEmail,
			"NewEmail":    newEmail,
			"ConfirmLink": confirmLink,
		})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: newEmail,
		Subject:   subject,
		Body:      body,
	}

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendEmailUpdateConfirmation",
			logging.SendEmailError,
			fmt.Errorf("Failed to send email update confirmation to %s: %v",
				newEmail, err),
		)...)
		return fmt.Errorf("Failed to send email update confirmation to %s: %v",
			newEmail, err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", "SendEmailUpdateConfirmation", logging.EmailSentSuccess,
		zap.String("recipient", newEmail),
		zap.String("old_email", oldEmail),
	)...)

	return nil
}

func (s *EmailService) SendCustomEmail(ctx context.Context, userID uuid.UUID,
	subject, body string) error {
	user, err := s.UserRepo.GetUserByID(ctx, userID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"EmailService", "SendCustomEmail", logging.OrphanTaskSkip,
			fmt.Errorf("user %s no longer exists", userID),
			zap.String("user_id", userID.String()),
		)...)
		return nil
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", "SendCustomEmail", logging.DatabaseError, err,
			zap.String("user_id", userID.String()),
		)...)
		return fmt.Errorf("Failed to fetch user: %v", err)
	}

	return s.sendAdminComposedEmail(ctx, "SendCustomEmail", user.Email,
		user.Language, subject, body, zap.String("user_id",
			userID.String()))
}

func (s *EmailService) SendDirectEmail(ctx context.Context,
	recipientEmail, language, subject, body string) error {
	return s.sendAdminComposedEmail(ctx, "SendDirectEmail", recipientEmail,
		language, subject, body)
}

// sendAdminComposedEmail sends an email whose subject and body were written
// by an admin. The subject is flattened to prevent header injection; the
// body is rendered as plain text inside the email.custom.body template.
func (s *EmailService) sendAdminComposedEmail(ctx context.Context,
	funcName, recipientEmail, language, subject, body string,
	extraFields ...zap.Field) error {
	safeSubject := strings.ReplaceAll(subject, "\n", " ")

	localizer := s.getLocalizer(language)
	emailBody := s.localizeBody(localizer, "email.custom.body",
		map[string]any{
			"Subject": safeSubject,
			"Body":    body,
		})

	cfg := email.EmailConfig{
		Sender:    s.Config.SenderEmail,
		Recipient: recipientEmail,
		Subject:   safeSubject,
		Body:      emailBody,
	}

	fields := append([]zap.Field{zap.String("recipient", recipientEmail)},
		extraFields...)

	if err := email.SendEmail(cfg, s.EmailSender); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"EmailService", funcName, logging.SendEmailError,
			fmt.Errorf("Failed to send email to %s: %v", recipientEmail, err),
		)...)
		return fmt.Errorf("Failed to send email to %s: %v", recipientEmail,
			err)
	}

	s.Logger.Info("Email sent", logging.ServiceInfoLogging(ctx,
		"EmailService", funcName, logging.EmailSentSuccess,
		fields...,
	)...)

	return nil
}
