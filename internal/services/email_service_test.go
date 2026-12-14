package services_test

import (
	"bytes"
	"context"
	"io"
	"mime/quotedprintable"
	"os"
	"strings"
	"testing"

	"errors"
	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"
)

func readSentEmailBody(t *testing.T, msg *gomail.Message) string {
	t.Helper()

	var buf bytes.Buffer
	_, err := msg.WriteTo(&buf)
	assert.NoError(t, err)

	parts := strings.SplitN(buf.String(), "\r\n\r\n", 2)
	if !assert.Len(t, parts, 2) {
		return ""
	}

	decoded, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(parts[1])))
	assert.NoError(t, err)
	return string(decoded)
}

func TestMain(m *testing.M) {
	translation.LoadTranslation()
	os.Exit(m.Run())
}

var testEmailServiceCfg = services.EmailServiceConfig{
	SenderEmail: "sender@example.com",
	FrontendURL: "http://localhost:3000",
}

func TestSendAdminAlertEmail(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	newUser := models.User{Username: "newguy", Email: "newguy@mail.com"}
	adminUser := testmodels.NewAdminLoginUser()

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return &newUser, nil
			},
			GetUsersFunc: func(ctx context.Context, filter dtos.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return []models.User{adminUser}, 0, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminAlertEmail(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - New User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminAlertEmail(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Get Admins", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return &newUser, nil
			},
			GetUsersFunc: func(ctx context.Context, filter dtos.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return nil, 0, errors.New("database error")
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminAlertEmail(ctx, userID)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to get admins:")
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Email Soft Fail", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return &newUser, nil
			},
			GetUsersFunc: func(ctx context.Context, filter dtos.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return []models.User{adminUser}, 0, nil
			},
		}
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminAlertEmail(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendWelcomeEmail(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	user := models.User{Name: "John Doe", Email: "john@mail.com"}

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return &user, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendWelcomeEmail(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendWelcomeEmail(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Email Failure", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return &user, nil
			},
		}
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendWelcomeEmail(ctx, userID)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send welcome email to")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendAnalysisDoneEmail(t *testing.T) {
	ctx := context.Background()
	analysisID := uuid.New()
	mockAnalysis := testmodels.CreateMockAnalysis()

	t.Run("Success - Completed", func(t *testing.T) {
		mockAnalysis.Status = models.AnalysisStatusDone
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Analysis, error) {
				return &mockAnalysis, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, analysisRepo, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAnalysisDoneEmail(ctx, analysisID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Failed Status", func(t *testing.T) {
		mockAnalysis.Status = models.AnalysisStatusFailed
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Analysis, error) {
				return &mockAnalysis, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, analysisRepo, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAnalysisDoneEmail(ctx, analysisID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - Analysis Not Found", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Analysis, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, analysisRepo, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAnalysisDoneEmail(ctx, analysisID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Mail Failure", func(t *testing.T) {
		analysisRepo := &mocks.MockAnalysisRepository{
			GetAnalysisByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Analysis, error) {
				return &mockAnalysis, nil
			},
		}
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(nil, analysisRepo, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAnalysisDoneEmail(ctx, analysisID)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send analysis email to")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendAdminTicketEmail(t *testing.T) {
	ctx := context.Background()
	ticketID := uuid.New()
	mockTicket := models.Ticket{
		Name:    "John Doe",
		Email:   "john@mail.com",
		Subject: "Test Subject",
		Message: "Test message body",
	}
	adminUser := testmodels.NewAdminLoginUser()

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &mockTicket, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter dtos.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return []models.User{adminUser}, 0, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, ticketRepo, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminTicketEmail(ctx, ticketID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - Ticket Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		userRepo := &mocks.MockUserRepository{}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, ticketRepo, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminTicketEmail(ctx, ticketID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Get Admins", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &mockTicket, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter dtos.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return nil, 0, errors.New("database error")
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(userRepo, nil, ticketRepo, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminTicketEmail(ctx, ticketID)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to get admins:")
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Email Soft Fail", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &mockTicket, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter dtos.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return []models.User{adminUser}, 0, nil
			},
		}
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(userRepo, nil, ticketRepo, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendAdminTicketEmail(ctx, ticketID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendFinishedTicketEmail(t *testing.T) {
	ctx := context.Background()
	ticketID := uuid.New()
	mockTicket := models.Ticket{
		Name:    "Jane Doe",
		Email:   "jane@mail.com",
		Subject: "Login Issue",
		Message: "I cannot log in to the system",
	}

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &mockTicket, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendFinishedTicketEmail(ctx, ticketID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - Ticket Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendFinishedTicketEmail(ctx, ticketID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Email Failure", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &mockTicket, nil
			},
		}
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendFinishedTicketEmail(ctx, ticketID)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send ticket email to")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendPasswordResetEmail(t *testing.T) {
	ctx := context.Background()
	userEmail := "john@mail.com"
	userName := "John Doe"
	token := "resettoken123"

	t.Run("Success", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, nil, resetRepo, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendPasswordResetEmail(ctx, userEmail, userName, token)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - Token Not Found", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context,
				token string) (*models.PasswordReset, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, nil, resetRepo, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendPasswordResetEmail(ctx, userEmail, userName, token)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Email Failure", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{}
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(nil, nil, nil, resetRepo, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendPasswordResetEmail(ctx, userEmail, userName, token)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send reset email to")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendUserDeletedEmail(t *testing.T) {
	ctx := context.Background()
	userEmail := "john@mail.com"
	userName := "John Doe"

	t.Run("Success", func(t *testing.T) {
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendUserDeletedEmail(ctx, userEmail, userName)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - User Still Exists", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context,
				email string) (*models.User, error) {
				return &models.User{ID: uuid.New()}, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendUserDeletedEmail(ctx, userEmail, userName)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len(),
			"skip must log a warning, no email sent")
	})

	t.Run("Error - Send Email Failure", func(t *testing.T) {
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(nil, nil, nil, nil, nil, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendUserDeletedEmail(ctx, userEmail, userName)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send deletion email to")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendEmailUpdateConfirmation(t *testing.T) {
	ctx := context.Background()
	userEmail := "john@mail.com"
	userName := "John Doe"
	oldEmail := "john@mail.com"
	newEmail := "john.doe@mail.com"
	token := "updatetoken123"

	t.Run("Success", func(t *testing.T) {
		updateRepo := &mocks.MockEmailUpdateRepository{}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, nil, nil, updateRepo, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendEmailUpdateConfirmation(ctx, userEmail, userName,
			oldEmail, newEmail, token)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - Request Not Found", func(t *testing.T) {
		updateRepo := &mocks.MockEmailUpdateRepository{
			GetByTokenFunc: func(ctx context.Context,
				token string) (*models.EmailUpdateRequest, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, nil, nil, updateRepo, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendEmailUpdateConfirmation(ctx, userEmail, userName,
			oldEmail, newEmail, token)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Email Failure", func(t *testing.T) {
		sender := &mocks.MockEmailSender{
			ShouldFail: true,
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(nil, nil, nil, nil, &mocks.MockEmailUpdateRepository{}, sender, mockLogger, testEmailServiceCfg)
		err := svc.SendEmailUpdateConfirmation(ctx, userEmail, userName,
			oldEmail, newEmail, token)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send email update confirmation to")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendCustomEmail(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	activeUser := models.User{
		Name:     "Nick",
		Username: "nick",
		Email:    "nick@mail.com",
		Language: "en",
	}
	subject := "Maintenance"
	body := "The system will be down tonight."

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return &activeUser, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendCustomEmail(ctx, userID, subject, body)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendCustomEmail(ctx, userID, subject, body)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Failure", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.User, error) {
				return &activeUser, nil
			},
		}
		sender := &mocks.MockEmailSender{ShouldFail: true}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(userRepo, nil, nil, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendCustomEmail(ctx, userID, subject, body)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send email to")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendTicketConfirmationEmail(t *testing.T) {
	ctx := context.Background()
	ticketID := uuid.New()
	mockTicket := models.Ticket{
		ID:          ticketID,
		Name:        "Maria",
		Email:       "maria@mail.com",
		Subject:     "Help needed",
		Language:    "pt",
		AccessToken: "secret-confirm-token",
	}

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &mockTicket, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketConfirmationEmail(ctx, ticketID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
		if assert.Len(t, sender.Sent, 1) {
			body := readSentEmailBody(t, sender.Sent[0])
			assert.Contains(t, body, "http://localhost:3000/tickets/secret-confirm-token")
			assert.Contains(t, body, "não responda")
			assert.Contains(t, body, `href="http://localhost:3000"`)
		}
	})

	t.Run("Skip - Ticket Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketConfirmationEmail(ctx, ticketID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Send Failure", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &mockTicket, nil
			},
		}
		sender := &mocks.MockEmailSender{ShouldFail: true}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketConfirmationEmail(ctx, ticketID)

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send ticket confirmation email")
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendTicketReplyUserEmail(t *testing.T) {
	ctx := context.Background()
	ticketID := uuid.New()
	messageID := uuid.New()
	mockTicket := models.Ticket{
		ID:          ticketID,
		Name:        "Maria",
		Email:       "maria@mail.com",
		Subject:     "Help needed",
		Language:    "en",
		AccessToken: "secret-reply-token",
	}
	mockMsg := models.TicketMessage{
		ID:         messageID,
		TicketID:   ticketID,
		SenderType: models.TicketMessageSenderAdmin,
		Message:    "Here is our response.",
	}

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &mockTicket, nil
			},
			GetTicketMessageByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.TicketMessage, error) {
				return &mockMsg, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketReplyUserEmail(ctx, ticketID, messageID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
		if assert.Len(t, sender.Sent, 1) {
			body := readSentEmailBody(t, sender.Sent[0])
			assert.Contains(t, body, "http://localhost:3000/tickets/secret-reply-token")
			assert.Contains(t, body, "please do not reply")
			assert.Contains(t, body, `href="http://localhost:3000"`)
		}
	})

	t.Run("Skip - Message Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &mockTicket, nil
			},
			GetTicketMessageByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.TicketMessage, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketReplyUserEmail(ctx, ticketID, messageID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Skip - Message Belongs To Other Ticket", func(t *testing.T) {
		wrongMsg := mockMsg
		wrongMsg.TicketID = uuid.New()
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &mockTicket, nil
			},
			GetTicketMessageByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.TicketMessage, error) {
				return &wrongMsg, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketReplyUserEmail(ctx, ticketID, messageID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendTicketReplyAdminEmail(t *testing.T) {
	ctx := context.Background()
	ticketID := uuid.New()
	messageID := uuid.New()
	mockMsg := models.TicketMessage{
		ID:         messageID,
		TicketID:   ticketID,
		SenderType: models.TicketMessageSenderCollaborator,
		Message:    "User follow up.",
	}

	t.Run("Success - Assigned Admin", func(t *testing.T) {
		admin := testmodels.NewAdminLoginUser()
		ticket := models.Ticket{
			ID:      ticketID,
			Name:    "Maria",
			Email:   "maria@mail.com",
			Subject: "Help needed",
			AdminID: &admin.ID,
			Admin:   &admin,
		}
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &ticket, nil
			},
			GetTicketMessageByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.TicketMessage, error) {
				return &mockMsg, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketReplyAdminEmail(ctx, ticketID, messageID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Unassigned Broadcast To Active Admins", func(t *testing.T) {
		ticket := models.Ticket{
			ID:      ticketID,
			Name:    "Maria",
			Email:   "maria@mail.com",
			Subject: "Help needed",
		}
		admin1 := testmodels.NewAdminLoginUser()
		admin2 := testmodels.NewAdminLoginUser()
		admin2.Email = "admin2@mail.com"

		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &ticket, nil
			},
			GetTicketMessageByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.TicketMessage, error) {
				return &mockMsg, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter dtos.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return []models.User{admin1, admin2}, 2, nil
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(userRepo, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketReplyAdminEmail(ctx, ticketID, messageID)

		assert.NoError(t, err)
		assert.Equal(t, 2, logs.Len())
	})

	t.Run("Skip - Ticket Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewEmailService(nil, nil, ticketRepo, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendTicketReplyAdminEmail(ctx, ticketID, messageID)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestSendDirectEmail(t *testing.T) {
	ctx := context.Background()
	recipient := "someone@example.com"

	t.Run("Success", func(t *testing.T) {
		sender := &mocks.MockEmailSender{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewEmailService(nil, nil, nil, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendDirectEmail(ctx, recipient, "es", "Hello", "Message.")

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
		if assert.Len(t, sender.Sent, 1) {
			body := readSentEmailBody(t, sender.Sent[0])
			assert.Contains(t, body, "no responda")
			assert.Contains(t, body, `href="http://localhost:3000"`)
		}
	})

	t.Run("Error - Send Failure", func(t *testing.T) {
		sender := &mocks.MockEmailSender{ShouldFail: true}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewEmailService(nil, nil, nil, nil, nil,
			sender, mockLogger, testEmailServiceCfg)
		err := svc.SendDirectEmail(ctx, recipient, "en", "Hello", "Message.")

		assert.Error(t, err)
		assert.ErrorContains(t, err, "Failed to send email to")
		assert.Equal(t, 1, logs.Len())
	})
}
