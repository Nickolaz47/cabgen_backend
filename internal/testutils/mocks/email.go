package mocks

import (
	"context"
	"errors"

	"github.com/google/uuid"
	gomail "gopkg.in/mail.v2"
)

type MockEmailSender struct {
	ShouldFail bool
	Sent       []*gomail.Message
}

func (m *MockEmailSender) Send(msg *gomail.Message) error {
	m.Sent = append(m.Sent, msg)
	if m.ShouldFail {
		return errors.New("simulated send error")
	}
	return nil
}

type MockEmailService struct {
	SendAdminAlertEmailFunc         func(ctx context.Context, newUserID uuid.UUID) error
	SendWelcomeEmailFunc            func(ctx context.Context, userID uuid.UUID) error
	SendAnalysisDoneEmailFunc       func(ctx context.Context, analysisID uuid.UUID) error
	SendAdminTicketEmailFunc        func(ctx context.Context, ticketID uuid.UUID) error
	SendFinishedTicketEmailFunc     func(ctx context.Context, ticketID uuid.UUID) error
	SendTicketConfirmationEmailFunc func(ctx context.Context, ticketID uuid.UUID) error
	SendTicketReplyUserEmailFunc    func(ctx context.Context, ticketID, messageID uuid.UUID) error
	SendTicketReplyAdminEmailFunc   func(ctx context.Context, ticketID, messageID uuid.UUID) error
	SendPasswordResetEmailFunc      func(ctx context.Context, userEmail, userName, token string) error
	SendUserDeletedEmailFunc        func(ctx context.Context, userEmail, userName string) error
	SendEmailUpdateConfirmationFunc func(ctx context.Context, userEmail, userName, oldEmail, newEmail, token string) error
	SendCustomEmailFunc             func(ctx context.Context, userID uuid.UUID, subject, body string) error
	SendDirectEmailFunc             func(ctx context.Context, recipientEmail, language, subject, body string) error
}

func (m *MockEmailService) SendAdminAlertEmail(ctx context.Context,
	newUserID uuid.UUID) error {
	if m.SendAdminAlertEmailFunc != nil {
		return m.SendAdminAlertEmailFunc(ctx, newUserID)
	}
	return nil
}

func (m *MockEmailService) SendWelcomeEmail(ctx context.Context,
	userID uuid.UUID) error {
	if m.SendWelcomeEmailFunc != nil {
		return m.SendWelcomeEmailFunc(ctx, userID)
	}
	return nil
}

func (m *MockEmailService) SendAnalysisDoneEmail(ctx context.Context,
	analysisID uuid.UUID) error {
	if m.SendAnalysisDoneEmailFunc != nil {
		return m.SendAnalysisDoneEmailFunc(ctx, analysisID)
	}
	return nil
}

func (m *MockEmailService) SendAdminTicketEmail(ctx context.Context,
	ticketID uuid.UUID) error {
	if m.SendAdminTicketEmailFunc != nil {
		return m.SendAdminTicketEmailFunc(ctx, ticketID)
	}
	return nil
}

func (m *MockEmailService) SendFinishedTicketEmail(ctx context.Context,
	ticketID uuid.UUID) error {
	if m.SendFinishedTicketEmailFunc != nil {
		return m.SendFinishedTicketEmailFunc(ctx, ticketID)
	}
	return nil
}

func (m *MockEmailService) SendPasswordResetEmail(ctx context.Context,
	userEmail, userName, token string) error {
	if m.SendPasswordResetEmailFunc != nil {
		return m.SendPasswordResetEmailFunc(ctx, userEmail, userName, token)
	}
	return nil
}

func (m *MockEmailService) SendUserDeletedEmail(ctx context.Context,
	userEmail, userName string) error {
	if m.SendUserDeletedEmailFunc != nil {
		return m.SendUserDeletedEmailFunc(ctx, userEmail, userName)
	}
	return nil
}

func (m *MockEmailService) SendEmailUpdateConfirmation(ctx context.Context,
	userEmail, userName, oldEmail, newEmail, token string) error {
	if m.SendEmailUpdateConfirmationFunc != nil {
		return m.SendEmailUpdateConfirmationFunc(ctx, userEmail, userName,
			oldEmail, newEmail, token)
	}
	return nil
}

func (m *MockEmailService) SendCustomEmail(ctx context.Context,
	userID uuid.UUID, subject, body string) error {
	if m.SendCustomEmailFunc != nil {
		return m.SendCustomEmailFunc(ctx, userID, subject, body)
	}
	return nil
}

func (m *MockEmailService) SendDirectEmail(ctx context.Context,
	recipientEmail, language, subject, body string) error {
	if m.SendDirectEmailFunc != nil {
		return m.SendDirectEmailFunc(ctx, recipientEmail, language, subject,
			body)
	}
	return nil
}

func (m *MockEmailService) SendTicketConfirmationEmail(ctx context.Context,
	ticketID uuid.UUID) error {
	if m.SendTicketConfirmationEmailFunc != nil {
		return m.SendTicketConfirmationEmailFunc(ctx, ticketID)
	}
	return nil
}

func (m *MockEmailService) SendTicketReplyUserEmail(ctx context.Context,
	ticketID, messageID uuid.UUID) error {
	if m.SendTicketReplyUserEmailFunc != nil {
		return m.SendTicketReplyUserEmailFunc(ctx, ticketID, messageID)
	}
	return nil
}

func (m *MockEmailService) SendTicketReplyAdminEmail(ctx context.Context,
	ticketID, messageID uuid.UUID) error {
	if m.SendTicketReplyAdminEmailFunc != nil {
		return m.SendTicketReplyAdminEmailFunc(ctx, ticketID, messageID)
	}
	return nil
}
