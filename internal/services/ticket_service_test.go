package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/security"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestTicketFindAll(t *testing.T) {
	ctx := context.Background()
	admin := testmodels.NewAdminLoginUser()

	ticket := testmodels.NewTicket(
		uuid.NewString(),
		"Jão",
		"jão@mail.com",
		"Fiocruz",
		"Wrong password",
		"Cannot access my account.",
		&admin,
	)

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketsFunc: func(ctx context.Context, filter dtos.TicketFilter) (
				[]models.Ticket, error) {
				return []models.Ticket{ticket}, nil
			},
		}

		service := services.NewTicketService(ticketRepo, nil, nil)
		result, err := service.FindAll(ctx, dtos.TicketFilter{})

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, ticket, result[0])
	})

	t.Run("Error", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketsFunc: func(ctx context.Context, filter dtos.TicketFilter) (
				[]models.Ticket, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.FindAll(ctx, dtos.TicketFilter{})

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestTicketFindByID(t *testing.T) {
	ctx := context.Background()
	admin := testmodels.NewAdminLoginUser()

	ticket := testmodels.NewTicket(
		uuid.NewString(),
		"Jão",
		"jão@mail.com",
		"Fiocruz",
		"Wrong password",
		"Cannot access my account.",
		&admin,
	)

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &ticket, nil
			},
		}

		service := services.NewTicketService(ticketRepo, nil, nil)
		result, err := service.FindByID(ctx, ticket.ID)

		assert.NoError(t, err)
		assert.Equal(t, ticket, *result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.FindByID(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())

		var loggedTicketID string
		for _, entry := range logs.All() {
			for _, field := range entry.Context {
				if field.Key == "ticket_id" {
					loggedTicketID = field.String
				}
			}
		}
		assert.Equal(t, ticket.ID.String(), loggedTicketID)
	})

	t.Run("Error - Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.FindByID(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestTicketCreate(t *testing.T) {
	ctx := context.Background()
	input := dtos.CreateTicketInput{
		Name:        "Jão",
		Email:       "jão@mail.com",
		Institution: "Fiocruz",
		Subject:     "Wrong password",
		Message:     "Cannot access my account.",
	}

	t.Run("Success", func(t *testing.T) {
		createOrder, enqueueOrder := 0, 0
		ticketRepo := &mocks.MockTicketRepository{
			CreateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				createOrder = enqueueOrder + 1
				return nil
			},
		}

		asynqClient := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueueOrder = createOrder + 1
				return &asynq.TaskInfo{ID: "task-id", Queue: "email"}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		service := services.NewTicketService(ticketRepo, asynqClient,
			mockLogger)
		result, err := service.Create(ctx, input, "en")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, input.Name, result.Name)
		assert.Equal(t, models.TicketStatusOpen, result.Status)
		assert.NotZero(t, result.ID,
			"ticket ID must be pre-generated, not from the DB write")
		assert.NotEmpty(t, result.AccessTokenHash)
		assert.Len(t, result.AccessTokenHash, 64)
		assert.Equal(t, 2, asynqClient.EnqueueCount)
		assert.Less(t, enqueueOrder, createOrder,
			"task must be enqueued before the ticket is created")
		assert.Equal(t, 2, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			CreateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		asynqClient := &mocks.MockTaskQueue{}

		service := services.NewTicketService(ticketRepo, asynqClient,
			mockLogger)
		result, err := service.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, asynqClient.DeleteCalled)
		assert.Equal(t, 2, asynqClient.DeleteCallCount)
		assert.Equal(t, tasks.QueueEmail, asynqClient.DeleteQueue)
		assert.Equal(t, "mock-task-id", asynqClient.DeleteWith)
	})

	t.Run("Error - Confirmation Enqueue Fail Rolls Back Admin Task", func(t *testing.T) {
		created := false
		ticketRepo := &mocks.MockTicketRepository{
			CreateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				created = true
				return nil
			},
		}
		callNum := 0
		asynqClient := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				callNum++
				if callNum == 1 {
					return &asynq.TaskInfo{ID: "admin-task-id", Queue: tasks.QueueEmail}, nil
				}
				return nil, errors.New("redis error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, asynqClient,
			mockLogger)
		result, err := service.Create(ctx, input, "en")

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.False(t, created)
		assert.True(t, asynqClient.DeleteCalled)
		assert.Equal(t, 1, asynqClient.DeleteCallCount)
		assert.Equal(t, "admin-task-id", asynqClient.DeleteWith)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		created := false
		ticketRepo := &mocks.MockTicketRepository{
			CreateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				created = true
				return nil
			},
		}
		asynqClient := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis connection refused")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, asynqClient,
			mockLogger)
		result, err := service.Create(ctx, input, "en")

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.False(t, created, "ticket must not be created when enqueue fails")
		assert.False(t, asynqClient.DeleteCalled)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestTicketAssign(t *testing.T) {
	ctx := context.Background()
	admin := testmodels.NewAdminLoginUser()

	ticket := testmodels.NewTicket(
		uuid.NewString(),
		"Jão",
		"jão@mail.com",
		"Fiocruz",
		"Wrong password",
		"Cannot access my account.",
		nil,
	)

	t.Run("Success", func(t *testing.T) {
		dbTicket := ticket

		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				if dbTicket.AdminID != nil {
					dbTicket.Admin = &admin
				}
				ticketToReturn := dbTicket
				return &ticketToReturn, nil
			},
			UpdateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				dbTicket = *ticket
				return nil
			},
		}

		service := services.NewTicketService(ticketRepo, nil, nil)
		result, err := service.Assign(ctx, ticket.ID, admin.ID)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, models.TicketStatusInProgress, result.Status)
		assert.Equal(t, &admin.ID, result.AdminID)
		assert.NotNil(t, result.Admin)
		assert.Equal(t, admin.Username, result.Admin.Username)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.Assign(ctx, ticket.ID, admin.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetByID Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.Assign(ctx, ticket.ID, admin.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Invalid Ticket Status", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				inProgressTicket := ticket
				inProgressTicket.Status = models.TicketStatusInProgress
				return &inProgressTicket, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.Assign(ctx, ticket.ID, admin.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrTicketIsNotOpen)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &ticket, nil
			},
			UpdateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.Assign(ctx, ticket.ID, admin.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestTicketResolve(t *testing.T) {
	ctx := context.Background()
	admin := testmodels.NewAdminLoginUser()

	ticket := testmodels.NewTicket(
		uuid.NewString(),
		"Jão",
		"jão@mail.com",
		"Fiocruz",
		"Wrong password",
		"Cannot access my account.",
		&admin,
	)

	t.Run("Success", func(t *testing.T) {
		updateOrder, enqueueOrder := 0, 0
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				ticketToResolve := ticket
				return &ticketToResolve, nil
			},
			UpdateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				updateOrder = enqueueOrder + 1
				return nil
			},
		}
		asynqClient := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueueOrder = updateOrder + 1
				return &asynq.TaskInfo{ID: "task-id", Queue: "email"}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		service := services.NewTicketService(ticketRepo, asynqClient,
			mockLogger)
		result, err := service.Resolve(ctx, ticket.ID)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, models.TicketStatusResolved, result.Status)
		assert.Less(t, enqueueOrder, updateOrder,
			"task must be enqueued before the ticket is updated")
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		updated := false
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				ticketToResolve := ticket
				return &ticketToResolve, nil
			},
			UpdateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				updated = true
				return nil
			},
		}
		failingEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis timeout")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, failingEnqueuer,
			mockLogger)
		result, err := service.Resolve(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.False(t, updated, "ticket must not be resolved when enqueue fails")
		assert.False(t, failingEnqueuer.DeleteCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.Resolve(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetByID Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.Resolve(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Already Resolved", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				resolvedTicket := ticket
				resolvedTicket.Status = models.TicketStatusResolved
				return &resolvedTicket, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		result, err := service.Resolve(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrTicketAlreadyResolvedStatus)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &ticket, nil
			},
			UpdateTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		taskQueue := &mocks.MockTaskQueue{}
		service := services.NewTicketService(ticketRepo, taskQueue, mockLogger)
		result, err := service.Resolve(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, taskQueue.DeleteCalled)
		assert.Equal(t, tasks.QueueEmail, taskQueue.DeleteQueue)
		assert.Equal(t, "mock-task-id", taskQueue.DeleteWith)
	})
}

func TestTicketDelete(t *testing.T) {
	ctx := context.Background()
	admin := testmodels.NewAdminLoginUser()

	ticket := testmodels.NewTicket(
		uuid.NewString(),
		"Jão",
		"jão@mail.com",
		"Fiocruz",
		"Wrong password",
		"Cannot access my account.",
		&admin,
	)

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &ticket, nil
			},
		}

		service := services.NewTicketService(ticketRepo, nil, nil)
		err := service.Delete(ctx, ticket.ID)

		assert.NoError(t, err)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		err := service.Delete(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetByID Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		err := service.Delete(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Ticket In Progress", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				inProgressTicket := ticket
				inProgressTicket.Status = models.TicketStatusInProgress
				return &inProgressTicket, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		err := service.Delete(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrDeleteActiveTicket)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (
				*models.Ticket, error) {
				return &ticket, nil
			},
			DeleteTicketFunc: func(ctx context.Context,
				ticket *models.Ticket) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		err := service.Delete(ctx, ticket.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestTicketFindMessagesByTicketID(t *testing.T) {
	ctx := context.Background()
	admin := testmodels.NewAdminLoginUser()
	ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
		"Fiocruz", "Subject", "Message", &admin)
	msg := models.TicketMessage{
		ID:         uuid.New(),
		TicketID:   ticket.ID,
		SenderType: models.TicketMessageSenderCollaborator,
		Message:    "Reply",
	}

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &ticket, nil
			},
			GetTicketMessagesByTicketIDFunc: func(ctx context.Context, ticketID uuid.UUID) ([]models.TicketMessage, error) {
				assert.Equal(t, ticket.ID, ticketID)
				return []models.TicketMessage{msg}, nil
			},
		}

		service := services.NewTicketService(ticketRepo, nil, nil)
		msgs, err := service.FindMessagesByTicketID(ctx, ticket.ID)

		assert.NoError(t, err)
		assert.Len(t, msgs, 1)
		assert.Equal(t, msg.ID, msgs[0].ID)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		msgs, err := service.FindMessagesByTicketID(ctx, ticket.ID)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, msgs)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Messages DB Failure", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &ticket, nil
			},
			GetTicketMessagesByTicketIDFunc: func(ctx context.Context, ticketID uuid.UUID) ([]models.TicketMessage, error) {
				return nil, errors.New("db failure")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		msgs, err := service.FindMessagesByTicketID(ctx, ticket.ID)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, msgs)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestTicketFindByToken(t *testing.T) {
	ctx := context.Background()
	rawToken := "secret-raw-token"
	expectedHash := security.HashToken(rawToken)
	ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
		"Fiocruz", "Subject", "Message", nil)
	msg := models.TicketMessage{
		ID:         uuid.New(),
		TicketID:   ticket.ID,
		SenderType: models.TicketMessageSenderAdmin,
		Message:    "Support reply",
	}

	t.Run("Success", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				assert.Equal(t, expectedHash, tokenHash)
				tCopy := ticket
				return &tCopy, nil
			},
			GetTicketMessagesByTicketIDFunc: func(ctx context.Context, ticketID uuid.UUID) ([]models.TicketMessage, error) {
				return []models.TicketMessage{msg}, nil
			},
		}

		service := services.NewTicketService(ticketRepo, nil, nil)
		res, err := service.FindByToken(ctx, rawToken)

		assert.NoError(t, err)
		if assert.NotNil(t, res) {
			assert.Equal(t, ticket.ID, res.ID)
			assert.Len(t, res.Messages, 1)
			assert.Equal(t, msg.ID, res.Messages[0].ID)
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		res, err := service.FindByToken(ctx, rawToken)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, res)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				return nil, errors.New("db error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		res, err := service.FindByToken(ctx, rawToken)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, res)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestTicketReplyAsAdmin(t *testing.T) {
	ctx := context.Background()
	admin := testmodels.NewAdminLoginUser()
	input := dtos.CreateTicketMessageInput{Message: "We fixed your account."}

	t.Run("Success - Open Ticket Auto-Assigns", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", nil)
		updateCalled := false
		createCalled := false
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				tCopy := ticket
				return &tCopy, nil
			},
			UpdateTicketFunc: func(ctx context.Context, updated *models.Ticket) error {
				updateCalled = true
				assert.Equal(t, models.TicketStatusInProgress, updated.Status)
				if assert.NotNil(t, updated.AdminID) {
					assert.Equal(t, admin.ID, *updated.AdminID)
				}
				return nil
			},
			CreateTicketMessageFunc: func(ctx context.Context, msg *models.TicketMessage) error {
				createCalled = true
				assert.Equal(t, models.TicketMessageSenderAdmin, msg.SenderType)
				assert.Equal(t, input.Message, msg.Message)
				return nil
			},
			GetTicketMessageByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.TicketMessage, error) {
				return &models.TicketMessage{
					ID:         id,
					TicketID:   ticket.ID,
					SenderType: models.TicketMessageSenderAdmin,
					AdminID:    &admin.ID,
					Admin:      &admin,
					Message:    input.Message,
				}, nil
			},
		}
		asynqClient := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		service := services.NewTicketService(ticketRepo, asynqClient, mockLogger)
		msg, err := service.ReplyAsAdmin(ctx, ticket.ID, admin.ID, input)

		assert.NoError(t, err)
		assert.True(t, updateCalled)
		assert.True(t, createCalled)
		assert.True(t, asynqClient.EnqueueCalled)
		if assert.NotNil(t, msg) && assert.NotNil(t, msg.Admin) {
			assert.Equal(t, admin.Username, msg.Admin.Username)
		}
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - InProgress Ticket Does Not Re-Assign", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", &admin)
		ticket.Status = models.TicketStatusInProgress
		updateCalled := false
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				tCopy := ticket
				return &tCopy, nil
			},
			UpdateTicketFunc: func(ctx context.Context, updated *models.Ticket) error {
				updateCalled = true
				return nil
			},
			GetTicketMessageByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.TicketMessage, error) {
				return &models.TicketMessage{
					ID:         id,
					TicketID:   ticket.ID,
					SenderType: models.TicketMessageSenderAdmin,
					Message:    input.Message,
				}, nil
			},
		}
		asynqClient := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.InfoLevel)

		service := services.NewTicketService(ticketRepo, asynqClient, mockLogger)
		msg, err := service.ReplyAsAdmin(ctx, ticket.ID, admin.ID, input)

		assert.NoError(t, err)
		assert.False(t, updateCalled)
		assert.NotNil(t, msg)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		msg, err := service.ReplyAsAdmin(ctx, uuid.New(), admin.ID, input)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, msg)
	})

	t.Run("Error - Ticket Resolved", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", &admin)
		ticket.Status = models.TicketStatusResolved
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &ticket, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		msg, err := service.ReplyAsAdmin(ctx, ticket.ID, admin.ID, input)

		assert.ErrorIs(t, err, apperrors.ErrTicketResolvedReply)
		assert.Nil(t, msg)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", &admin)
		ticket.Status = models.TicketStatusInProgress
		created := false
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &ticket, nil
			},
			CreateTicketMessageFunc: func(ctx context.Context, msg *models.TicketMessage) error {
				created = true
				return nil
			},
		}
		asynqClient := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis down")
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, asynqClient, mockLogger)
		msg, err := service.ReplyAsAdmin(ctx, ticket.ID, admin.ID, input)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, msg)
		assert.False(t, created)
	})

	t.Run("Error - CreateMessage Fail Rolls Back Task", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", &admin)
		ticket.Status = models.TicketStatusInProgress
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
				return &ticket, nil
			},
			CreateTicketMessageFunc: func(ctx context.Context, msg *models.TicketMessage) error {
				return errors.New("db error")
			},
		}
		asynqClient := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, asynqClient, mockLogger)
		msg, err := service.ReplyAsAdmin(ctx, ticket.ID, admin.ID, input)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, msg)
		assert.True(t, asynqClient.DeleteCalled)
	})
}

func TestTicketReplyAsUser(t *testing.T) {
	ctx := context.Background()
	rawToken := "user-raw-token"
	input := dtos.CreateTicketMessageInput{Message: "Thanks, any update?"}

	t.Run("Success", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", nil)
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				assert.Equal(t, security.HashToken(rawToken), tokenHash)
				return &ticket, nil
			},
			CreateTicketMessageFunc: func(ctx context.Context, msg *models.TicketMessage) error {
				assert.Equal(t, models.TicketMessageSenderCollaborator, msg.SenderType)
				assert.Nil(t, msg.AdminID)
				return nil
			},
		}
		asynqClient := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		service := services.NewTicketService(ticketRepo, asynqClient, mockLogger)
		msg, ticketName, err := service.ReplyAsUser(ctx, rawToken, input)

		assert.NoError(t, err)
		assert.Equal(t, ticket.Name, ticketName)
		assert.True(t, asynqClient.EnqueueCalled)
		if assert.NotNil(t, msg) {
			assert.Equal(t, ticket.ID, msg.TicketID)
			assert.Equal(t, input.Message, msg.Message)
		}
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		msg, name, err := service.ReplyAsUser(ctx, rawToken, input)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Nil(t, msg)
		assert.Empty(t, name)
	})

	t.Run("Error - Ticket Resolved", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", nil)
		ticket.Status = models.TicketStatusResolved
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				return &ticket, nil
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewTicketService(ticketRepo, nil, mockLogger)
		msg, name, err := service.ReplyAsUser(ctx, rawToken, input)

		assert.ErrorIs(t, err, apperrors.ErrTicketResolvedReply)
		assert.Nil(t, msg)
		assert.Empty(t, name)
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", nil)
		created := false
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				return &ticket, nil
			},
			CreateTicketMessageFunc: func(ctx context.Context, msg *models.TicketMessage) error {
				created = true
				return nil
			},
		}
		asynqClient := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis down")
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, asynqClient, mockLogger)
		msg, _, err := service.ReplyAsUser(ctx, rawToken, input)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, msg)
		assert.False(t, created)
	})

	t.Run("Error - CreateMessage Fail Rolls Back Task", func(t *testing.T) {
		ticket := testmodels.NewTicket(uuid.NewString(), "Jão", "jao@mail.com",
			"Fiocruz", "Subject", "Message", nil)
		ticketRepo := &mocks.MockTicketRepository{
			GetTicketByTokenHashFunc: func(ctx context.Context, tokenHash string) (*models.Ticket, error) {
				return &ticket, nil
			},
			CreateTicketMessageFunc: func(ctx context.Context, msg *models.TicketMessage) error {
				return errors.New("db error")
			},
		}
		asynqClient := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewTicketService(ticketRepo, asynqClient, mockLogger)
		msg, _, err := service.ReplyAsUser(ctx, rawToken, input)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Nil(t, msg)
		assert.True(t, asynqClient.DeleteCalled)
	})
}
