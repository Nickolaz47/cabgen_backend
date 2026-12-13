package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func newAdminEmailService(userRepo *mocks.MockUserRepository,
	enqueuer *mocks.MockTaskQueue) *services.AdminEmailService {
	mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)
	return services.NewAdminEmailService(userRepo, enqueuer, mockLogger)
}

func TestAdminEmailSendToUser(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	input := dtos.AdminSendEmailInput{
		Subject: "Maintenance",
		Body:    "The system will be down.",
	}

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.User, error) {
				user := testmodels.NewLoginUser()
				return &user, nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{}

		svc := newAdminEmailService(userRepo, enqueuer)
		err := svc.SendToUser(ctx, userID, input)

		assert.NoError(t, err)
		assert.True(t, enqueuer.EnqueueCalled)
		assert.Equal(t, 1, enqueuer.EnqueueCount)
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		enqueuer := &mocks.MockTaskQueue{}

		svc := newAdminEmailService(userRepo, enqueuer)
		err := svc.SendToUser(ctx, userID, input)

		assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
		assert.False(t, enqueuer.EnqueueCalled)
	})

	t.Run("Error - Enqueue Failure", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(_ context.Context,
				_ uuid.UUID) (*models.User, error) {
				user := testmodels.NewLoginUser()
				return &user, nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, _ *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis down")
			},
		}

		svc := newAdminEmailService(userRepo, enqueuer)
		err := svc.SendToUser(ctx, userID, input)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
	})
}

func TestAdminEmailSendToAllUsers(t *testing.T) {
	ctx := context.Background()
	input := dtos.AdminSendEmailInput{
		Subject: "Maintenance",
		Body:    "The system will be down.",
	}

	newUser := func() models.User { return testmodels.NewLoginUser() }

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(_ context.Context, filter dtos.AdminUserFilter,
				_, _ int) ([]models.User, int64, error) {
				assert.NotNil(t, filter.Active)
				assert.True(t, *filter.Active)
				users := []models.User{newUser(), newUser(), newUser()}
				return users, int64(len(users)), nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{}

		svc := newAdminEmailService(userRepo, enqueuer)
		err := svc.SendToAllUsers(ctx, input)

		assert.NoError(t, err)
		assert.Equal(t, 3, enqueuer.EnqueueCount)
		assert.False(t, enqueuer.DeleteCalled)
	})

	t.Run("Error - No Active Users", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(_ context.Context, _ dtos.AdminUserFilter,
				_, _ int) ([]models.User, int64, error) {
				return []models.User{}, 0, nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{}

		svc := newAdminEmailService(userRepo, enqueuer)
		err := svc.SendToAllUsers(ctx, input)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.False(t, enqueuer.EnqueueCalled)
	})

	t.Run("Error - Partial Enqueue Failure rolls back", func(t *testing.T) {
		users := []models.User{newUser(), newUser(), newUser()}
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(_ context.Context, _ dtos.AdminUserFilter,
				_, _ int) ([]models.User, int64, error) {
				return users, int64(len(users)), nil
			},
		}
		var enqueuer *mocks.MockTaskQueue
		enqueuer = &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, _ *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				if enqueuer.EnqueueCount == 3 {
					return nil, errors.New("redis down")
				}
				return &asynq.TaskInfo{ID: "mock-task-id",
					Queue: "emails"}, nil
			},
		}

		svc := newAdminEmailService(userRepo, enqueuer)
		err := svc.SendToAllUsers(ctx, input)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		// two succeeded before the third failed; both must be rolled back
		assert.Equal(t, 3, enqueuer.EnqueueCount)
		assert.True(t, enqueuer.DeleteCalled)
		assert.Equal(t, 2, enqueuer.DeleteCallCount)
	})
}

func TestAdminEmailSendDirect(t *testing.T) {
	ctx := context.Background()
	input := dtos.AdminDirectEmailInput{
		Email:   "someone@example.com",
		Subject: "Hello",
		Body:    "Message.",
	}

	t.Run("Success", func(t *testing.T) {
		enqueuer := &mocks.MockTaskQueue{}

		svc := newAdminEmailService(&mocks.MockUserRepository{}, enqueuer)
		err := svc.SendDirect(ctx, input, "en")

		assert.NoError(t, err)
		assert.Equal(t, 1, enqueuer.EnqueueCount)
	})

	t.Run("Error - Enqueue Failure", func(t *testing.T) {
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(_ context.Context, _ *asynq.Task,
				_ ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis down")
			},
		}

		svc := newAdminEmailService(&mocks.MockUserRepository{}, enqueuer)
		err := svc.SendDirect(ctx, input, "en")

		assert.ErrorIs(t, err, apperrors.ErrInternal)
	})
}
