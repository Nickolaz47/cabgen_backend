package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func TestRegister(t *testing.T) {
	ctx := context.Background()
	input := testmodels.NewRegisterUser("", "")
	lang := "en"

	validCountry := testmodels.NewCountry("", nil)

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			CreateUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &validCountry, nil
			},
		}

		hasher := &mocks.MockHasher{}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAuthService(userRepo, countryRepo, nil, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, enqueuer, mockLogger)

		result, err := svc.Register(ctx, input, lang)

		expected := models.User{
			ID:              result.ID,
			Name:            input.Name,
			Username:        input.Username,
			Email:           input.Email,
			Password:        result.Password,
			CountryID:       validCountry.ID,
			Country:         validCountry,
			Language:        "en",
			UserRole:        models.Collaborator,
			IsPartOfNetwork: false,
			Interest:        input.Interest,
			Role:            input.Role,
			Institution:     input.Institution,
			CreatedBy:       input.Username,
		}

		assert.NoError(t, err)
		assert.Equal(t, &expected, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - Part of Network", func(t *testing.T) {
		isPartOfNetwork := true
		input := testmodels.NewRegisterUser("", "")
		input.IsPartOfNetwork = &isPartOfNetwork

		var createdUser *models.User
		userRepo := &mocks.MockUserRepository{
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			CreateUserFunc: func(ctx context.Context, user *models.User) error {
				createdUser = user
				return nil
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &validCountry, nil
			},
		}

		hasher := &mocks.MockHasher{}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, _ := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAuthService(userRepo, countryRepo, nil, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, enqueuer, mockLogger)

		_, err := svc.Register(ctx, input, lang)

		assert.NoError(t, err)
		assert.NotNil(t, createdUser)
		assert.True(t, createdUser.IsPartOfNetwork)
	})

	t.Run("Error - Email already exists", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByEmailFunc: func(ctx context.Context, email *string, _ uuid.UUID) (*models.User, error) {
				return &models.User{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, input, lang)

		assert.Equal(t, apperrors.ErrConflictEmail, err)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - ExistsByEmail Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByEmailFunc: func(ctx context.Context, email *string, _ uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, input, lang)

		assert.Equal(t, apperrors.ErrInternal, err)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Username already exists", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByEmailFunc: func(ctx context.Context, email *string, _ uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, _ uuid.UUID) (*models.User, error) {
				return &models.User{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, input, lang)

		assert.Equal(t, apperrors.ErrConflictUsername, err)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - ExistsByUsername Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByEmailFunc: func(ctx context.Context, email *string, _ uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, _ uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, input, lang)

		assert.Equal(t, apperrors.ErrInternal, err)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Email Mismatch", func(t *testing.T) {
		badInput := input
		badInput.ConfirmEmail = "wrong@mail.com"

		userRepo := &mocks.MockUserRepository{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, badInput, lang)

		assert.Equal(t, apperrors.ErrEmailMismatch, err)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Password Mismatch", func(t *testing.T) {
		badInput := input
		badInput.ConfirmPassword = "wrong"

		userRepo := &mocks.MockUserRepository{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)
		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, badInput, lang)

		assert.Equal(t, apperrors.ErrPasswordMismatch, err)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Hash Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context, username string) (*models.User, error) {
				return &models.User{}, nil
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &models.Country{}, nil
			},
		}

		hasher := &mocks.MockHasher{
			HashFunc: func(password string) (string, error) {
				return "", bcrypt.ErrHashTooShort
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		svc := services.NewAuthService(userRepo, countryRepo, nil, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Invalid Country Code", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, countryRepo, nil, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, input, lang)

		assert.Equal(t, apperrors.ErrInvalidCountryCode, err)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetCountryByCode Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return nil, errors.New("database error")
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, countryRepo, nil, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, err := svc.Register(ctx, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			CreateUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &validCountry, nil
			},
		}

		hasher := &mocks.MockHasher{}
		enqueuer := &mocks.MockTaskQueue{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, countryRepo, nil, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, enqueuer, mockLogger)
		_, err := svc.Register(ctx, input, lang)

		assert.Equal(t, apperrors.ErrInternal, err)
		assert.True(t, enqueuer.DeleteCalled)
		assert.Equal(t, tasks.QueueEmail, enqueuer.DeleteQueue)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Enqueue Soft Fail", func(t *testing.T) {
		created := false
		userRepo := &mocks.MockUserRepository{
			ExistsByEmailFunc: func(ctx context.Context, email *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string,
				ID uuid.UUID) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
			CreateUserFunc: func(ctx context.Context, user *models.User) error {
				created = true
				return nil
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (
				*models.Country, error) {
				return &validCountry, nil
			},
		}

		hasher := &mocks.MockHasher{}

		failingEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task,
				opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis timeout")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, countryRepo, nil, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, failingEnqueuer, mockLogger)

		result, err := svc.Register(ctx, input, lang)

		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.False(t, created, "user must not be created when enqueue fails")
		assert.False(t, failingEnqueuer.DeleteCalled)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	mockUser := testmodels.NewLoginUser()

	input := dtos.LoginInput{
		Username: mockUser.Username,
		Password: "12345678",
	}

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context,
				username string) (*models.User, error) {
				return &mockUser, nil
			},
		}

		hasher := &mocks.MockHasher{}
		provider := &mocks.MockTokenProvider{}

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, nil)
		result, _, err := svc.Login(ctx, input)

		assert.NoError(t, err)
		assert.NotEmpty(t, result)
	})

	t.Run("Error - Username Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context,
				username string) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		hasher := &mocks.MockHasher{}
		provider := &mocks.MockTokenProvider{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Login(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetUserByUsername Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context,
				username string) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		hasher := &mocks.MockHasher{}
		provider := &mocks.MockTokenProvider{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Login(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Disabled User", func(t *testing.T) {
		disabledUser := mockUser
		disabledUser.IsActive = false
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context,
				username string) (*models.User, error) {
				return &disabledUser, nil
			},
		}

		hasher := &mocks.MockHasher{}
		provider := &mocks.MockTokenProvider{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Login(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrDisabledUser)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Wrong Password", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context,
				username string) (*models.User, error) {
				return &mockUser, nil
			},
		}

		hasher := &mocks.MockHasher{
			CheckPasswordFunc: func(hashPassword, password string) error {
				return bcrypt.ErrMismatchedHashAndPassword
			},
		}
		provider := &mocks.MockTokenProvider{}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Login(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())

		var loggedIdentity string
		for _, entry := range logs.All() {
			for _, field := range entry.Context {
				if field.Key == "auth_identity" {
					loggedIdentity = field.String
				}
			}
		}
		assert.Equal(t, input.Username, loggedIdentity)
	})

	t.Run("Error - CheckPassword Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context,
				username string) (*models.User, error) {
				return &mockUser, nil
			},
		}

		hasher := &mocks.MockHasher{
			CheckPasswordFunc: func(hashPassword, password string) error {
				return bcrypt.ErrPasswordTooLong
			},
		}
		provider := &mocks.MockTokenProvider{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Login(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Generate Access Token", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context, username string) (
				*models.User, error) {
				return &mockUser, nil
			},
		}

		hasher := &mocks.MockHasher{}
		provider := &mocks.MockTokenProvider{
			GenerateTokenFunc: func(user models.UserToken, secret []byte,
				expiresIn time.Duration) (string, error) {
				return "", jwt.ErrInvalidKey
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Login(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Generate Refresh Token", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context,
				username string) (*models.User, error) {
				return &mockUser, nil
			},
		}

		hasher := &mocks.MockHasher{}
		calls := 0
		provider := &mocks.MockTokenProvider{
			GenerateTokenFunc: func(user models.UserToken, secret []byte,
				expiresIn time.Duration) (string, error) {
				calls++
				if calls == 1 {
					return "", nil
				}
				return "", jwt.ErrInvalidKey
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, nil, hasher, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Login(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestRefresh(t *testing.T) {
	ctx := context.Background()
	userToken := testmodels.NewUserToken(
		uuid.New(), "nikol47", models.Collaborator,
	)
	tokenStr := "requestToken"

	t.Run("Success", func(t *testing.T) {
		provider := &mocks.MockTokenProvider{
			ValidateTokenFunc: func(tokenStr string, secret []byte) (
				*models.UserToken, error) {
				return &userToken, nil
			},
			GenerateTokenFunc: func(user models.UserToken, secret []byte,
				expiresIn time.Duration) (string, error) {
				return "refreshedToken", nil
			},
		}

		svc := services.NewAuthService(nil, nil, nil, nil, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, nil)
		result, _, err := svc.Refresh(ctx, tokenStr)

		assert.NoError(t, err)
		assert.NotEmpty(t, result)
	})

	t.Run("Error - ValidateToken Unauthorized", func(t *testing.T) {
		provider := &mocks.MockTokenProvider{
			ValidateTokenFunc: func(tokenStr string, secret []byte) (
				*models.UserToken, error) {
				return nil, errors.New("invalid token")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(nil, nil, nil, nil, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Refresh(ctx, tokenStr)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrUnauthorized)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GenerateToken Internal", func(t *testing.T) {
		provider := &mocks.MockTokenProvider{
			ValidateTokenFunc: func(tokenStr string, secret []byte) (
				*models.UserToken, error) {
				return &userToken, nil
			},
			GenerateTokenFunc: func(user models.UserToken, secret []byte,
				expiresIn time.Duration) (string, error) {
				return "", jwt.ErrInvalidKey
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(nil, nil, nil, nil, provider, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		result, _, err := svc.Refresh(ctx, tokenStr)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestForgotPassword(t *testing.T) {
	ctx := context.Background()
	input := dtos.ForgotPasswordInput{
		Email: "john@mail.com",
	}
	mockUser := models.User{
		Name:  "John Doe",
		Email: "john@mail.com",
	}

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				assert.Equal(t, input.Email, email)
				return &mockUser, nil
			},
		}
		resetRepo := &mocks.MockPasswordResetRepository{
			DeleteTokensByEmailFunc: func(ctx context.Context, email string) error {
				assert.Equal(t, mockUser.Email, email)
				return nil
			},
			CreateTokenFunc: func(ctx context.Context, reset *models.PasswordReset) error {
				assert.Equal(t, mockUser.Email, reset.Email)
				assert.NotEmpty(t, reset.Token)
				return nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				assert.Equal(t, tasks.TaskTypePasswordResetEmail, task.Type())
				return &asynq.TaskInfo{ID: "task-123"}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, enqueuer, mockLogger)
		err := svc.ForgotPassword(ctx, input)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ForgotPassword(ctx, input)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetUserByEmail Internal", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, nil, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ForgotPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Success - DeleteTokensByEmail Warning", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &mockUser, nil
			},
		}
		resetRepo := &mocks.MockPasswordResetRepository{
			DeleteTokensByEmailFunc: func(ctx context.Context, email string) error {
				return errors.New("delete error")
			},
			CreateTokenFunc: func(ctx context.Context, reset *models.PasswordReset) error {
				return nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return &asynq.TaskInfo{ID: "task-123"}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, enqueuer, mockLogger)
		err := svc.ForgotPassword(ctx, input)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - CreateToken Internal rolls back task", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &mockUser, nil
			},
		}
		resetRepo := &mocks.MockPasswordResetRepository{
			DeleteTokensByEmailFunc: func(ctx context.Context, email string) error {
				return nil
			},
			CreateTokenFunc: func(ctx context.Context, reset *models.PasswordReset) error {
				return errors.New("database error")
			},
		}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return &asynq.TaskInfo{ID: "task-123"}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, enqueuer, mockLogger)
		err := svc.ForgotPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.True(t, enqueuer.DeleteCalled)
		assert.Equal(t, "task-123", enqueuer.DeleteWith)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Enqueue Soft Fail", func(t *testing.T) {
		tokenCreated := false
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &mockUser, nil
			},
		}
		resetRepo := &mocks.MockPasswordResetRepository{
			DeleteTokensByEmailFunc: func(ctx context.Context, email string) error {
				return nil
			},
			CreateTokenFunc: func(ctx context.Context, reset *models.PasswordReset) error {
				tokenCreated = true
				return nil
			},
		}
		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, enqueuer, mockLogger)
		err := svc.ForgotPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.False(t, tokenCreated,
			"token must not be created when enqueue fails")
		assert.False(t, enqueuer.DeleteCalled)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestResetPassword(t *testing.T) {
	ctx := context.Background()
	input := dtos.ResetPasswordInput{
		Token:       "validtoken123",
		NewPassword: "newsecurepass",
	}
	mockReset := models.PasswordReset{
		Email:     "john@mail.com",
		Token:     "validtoken123",
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}
	mockUser := models.User{
		Name:  "John Doe",
		Email: "john@mail.com",
	}

	t.Run("Success", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				assert.Equal(t, input.Token, token)
				return &mockReset, nil
			},
			DeleteTokensByEmailFunc: func(ctx context.Context, email string) error {
				assert.Equal(t, mockReset.Email, email)
				return nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				assert.Equal(t, mockReset.Email, email)
				return &mockUser, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				assert.Equal(t, mockUser.Email, user.Email)
				return nil
			},
		}
		hasher := &mocks.MockHasher{
			HashFunc: func(password string) (string, error) {
				assert.Equal(t, input.NewPassword, password)
				return "hashedpassword", nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.NoError(t, err)
		assert.Equal(t, 0, logs.Len())
	})

	t.Run("Error - Token Not Found", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAuthService(nil, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInvalidToken)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetByToken Internal", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(nil, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Token Expired", func(t *testing.T) {
		expiredReset := mockReset
		expiredReset.ExpiresAt = time.Now().Add(-15 * time.Minute)

		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				return &expiredReset, nil
			},
			DeleteTokensByEmailFunc: func(ctx context.Context, email string) error {
				return nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(nil, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrExpiredToken)
		assert.Equal(t, 0, logs.Len())
	})

	t.Run("Error - GetUserByEmail Not Found", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				return &mockReset, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.WarnLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - GetUserByEmail Internal", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				return &mockReset, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, nil, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Hasher Failure", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				return &mockReset, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &mockUser, nil
			},
		}
		hasher := &mocks.MockHasher{
			HashFunc: func(password string) (string, error) {
				return "", errors.New("hasher failed")
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - UpdateUser Failure", func(t *testing.T) {
		resetRepo := &mocks.MockPasswordResetRepository{
			GetByTokenFunc: func(ctx context.Context, token string) (*models.PasswordReset, error) {
				return &mockReset, nil
			},
		}
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &mockUser, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}
		hasher := &mocks.MockHasher{
			HashFunc: func(password string) (string, error) {
				return "hashedpassword", nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		svc := services.NewAuthService(userRepo, nil, resetRepo, hasher, nil, auth.Config{AccessKey: []byte("access"), RefreshKey: []byte("refresh")}, nil, mockLogger)
		err := svc.ResetPassword(ctx, input)

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}
