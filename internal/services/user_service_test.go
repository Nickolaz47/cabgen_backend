package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestUserFindByID(t *testing.T) {
	user := testmodels.NewLoginUser()
	lang := "en"

	userResponse := user.ToResponse(lang)

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
		}

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, nil, "")
		result, err := service.FindByID(context.Background(), user.ID, lang)

		assert.NoError(t, err)
		assert.Equal(t, &userResponse, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByID(context.Background(), uuid.New(), lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByID(context.Background(), uuid.New(), lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestUserDelete(t *testing.T) {
	user := testmodels.NewLoginUser()

	t.Run("Success - Unassigns Tickets", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			DeleteUserFunc: func(ctx context.Context,
				user *models.User) error {
				return nil
			},
		}

		var unassignedID uuid.UUID
		ticketRepo := &mocks.MockTicketRepository{
			UnassignTicketsByAdminIDFunc: func(ctx context.Context, adminID uuid.UUID) error {
				unassignedID = adminID
				return nil
			},
		}

		taskQueue := &mocks.MockTaskQueue{}

		service := services.NewUserService(userRepo, nil, nil, ticketRepo, nil, taskQueue, nil, t.TempDir())
		err := service.Delete(context.Background(), user.ID)

		assert.NoError(t, err)
		assert.Equal(t, user.ID, unassignedID)
		assert.True(t, taskQueue.EnqueueCalled)
	})

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			DeleteUserFunc: func(ctx context.Context,
				user *models.User) error {
				return nil
			},
		}

		taskQueue := &mocks.MockTaskQueue{}

		service := services.NewUserService(userRepo, nil, nil, &mocks.MockTicketRepository{}, nil, taskQueue, nil, t.TempDir())
		err := service.Delete(context.Background(), user.ID)

		assert.NoError(t, err)
		assert.True(t, taskQueue.EnqueueCalled)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			DeleteUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		taskQueue := &mocks.MockTaskQueue{}

		service := services.NewUserService(userRepo, nil, nil, &mocks.MockTicketRepository{}, nil, taskQueue, mockLogger, "")
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, taskQueue.DeleteCalled)
		assert.Equal(t, tasks.QueueEmail, taskQueue.DeleteQueue)
		assert.Equal(t, "mock-task-id", taskQueue.DeleteWith)
	})

	t.Run("Error - Part of Network", func(t *testing.T) {
		networkUser := testmodels.NewLoginUser()
		networkUser.IsPartOfNetwork = true

		deleted := false
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &networkUser, nil
			},
			DeleteUserFunc: func(ctx context.Context,
				user *models.User) error {
				deleted = true
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		service := services.NewUserService(userRepo, nil, nil,
			&mocks.MockTicketRepository{}, nil, nil, mockLogger, "")
		err := service.Delete(context.Background(), networkUser.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrUserPartOfNetwork)
		assert.False(t, deleted)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Ticket Unassign Fails", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
		}

		ticketRepo := &mocks.MockTicketRepository{
			UnassignTicketsByAdminIDFunc: func(ctx context.Context, adminID uuid.UUID) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		taskQueue := &mocks.MockTaskQueue{}

		service := services.NewUserService(userRepo, nil, nil, ticketRepo, nil, taskQueue, mockLogger, "")
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, taskQueue.DeleteCalled)
		assert.Equal(t, tasks.QueueEmail, taskQueue.DeleteQueue)
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		unassigned := false
		deleted := false
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			DeleteUserFunc: func(ctx context.Context,
				user *models.User) error {
				deleted = true
				return nil
			},
		}

		ticketRepo := &mocks.MockTicketRepository{
			UnassignTicketsByAdminIDFunc: func(ctx context.Context, adminID uuid.UUID) error {
				unassigned = true
				return nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		taskQueue := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis down")
			},
		}

		service := services.NewUserService(userRepo, nil, nil, ticketRepo, nil, taskQueue, mockLogger, "")
		err := service.Delete(context.Background(), user.ID)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.False(t, unassigned, "tickets must not be unassigned when enqueue fails")
		assert.False(t, deleted, "user must not be deleted when enqueue fails")
		assert.False(t, taskQueue.DeleteCalled)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestUserUpdate(t *testing.T) {
	lang := "en"
	userID := uuid.New()

	existingUser := testmodels.NewLoginUser()
	existingUser.ID = userID

	newUsername := "john"
	countryCode := "BRA"

	input := dtos.UserUpdateInput{
		Username:    &newUsername,
		CountryCode: &countryCode,
	}

	country := testmodels.NewCountry("BRA", map[string]string{"en": "Brazil"})

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				code string) (*models.Country, error) {
				return &country, nil
			},
		}

		service := services.NewUserService(userRepo, countryRepo, nil, nil, nil, nil, nil, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.NoError(t, err)
		assert.NotEmpty(t, result)
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Get User Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Conflict Username", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string,
				ID uuid.UUID) (*models.User, error) {
				return &models.User{}, nil
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrConflictUsername)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Duplicate Username Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				code string) (*models.Country, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, countryRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInvalidCountryCode)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				code string) (*models.Country, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, countryRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Update Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context,
				code string) (*models.Country, error) {
				return &country, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, countryRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Language Update", func(t *testing.T) {
		language := "pt"

		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, nil, "")
		input := dtos.UserUpdateInput{Language: &language}

		_, err := service.Update(context.Background(), userID, input, lang)

		assert.NoError(t, err)
		assert.Equal(t, language, existingUser.Language)
	})

	t.Run("Success - Unknown Language Falls Back To En", func(t *testing.T) {
		unknownLanguage := "fr"

		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, nil, "")
		input := dtos.UserUpdateInput{Language: &unknownLanguage}

		_, err := service.Update(context.Background(), userID, input, lang)

		assert.NoError(t, err)
		assert.Equal(t, "en", existingUser.Language)
	})
}

func TestUpdatePassword(t *testing.T) {
	user := testmodels.NewLoginUser()
	user.Password = "$2a$10$fakehashedpassword"

	input := dtos.UpdatePasswordInput{
		CurrentPassword: "oldpassword",
		NewPassword:     "newpassword123",
		ConfirmPassword: "newpassword123",
	}

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, u *models.User) error {
				return nil
			},
		}
		hasher := &mocks.MockHasher{
			CheckPasswordFunc: func(hashPassword, password string) error {
				return nil
			},
			HashFunc: func(password string) (string, error) {
				return "$2a$10$newhashedpassword", nil
			},
		}

		service := services.NewUserService(userRepo, nil, nil, nil, hasher, nil, nil, "")
		err := service.UpdatePassword(context.Background(), user.ID, input)

		assert.NoError(t, err)
	})

	t.Run("Error - Wrong Current Password", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
		}
		hasher := &mocks.MockHasher{
			CheckPasswordFunc: func(hashPassword, password string) error {
				return errors.New(
					"crypto/bcrypt: hashedPassword is not the hash of the" +
						" given password")
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, hasher, nil, mockLogger, "")
		err := service.UpdatePassword(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrCurrentPasswordMismatch)
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		err := service.UpdatePassword(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})
}

func TestRequestEmailUpdate(t *testing.T) {
	user := testmodels.NewLoginUser()
	newEmail := "new@example.com"

	input := dtos.RequestEmailUpdateInput{
		NewEmail:        newEmail,
		ConfirmNewEmail: newEmail,
	}

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			GetUserByEmailFunc: func(ctx context.Context,
				email string) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		var deletedUserID uuid.UUID
		var createdReq *models.EmailUpdateRequest
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			DeleteRequestsByUserIDFunc: func(ctx context.Context,
				userID uuid.UUID) error {
				deletedUserID = userID
				return nil
			},
			CreateRequestFunc: func(ctx context.Context,
				req *models.EmailUpdateRequest) error {
				createdReq = req
				return nil
			},
		}

		var enqueuedTaskType string
		createOrder, enqueueOrder := 0, 0
		taskEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueuedTaskType = task.Type()
				enqueueOrder = createOrder + 1
				return &asynq.TaskInfo{ID: "task-123"}, nil
			},
		}
		emailUpdateRepo.CreateRequestFunc = func(ctx context.Context,
			req *models.EmailUpdateRequest) error {
			createdReq = req
			createOrder = enqueueOrder + 1
			return nil
		}

		service := services.NewUserService(userRepo, nil, emailUpdateRepo, nil, nil, taskEnqueuer, nil, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID, input)

		assert.NoError(t, err)
		assert.Equal(t, user.ID, deletedUserID)
		assert.NotNil(t, createdReq)
		assert.Equal(t, user.ID, createdReq.UserID)
		assert.Equal(t, user.Email, createdReq.OldEmail)
		assert.Equal(t, newEmail, createdReq.NewEmail)
		assert.NotEmpty(t, createdReq.Token)
		assert.Less(t, enqueueOrder, createOrder,
			"task must be enqueued before the request is created")
		assert.WithinDuration(t, time.Now().Add(15*time.Minute),
			createdReq.ExpiresAt, time.Second)
		assert.Equal(t, tasks.TaskTypeEmailUpdateConfirmation, enqueuedTaskType)
	})

	t.Run("Error - Create Request Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			GetUserByEmailFunc: func(ctx context.Context,
				email string) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			CreateRequestFunc: func(ctx context.Context,
				req *models.EmailUpdateRequest) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		taskQueue := &mocks.MockTaskQueue{}

		service := services.NewUserService(userRepo, nil, emailUpdateRepo, nil, nil, taskQueue, mockLogger, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, taskQueue.DeleteCalled)
		assert.Equal(t, tasks.QueueEmail, taskQueue.DeleteQueue)
		assert.Equal(t, "mock-task-id", taskQueue.DeleteWith)
	})

	t.Run("Error - Enqueue Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			GetUserByEmailFunc: func(ctx context.Context,
				email string) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			CreateRequestFunc: func(ctx context.Context,
				req *models.EmailUpdateRequest) error {
				return nil
			},
		}
		taskEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, emailUpdateRepo, nil, nil, taskEnqueuer, mockLogger, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
		assert.False(t, taskEnqueuer.DeleteCalled,
			"nothing to roll back when the enqueue itself failed")
	})

	t.Run("Error - Duplicate Task", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			GetUserByEmailFunc: func(ctx context.Context,
				email string) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			CreateRequestFunc: func(ctx context.Context,
				req *models.EmailUpdateRequest) error {
				return nil
			},
		}
		taskEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, asynq.ErrDuplicateTask
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, emailUpdateRepo, nil, nil, taskEnqueuer, mockLogger, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrDuplicateTask)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, _ := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("Error - Email Same", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
		}

		sameEmailInput := dtos.RequestEmailUpdateInput{
			NewEmail:        user.Email,
			ConfirmNewEmail: user.Email,
		}

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, nil, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID,
			sameEmailInput)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrEmailSame)
	})

	t.Run("Error - Email Already Exists", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			GetUserByEmailFunc: func(ctx context.Context,
				email string) (*models.User, error) {
				return &models.User{ID: uuid.New()}, nil
			},
		}

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, nil, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrConflictEmail)
	})

	t.Run("Error - Get User By Email Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			GetUserByEmailFunc: func(ctx context.Context,
				email string) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, nil, nil, nil, nil, mockLogger, "")
		err := service.RequestEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestConfirmEmailUpdate(t *testing.T) {
	user := testmodels.NewLoginUser()
	reqID := uuid.New()
	token := "valid-token"
	newEmail := "new@example.com"

	input := dtos.ConfirmEmailUpdateInput{Token: token}
	request := models.EmailUpdateRequest{
		ID:        reqID,
		UserID:    user.ID,
		OldEmail:  user.Email,
		NewEmail:  newEmail,
		Token:     token,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, u *models.User) error {
				return nil
			},
		}
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			GetByTokenFunc: func(ctx context.Context,
				t string) (*models.EmailUpdateRequest, error) {
				return &request, nil
			},
		}

		service := services.NewUserService(userRepo, nil, emailUpdateRepo, nil, nil, nil, nil, "")
		err := service.ConfirmEmailUpdate(context.Background(), user.ID, input)

		assert.NoError(t, err)
	})

	t.Run("Error - Invalid Token", func(t *testing.T) {
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			GetByTokenFunc: func(ctx context.Context,
				t string) (*models.EmailUpdateRequest, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		service := services.NewUserService(nil, nil, emailUpdateRepo, nil, nil, nil, nil, "")
		err := service.ConfirmEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInvalidEmailUpdateToken)
	})

	t.Run("Error - Token User Mismatch", func(t *testing.T) {
		otherRequest := request
		otherRequest.UserID = uuid.New()

		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			GetByTokenFunc: func(ctx context.Context,
				t string) (*models.EmailUpdateRequest, error) {
				return &otherRequest, nil
			},
		}

		service := services.NewUserService(nil, nil, emailUpdateRepo, nil, nil, nil, nil, "")
		err := service.ConfirmEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInvalidEmailUpdateToken)
	})

	t.Run("Error - Expired Token", func(t *testing.T) {
		expiredRequest := request
		expiredRequest.ExpiresAt = time.Now().Add(-15 * time.Minute)

		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			GetByTokenFunc: func(ctx context.Context,
				t string) (*models.EmailUpdateRequest, error) {
				return &expiredRequest, nil
			},
		}

		service := services.NewUserService(nil, nil, emailUpdateRepo, nil, nil, nil, nil, "")
		err := service.ConfirmEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrExpiredEmailUpdateToken)
	})

	t.Run("Error - Get User Internal", func(t *testing.T) {
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			GetByTokenFunc: func(ctx context.Context,
				t string) (*models.EmailUpdateRequest, error) {
				return &request, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, emailUpdateRepo, nil, nil, nil, mockLogger, "")
		err := service.ConfirmEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Update User Internal", func(t *testing.T) {
		emailUpdateRepo := &mocks.MockEmailUpdateRepository{
			GetByTokenFunc: func(ctx context.Context,
				t string) (*models.EmailUpdateRequest, error) {
				return &request, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context,
				ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, u *models.User) error {
				return errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewUserService(userRepo, nil, emailUpdateRepo, nil, nil, nil, mockLogger, "")
		err := service.ConfirmEmailUpdate(context.Background(), user.ID, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestEmailUpdateRequestIsExpired(t *testing.T) {
	t.Run("Expired", func(t *testing.T) {
		req := models.EmailUpdateRequest{
			ExpiresAt: time.Now().Add(-1 * time.Minute),
		}

		assert.True(t, req.IsExpired())
	})

	t.Run("Not Expired", func(t *testing.T) {
		req := models.EmailUpdateRequest{
			ExpiresAt: time.Now().Add(1 * time.Minute),
		}

		assert.False(t, req.IsExpired())
	})
}
