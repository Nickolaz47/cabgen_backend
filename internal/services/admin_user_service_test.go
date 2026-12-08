package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminUserFind(t *testing.T) {
	user := testmodels.NewAdminLoginUser()
	lang := "en"

	userResponse := user.ToAdminResponse(lang)

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter models.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				assert.Equal(t, services.ListPageLimit, limit)
				assert.Equal(t, 50, offset)
				return []models.User{user}, 250, nil
			},
		}

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, nil, "")
		result, pages, err := service.Find(
			context.Background(), models.AdminUserFilter{}, 50, lang)

		expected := []models.AdminUserResponse{userResponse}

		assert.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.Equal(t, 3, pages)
	})

	t.Run("Error", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter models.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return nil, 0, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, _, err := service.Find(context.Background(), models.AdminUserFilter{}, 0, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAdminUserFindAllUsernames(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter models.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				assert.Equal(t, 0, limit)
				assert.Equal(t, 0, offset)
				return []models.User{
					{Username: "alice"},
					{Username: "nick"},
				}, 2, nil
			},
		}

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil,
			nil, "")
		result, err := service.FindAllUsernames(context.Background())

		assert.NoError(t, err)
		assert.Equal(t, []string{"alice", "nick"}, result)
	})

	t.Run("Error", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUsersFunc: func(ctx context.Context, filter models.AdminUserFilter, limit, offset int) ([]models.User, int64, error) {
				return nil, 0, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil,
			mockLogger, "")
		result, err := service.FindAllUsernames(context.Background())

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Nil(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAdminUserFindByID(t *testing.T) {
	user := testmodels.NewAdminLoginUser()
	lang := "en"

	userResponse := user.ToAdminResponse(lang)

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
		}

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, nil, "")
		result, err := service.FindByID(context.Background(), user.ID, lang)

		assert.NoError(t, err)
		assert.Equal(t, &userResponse, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByID(context.Background(), uuid.New(), lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByID(context.Background(), uuid.New(), lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAdminUserFindByUsername(t *testing.T) {
	user := testmodels.NewAdminLoginUser()
	lang := "en"

	userResponse := user.ToAdminResponse(lang)

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context, username string) (*models.User, error) {
				return &user, nil
			},
		}

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, nil, "")
		result, err := service.FindByUsername(context.Background(), user.Username, lang)

		assert.NoError(t, err)
		assert.Equal(t, &userResponse, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context, username string) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByUsername(context.Background(), "invalid", lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByUsernameFunc: func(ctx context.Context, username string) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByUsername(context.Background(), "invalid", lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAdminUserFindByEmail(t *testing.T) {
	user := testmodels.NewAdminLoginUser()
	lang := "en"

	userResponse := user.ToAdminResponse(lang)

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &user, nil
			},
		}

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, nil, "")
		result, err := service.FindByEmail(context.Background(), user.Email, lang)

		assert.NoError(t, err)
		assert.Equal(t, &userResponse, result)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByEmail(context.Background(), "invalid@mail.com", lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.FindByEmail(context.Background(), "invalid@mail.com", lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAdminUserCreate(t *testing.T) {
	lang := "en"
	adminName := "Roberto"

	isPartOfNetwork := false

	input := models.AdminUserCreateInput{
		Name:            "Admin",
		Username:        "admin",
		Email:           "admin@mail.com",
		Password:        "123456",
		CountryCode:     "BRA",
		IsPartOfNetwork: &isPartOfNetwork,
	}

	country := testmodels.NewCountry("BRA", map[string]string{"en": "Brazil"})

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			CreateUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &country, nil
			},
		}

		hasher := &mocks.MockHasher{}

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, nil, "")
		result, err := service.Create(context.Background(), input, adminName, lang)
		result.ActivatedOn = nil

		expected := models.AdminUserResponse{
			Name:        input.Name,
			Username:    input.Username,
			Email:       input.Email,
			CountryCode: input.CountryCode,
			Country:     country.Names[lang],
			Language:    "en",
			ActivatedBy: &adminName,
			CreatedBy:   adminName,
		}

		assert.NoError(t, err)
		assert.Equal(t, &expected, result)
	})

	t.Run("Error - Conflict Username", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return &models.User{}, nil
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Create(context.Background(), input, adminName, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrConflictUsername)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Conflict Email", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return &models.User{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Create(context.Background(), input, adminName, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrConflictEmail)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return nil, repositories.ErrNotFound
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Create(context.Background(), input, adminName, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInvalidCountryCode)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return nil, errors.New("database error")
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Create(context.Background(), input, adminName, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Password hash failed", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &country, nil
			},
		}

		hasher := &mocks.MockHasher{
			HashFunc: func(password string) (string, error) {
				return "", bcrypt.ErrPasswordTooLong
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Create(context.Background(), input, adminName, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			CreateUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &country, nil
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Create(context.Background(), input, adminName, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAdminUserUpdate(t *testing.T) {
	lang := "en"
	userID := uuid.New()

	existingUser := testmodels.NewAdminLoginUser()
	existingUser.ID = userID

	newUsername := "admin2"
	newEmail := "admin2@mail.com"
	newPassword := "newpassword"
	countryCode := "BRA"

	input := models.AdminUserUpdateInput{
		Username:    &newUsername,
		Email:       &newEmail,
		Password:    &newPassword,
		CountryCode: &countryCode,
	}

	country := testmodels.NewCountry("BRA", map[string]string{"en": "Brazil"})

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &country, nil
			},
		}

		hasher := &mocks.MockHasher{}

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, nil, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("Error - User Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Get User Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Conflict Username", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return &models.User{}, nil
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrConflictUsername)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Conflict Email", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return &models.User{}, nil
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrConflictEmail)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Duplicate Username Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Duplicate Email Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return nil, repositories.ErrNotFound
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInvalidCountryCode)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Country Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return nil, errors.New("database error")
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Password hash failed", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &country, nil
			},
		}

		hasher := &mocks.MockHasher{
			HashFunc: func(password string) (string, error) {
				return "", bcrypt.ErrPasswordTooLong
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Empty(t, result)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Update Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &existingUser, nil
			},
			ExistsByUsernameFunc: func(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			ExistsByEmailFunc: func(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		countryRepo := &mocks.MockCountryRepository{
			GetCountryByCodeFunc: func(ctx context.Context, code string) (*models.Country, error) {
				return &country, nil
			},
		}

		hasher := &mocks.MockHasher{}
		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, countryRepo, nil, hasher, nil, mockLogger, "")
		result, err := service.Update(context.Background(), userID, input, lang)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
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

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, nil, "")
		input := models.AdminUserUpdateInput{Language: &language}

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

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, nil, "")
		input := models.AdminUserUpdateInput{Language: &unknownLanguage}

		_, err := service.Update(context.Background(), userID, input, lang)

		assert.NoError(t, err)
		assert.Equal(t, "en", existingUser.Language)
	})
}

func TestAdminActivateUser(t *testing.T) {
	user := testmodels.NewLoginUser()
	adminName := "admin"

	t.Run("Success", func(t *testing.T) {
		updateOrder, enqueueOrder := 0, 0
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				updateOrder = enqueueOrder + 1
				return nil
			},
		}

		user.IsActive = false
		user.ActivatedBy = nil
		user.ActivatedOn = nil

		enqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				enqueueOrder = updateOrder + 1
				return &asynq.TaskInfo{ID: "task-123"}, nil
			},
		}
		mockLogger, logs := testutils.NewMockLogger(zap.InfoLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, enqueuer, mockLogger, "")
		err := service.ActivateUser(context.Background(), user.ID, adminName)

		assert.NoError(t, err)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, enqueuer.EnqueueCalled)
		assert.Less(t, enqueueOrder, updateOrder,
			"task must be enqueued before the user is updated")
	})

	t.Run("Error - Enqueue Fail", func(t *testing.T) {
		updated := false
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				updated = true
				return nil
			},
		}

		user.IsActive = false
		user.ActivatedBy = nil
		user.ActivatedOn = nil

		failingEnqueuer := &mocks.MockTaskQueue{
			EnqueueContextFunc: func(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
				return nil, errors.New("redis dispatch error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)
		service := services.NewAdminUserService(userRepo, nil, nil, nil, failingEnqueuer, mockLogger, "")
		err := service.ActivateUser(context.Background(), user.ID, adminName)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.False(t, updated, "user must not be activated when enqueue fails")
		assert.False(t, failingEnqueuer.DeleteCalled)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		err := service.ActivateUser(context.Background(), user.ID, adminName)

		assert.Error(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		user.IsActive = false
		user.ActivatedBy = nil
		user.ActivatedOn = nil

		taskQueue := &mocks.MockTaskQueue{}
		service := services.NewAdminUserService(userRepo, nil, nil, nil, taskQueue, mockLogger, "")
		err := service.ActivateUser(context.Background(), user.ID, adminName)

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Equal(t, 1, logs.Len())
		assert.True(t, taskQueue.DeleteCalled)
		assert.Equal(t, tasks.QueueEmail, taskQueue.DeleteQueue)
		assert.Equal(t, "mock-task-id", taskQueue.DeleteWith)
	})
}

func TestAdminDeactivateUser(t *testing.T) {
	user := testmodels.NewLoginUser()

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		user.IsActive = true
		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, nil, "")
		err := service.DeactivateUser(context.Background(), user.ID)

		assert.NoError(t, err)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		err := service.DeactivateUser(context.Background(), user.ID)

		assert.Error(t, err)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			UpdateUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		user.IsActive = true
		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		err := service.DeactivateUser(context.Background(), user.ID)

		assert.Error(t, err)
		assert.Equal(t, 1, logs.Len())
	})
}

func TestAdminUserDelete(t *testing.T) {
	user := testmodels.NewAdminLoginUser()

	t.Run("Success - Unassigns Tickets", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			DeleteUserFunc: func(ctx context.Context, user *models.User) error {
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

		service := services.NewAdminUserService(userRepo, nil, ticketRepo, nil, nil, nil, t.TempDir())
		err := service.Delete(context.Background(), user.ID)

		assert.NoError(t, err)
		assert.Equal(t, user.ID, unassignedID)
	})

	t.Run("Success", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			DeleteUserFunc: func(ctx context.Context, user *models.User) error {
				return nil
			},
		}

		service := services.NewAdminUserService(userRepo, nil, &mocks.MockTicketRepository{}, nil, nil, nil, t.TempDir())
		err := service.Delete(context.Background(), user.ID)

		assert.NoError(t, err)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return nil, repositories.ErrNotFound
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, nil, nil, nil, mockLogger, "")
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrNotFound)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
			DeleteUserFunc: func(ctx context.Context, user *models.User) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, &mocks.MockTicketRepository{}, nil, nil, mockLogger, "")
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})

	t.Run("Error - Ticket Unassign Fails", func(t *testing.T) {
		userRepo := &mocks.MockUserRepository{
			GetUserByIDFunc: func(ctx context.Context, ID uuid.UUID) (*models.User, error) {
				return &user, nil
			},
		}

		ticketRepo := &mocks.MockTicketRepository{
			UnassignTicketsByAdminIDFunc: func(ctx context.Context, adminID uuid.UUID) error {
				return errors.New("database error")
			},
		}

		mockLogger, logs := testutils.NewMockLogger(zap.ErrorLevel)

		service := services.NewAdminUserService(userRepo, nil, ticketRepo, nil, nil, mockLogger, "")
		err := service.Delete(context.Background(), uuid.New())

		assert.Error(t, err)
		assert.ErrorIs(t, err, services.ErrInternal)
		assert.Equal(t, 1, logs.Len())
	})
}
