package workers_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/workers"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestEmailTaskHandlerProcessTask(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Admin Alert Email", func(t *testing.T) {
		userID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendAdminAlertEmailFunc: func(ctx context.Context,
				newUserID uuid.UUID) error {
				assert.Equal(t, userID, newUserID)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.AdminAlertEmailPayload{
			NewUserID: userID})
		task := asynq.NewTask(tasks.TaskTypeAdminAlertEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Admin Alert JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeAdminAlertEmail, []byte(
			`{"new_user_id": "invalid-uuid"`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - Admin Alert Service Failure", func(t *testing.T) {
		userID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendAdminAlertEmailFunc: func(ctx context.Context,
				newUserID uuid.UUID) error {
				return errors.New("service internal error")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.AdminAlertEmailPayload{
			NewUserID: userID})
		task := asynq.NewTask(tasks.TaskTypeAdminAlertEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "service internal error")
	})

	t.Run("Success - Welcome Email", func(t *testing.T) {
		userID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendWelcomeEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID) error {
				assert.Equal(t, userID, receivedID)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.WelcomeEmailPayload{
			UserID: userID})
		task := asynq.NewTask(tasks.TaskTypeWelcomeEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Welcome Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeWelcomeEmail, []byte(
			`broken json`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
	})

	t.Run("Success - Analysis Done Email", func(t *testing.T) {
		analysisID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendAnalysisDoneEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID) error {
				assert.Equal(t, analysisID, receivedID)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.AnalysisDoneEmailPayload{
			AnalysisID: analysisID})
		task := asynq.NewTask(tasks.TaskTypeAnalysisDoneEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Analysis Done Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeAnalysisDoneEmail, []byte(
			`[1, 2, 3]`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
	})

	t.Run("Error - Analysis Done Service Failure", func(t *testing.T) {
		analysisID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendAnalysisDoneEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID) error {
				return errors.New("smtp timeout")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.AnalysisDoneEmailPayload{
			AnalysisID: analysisID})
		task := asynq.NewTask(tasks.TaskTypeAnalysisDoneEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "smtp timeout")
	})

	t.Run("Error - Unknown Task Type", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask("email:alien_task", []byte(`{}`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "unknown task type: email:alien_task")
	})

	t.Run("Success - Admin Ticket Email", func(t *testing.T) {
		ticketID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendAdminTicketEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID) error {
				assert.Equal(t, ticketID, receivedID)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.AdminTicketEmailPayload{
			TicketID: ticketID})
		task := asynq.NewTask(tasks.TaskTypeAdminTicketEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Admin Ticket Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeAdminTicketEmail,
			[]byte(`broken json`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - Admin Ticket Email Service Failure", func(t *testing.T) {
		ticketID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendAdminTicketEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID) error {
				return errors.New("smtp connection refused")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.AdminTicketEmailPayload{
			TicketID: ticketID})
		task := asynq.NewTask(tasks.TaskTypeAdminTicketEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "smtp connection refused")
	})

	t.Run("Success - Finished Ticket Email", func(t *testing.T) {
		ticketID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendFinishedTicketEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID) error {
				assert.Equal(t, ticketID, receivedID)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.FinishedTicketEmailPayload{
			TicketID: ticketID})
		task := asynq.NewTask(tasks.TaskTypeFinishedTicketEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Finished Ticket Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeFinishedTicketEmail,
			[]byte(`[1, 2, 3]`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - Finished Ticket Email Service Failure", func(t *testing.T) {
		ticketID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendFinishedTicketEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID) error {
				return errors.New("template render error")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.FinishedTicketEmailPayload{
			TicketID: ticketID})
		task := asynq.NewTask(tasks.TaskTypeFinishedTicketEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "template render error")
	})

	t.Run("Success - Password Reset Email", func(t *testing.T) {
		email := "john@mail.com"
		name := "John Doe"
		token := "token123"
		mockService := &mocks.MockEmailService{
			SendPasswordResetEmailFunc: func(ctx context.Context,
				receivedEmail, receivedName, receivedToken string) error {
				assert.Equal(t, email, receivedEmail)
				assert.Equal(t, name, receivedName)
				assert.Equal(t, token, receivedToken)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.PasswordResetEmailPayload{
			Email: email,
			Name:  name,
			Token: token,
		})
		task := asynq.NewTask(tasks.TaskTypePasswordResetEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Password Reset Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypePasswordResetEmail,
			[]byte(`[1, 2, 3]`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - Password Reset Email Service Failure", func(t *testing.T) {
		email := "john@mail.com"
		name := "John Doe"
		token := "token123"
		mockService := &mocks.MockEmailService{
			SendPasswordResetEmailFunc: func(ctx context.Context,
				receivedEmail, receivedName, receivedToken string) error {
				return errors.New("smtp timeout")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.PasswordResetEmailPayload{
			Email: email,
			Name:  name,
			Token: token,
		})
		task := asynq.NewTask(tasks.TaskTypePasswordResetEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "smtp timeout")
	})

	t.Run("Success - User Deleted Email", func(t *testing.T) {
		email := "john@mail.com"
		name := "John Doe"
		mockService := &mocks.MockEmailService{
			SendUserDeletedEmailFunc: func(ctx context.Context,
				receivedEmail, receivedName string) error {
				assert.Equal(t, email, receivedEmail)
				assert.Equal(t, name, receivedName)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.UserDeletedEmailPayload{
			Email: email,
			Name:  name,
		})
		task := asynq.NewTask(tasks.TaskTypeUserDeletedEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - User Deleted Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeUserDeletedEmail,
			[]byte(`[1, 2, 3]`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - User Deleted Email Service Failure", func(t *testing.T) {
		email := "john@mail.com"
		name := "John Doe"
		mockService := &mocks.MockEmailService{
			SendUserDeletedEmailFunc: func(ctx context.Context,
				receivedEmail, receivedName string) error {
				return errors.New("smtp timeout")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.UserDeletedEmailPayload{
			Email: email,
			Name:  name,
		})
		task := asynq.NewTask(tasks.TaskTypeUserDeletedEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "smtp timeout")
	})

	t.Run("Success - Email Update Confirmation", func(t *testing.T) {
		email := "john@mail.com"
		name := "John Doe"
		oldEmail := "john@mail.com"
		newEmail := "john.doe@mail.com"
		token := "updatetoken123"
		mockService := &mocks.MockEmailService{
			SendEmailUpdateConfirmationFunc: func(ctx context.Context,
				receivedEmail, receivedName, receivedOldEmail,
				receivedNewEmail, receivedToken string) error {
				assert.Equal(t, email, receivedEmail)
				assert.Equal(t, name, receivedName)
				assert.Equal(t, oldEmail, receivedOldEmail)
				assert.Equal(t, newEmail, receivedNewEmail)
				assert.Equal(t, token, receivedToken)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.EmailUpdateConfirmationPayload{
			Email:    email,
			Name:     name,
			OldEmail: oldEmail,
			NewEmail: newEmail,
			Token:    token,
		})
		task := asynq.NewTask(tasks.TaskTypeEmailUpdateConfirmation, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Email Update Confirmation JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeEmailUpdateConfirmation,
			[]byte(`[1, 2, 3]`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - Email Update Confirmation Service Failure", func(t *testing.T) {
		email := "john@mail.com"
		name := "John Doe"
		oldEmail := "john@mail.com"
		newEmail := "john.doe@mail.com"
		token := "updatetoken123"
		mockService := &mocks.MockEmailService{
			SendEmailUpdateConfirmationFunc: func(ctx context.Context,
				receivedEmail, receivedName, receivedOldEmail,
				receivedNewEmail, receivedToken string) error {
				return errors.New("smtp timeout")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.EmailUpdateConfirmationPayload{
			Email:    email,
			Name:     name,
			OldEmail: oldEmail,
			NewEmail: newEmail,
			Token:    token,
		})
		task := asynq.NewTask(tasks.TaskTypeEmailUpdateConfirmation, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "smtp timeout")
	})

	t.Run("Success - Custom Email", func(t *testing.T) {
		userID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendCustomEmailFunc: func(ctx context.Context, id uuid.UUID,
				subject, body string) error {
				assert.Equal(t, userID, id)
				assert.Equal(t, "Maintenance", subject)
				assert.Equal(t, "Down tonight.", body)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.CustomEmailPayload{
			UserID:  userID,
			Subject: "Maintenance",
			Body:    "Down tonight.",
		})
		task := asynq.NewTask(tasks.TaskTypeCustomEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.NoError(t, err)
	})

	t.Run("Error - Custom Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeCustomEmail, []byte(
			`{"user_id": "invalid-uuid"`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - Custom Email Service Failure", func(t *testing.T) {
		userID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendCustomEmailFunc: func(ctx context.Context, id uuid.UUID,
				subject, body string) error {
				return errors.New("smtp timeout")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.CustomEmailPayload{
			UserID:  userID,
			Subject: "Maintenance",
			Body:    "Down tonight.",
		})
		task := asynq.NewTask(tasks.TaskTypeCustomEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "smtp timeout")
	})

	t.Run("Success - Direct Email", func(t *testing.T) {
		mockService := &mocks.MockEmailService{
			SendDirectEmailFunc: func(ctx context.Context, recipientEmail,
				language, subject, body string) error {
				assert.Equal(t, "someone@example.com", recipientEmail)
				assert.Equal(t, "en", language)
				assert.Equal(t, "Hello", subject)
				assert.Equal(t, "Message.", body)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.DirectEmailPayload{
			Email:    "someone@example.com",
			Language: "en",
			Subject:  "Hello",
			Body:     "Message.",
		})
		task := asynq.NewTask(tasks.TaskTypeDirectEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.NoError(t, err)
	})

	t.Run("Error - Direct Email JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeDirectEmail, []byte(`{"email":`))

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Error - Direct Email Service Failure", func(t *testing.T) {
		mockService := &mocks.MockEmailService{
			SendDirectEmailFunc: func(ctx context.Context, recipientEmail,
				language, subject, body string) error {
				return errors.New("smtp timeout")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.DirectEmailPayload{
			Email:    "someone@example.com",
			Language: "en",
			Subject:  "Hello",
			Body:     "Message.",
		})
		task := asynq.NewTask(tasks.TaskTypeDirectEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "smtp timeout")
	})

	t.Run("Success - Ticket Confirmation Email", func(t *testing.T) {
		ticketID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendTicketConfirmationEmailFunc: func(ctx context.Context,
				receivedID uuid.UUID, token string) error {
				assert.Equal(t, ticketID, receivedID)
				assert.Equal(t, "raw-token", token)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.TicketConfirmationEmailPayload{
			TicketID: ticketID,
			Token:    "raw-token",
		})
		task := asynq.NewTask(tasks.TaskTypeTicketConfirmationEmail,
			payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Ticket Confirmation JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeTicketConfirmationEmail,
			[]byte(`{"ticket_id":`))

		err := handler.ProcessTask(ctx, task)

		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})

	t.Run("Success - Ticket Reply User Email", func(t *testing.T) {
		ticketID := uuid.New()
		msgID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendTicketReplyUserEmailFunc: func(ctx context.Context,
				receivedTicketID, receivedMsgID uuid.UUID) error {
				assert.Equal(t, ticketID, receivedTicketID)
				assert.Equal(t, msgID, receivedMsgID)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.TicketReplyUserEmailPayload{
			TicketID:  ticketID,
			MessageID: msgID,
		})
		task := asynq.NewTask(tasks.TaskTypeTicketReplyUserEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Ticket Reply User Service Failure", func(t *testing.T) {
		mockService := &mocks.MockEmailService{
			SendTicketReplyUserEmailFunc: func(ctx context.Context,
				ticketID, messageID uuid.UUID) error {
				return errors.New("smtp error")
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.TicketReplyUserEmailPayload{
			TicketID:  uuid.New(),
			MessageID: uuid.New(),
		})
		task := asynq.NewTask(tasks.TaskTypeTicketReplyUserEmail, payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.EqualError(t, err, "smtp error")
	})

	t.Run("Success - Ticket Reply Admin Email", func(t *testing.T) {
		ticketID := uuid.New()
		msgID := uuid.New()
		mockService := &mocks.MockEmailService{
			SendTicketReplyAdminEmailFunc: func(ctx context.Context,
				receivedTicketID, receivedMsgID uuid.UUID) error {
				assert.Equal(t, ticketID, receivedTicketID)
				assert.Equal(t, msgID, receivedMsgID)
				return nil
			},
		}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		payloadBytes, _ := json.Marshal(tasks.TicketReplyAdminEmailPayload{
			TicketID:  ticketID,
			MessageID: msgID,
		})
		task := asynq.NewTask(tasks.TaskTypeTicketReplyAdminEmail,
			payloadBytes)

		err := handler.ProcessTask(ctx, task)
		assert.NoError(t, err)
	})

	t.Run("Error - Ticket Reply Admin JSON Unmarshal", func(t *testing.T) {
		mockService := &mocks.MockEmailService{}
		handler := workers.NewEmailTaskHandler(mockService, zap.NewNop())

		task := asynq.NewTask(tasks.TaskTypeTicketReplyAdminEmail,
			[]byte(`{"ticket_id":`))

		err := handler.ProcessTask(ctx, task)

		assert.ErrorIs(t, err, asynq.SkipRetry)
		assert.ErrorContains(t, err, "json unmarshal failed:")
	})
}
