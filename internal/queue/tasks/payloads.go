package tasks

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

const (
	QueueAnalysis = "analyses"
	QueueEmail    = "emails"

	TaskTypeAnalysisProcess         = "analysis:process"
	TaskTypeWelcomeEmail            = "email:welcome"
	TaskTypeAnalysisDoneEmail       = "email:analysis_done"
	TaskTypeAdminAlertEmail         = "email:admin_user_alert"
	TaskTypeAdminTicketEmail        = "email:admin_ticket"
	TaskTypeFinishedTicketEmail     = "email:finished_ticket"
	TaskTypeTicketConfirmationEmail = "email:ticket_confirmation"
	TaskTypeTicketReplyUserEmail    = "email:ticket_reply_user"
	TaskTypeTicketReplyAdminEmail   = "email:ticket_reply_admin"
	TaskTypePasswordResetEmail      = "email:password_reset"
	TaskTypeUserDeletedEmail        = "email:user_deleted"
	TaskTypeEmailUpdateConfirmation = "email:update_confirmation"
	TaskTypeCustomEmail             = "email:custom"
	TaskTypeDirectEmail             = "email:direct"
)

type AnalysisProcessPayload struct {
	AnalysisID uuid.UUID `json:"analysis_id"`
}

type WelcomeEmailPayload struct {
	UserID uuid.UUID `json:"user_id"`
}

type AnalysisDoneEmailPayload struct {
	AnalysisID uuid.UUID `json:"analysis_id"`
}

type AdminAlertEmailPayload struct {
	NewUserID uuid.UUID `json:"new_user_id"`
}

type AdminTicketEmailPayload struct {
	TicketID uuid.UUID `json:"ticket_id"`
}

type FinishedTicketEmailPayload struct {
	TicketID uuid.UUID `json:"ticket_id"`
}

type TicketConfirmationEmailPayload struct {
	TicketID uuid.UUID `json:"ticket_id"`
	Token    string    `json:"token"`
}

type TicketReplyUserEmailPayload struct {
	TicketID  uuid.UUID `json:"ticket_id"`
	MessageID uuid.UUID `json:"message_id"`
}

type TicketReplyAdminEmailPayload struct {
	TicketID  uuid.UUID `json:"ticket_id"`
	MessageID uuid.UUID `json:"message_id"`
}

type PasswordResetEmailPayload struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Token string `json:"token"`
}

type UserDeletedEmailPayload struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type EmailUpdateConfirmationPayload struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	OldEmail string `json:"old_email"`
	NewEmail string `json:"new_email"`
	Token    string `json:"token"`
}

type CustomEmailPayload struct {
	UserID  uuid.UUID `json:"user_id"`
	Subject string    `json:"subject"`
	Body    string    `json:"body"`
}

type DirectEmailPayload struct {
	Email    string `json:"email"`
	Language string `json:"language"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
}

func NewAnalysisProcessTask(analysisID uuid.UUID) (
	*asynq.Task, error) {
	payload := AnalysisProcessPayload{AnalysisID: analysisID}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(
		TaskTypeAnalysisProcess,
		payloadBytes,
		asynq.MaxRetry(0),
		asynq.Timeout(3*time.Hour),
	), nil
}

func NewAdminAlertEmailTask(newUserID uuid.UUID) (*asynq.Task, error) {
	payload, err := json.Marshal(AdminAlertEmailPayload{NewUserID: newUserID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TaskTypeAdminAlertEmail, payload), nil
}

func NewWelcomeEmailTask(userID uuid.UUID) (*asynq.Task, error) {
	payload, err := json.Marshal(WelcomeEmailPayload{
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeWelcomeEmail, payload,
		asynq.MaxRetry(5)), nil
}

func NewAnalysisDoneEmailTask(analysisID uuid.UUID) (*asynq.Task, error) {
	payload, err := json.Marshal(AnalysisDoneEmailPayload{
		AnalysisID: analysisID,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeAnalysisDoneEmail, payload,
		asynq.MaxRetry(5)), nil
}

func NewAdminTicketEmailTask(ticketID uuid.UUID) (
	*asynq.Task, error) {
	payload, err := json.Marshal(AdminTicketEmailPayload{
		TicketID: ticketID})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeAdminTicketEmail, payload, asynq.MaxRetry(5)),
		nil
}

func NewFinishedTicketEmailTask(ticketID uuid.UUID) (*asynq.Task, error) {
	payload, err := json.Marshal(FinishedTicketEmailPayload{
		TicketID: ticketID,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeFinishedTicketEmail, payload,
		asynq.MaxRetry(5)), nil
}

func NewTicketConfirmationEmailTask(ticketID uuid.UUID,
	token string) (*asynq.Task, error) {
	payload, err := json.Marshal(TicketConfirmationEmailPayload{
		TicketID: ticketID,
		Token:    token,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeTicketConfirmationEmail, payload,
		asynq.MaxRetry(5)), nil
}

func NewTicketReplyUserEmailTask(ticketID,
	messageID uuid.UUID) (*asynq.Task, error) {
	payload, err := json.Marshal(TicketReplyUserEmailPayload{
		TicketID:  ticketID,
		MessageID: messageID,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeTicketReplyUserEmail, payload,
		asynq.MaxRetry(5)), nil
}

func NewTicketReplyAdminEmailTask(ticketID,
	messageID uuid.UUID) (*asynq.Task, error) {
	payload, err := json.Marshal(TicketReplyAdminEmailPayload{
		TicketID:  ticketID,
		MessageID: messageID,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeTicketReplyAdminEmail, payload,
		asynq.MaxRetry(5)), nil
}

func NewPasswordResetEmailTask(email, name, token string,
	expiresAt time.Time) (*asynq.Task, error) {
	payload, err := json.Marshal(PasswordResetEmailPayload{
		Email: email,
		Name:  name,
		Token: token,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypePasswordResetEmail, payload,
		asynq.MaxRetry(3),
		asynq.Unique(time.Until(expiresAt)),
		asynq.Deadline(expiresAt),
	), nil
}

func NewUserDeletedEmailTask(email, name string) (*asynq.Task, error) {
	payload, err := json.Marshal(UserDeletedEmailPayload{
		Email: email,
		Name:  name,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeUserDeletedEmail, payload,
		asynq.MaxRetry(3)), nil
}

func NewEmailUpdateConfirmationTask(email, name, oldEmail, newEmail,
	token string, expiresAt time.Time) (*asynq.Task, error) {
	payload, err := json.Marshal(EmailUpdateConfirmationPayload{
		Email:    email,
		Name:     name,
		OldEmail: oldEmail,
		NewEmail: newEmail,
		Token:    token,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeEmailUpdateConfirmation, payload,
		asynq.MaxRetry(3),
		asynq.Unique(time.Until(expiresAt)),
		asynq.Deadline(expiresAt),
	), nil
}

func NewCustomEmailTask(userID uuid.UUID, subject, body string) (
	*asynq.Task, error) {
	payload, err := json.Marshal(CustomEmailPayload{
		UserID:  userID,
		Subject: subject,
		Body:    body,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeCustomEmail, payload, asynq.MaxRetry(5)),
		nil
}

func NewDirectEmailTask(email, language, subject, body string) (
	*asynq.Task, error) {
	payload, err := json.Marshal(DirectEmailPayload{
		Email:    email,
		Language: language,
		Subject:  subject,
		Body:     body,
	})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(TaskTypeDirectEmail, payload, asynq.MaxRetry(5)),
		nil
}
