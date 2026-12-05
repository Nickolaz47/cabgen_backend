package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const usersMigrationsDir = "../migrations"

func newUserTestDB(t *testing.T) db.Database {
	t.Helper()

	database, cleanup, err := testutils.NewMockPostgresDB(
		context.Background(), usersMigrationsDir)
	if err != nil {
		t.Fatalf("failed to start test database: %v", err)
	}
	t.Cleanup(cleanup)

	return database
}

func seedUser(t *testing.T, database db.Database, u models.User) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		`INSERT INTO users (
			id, name, username, email, password, country_id, is_active,
			is_part_of_network, user_role, language, interest, role,
			institution, created_by, activated_by, activated_on
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12,
			$13, $14, $15, $16
		)`,
		u.ID, u.Name, u.Username, u.Email, u.Password, int64(u.CountryID),
		u.IsActive, u.IsPartOfNetwork, string(u.UserRole), u.Language,
		u.Interest, u.Role, u.Institution, u.CreatedBy, u.ActivatedBy,
		u.ActivatedOn)
	if err != nil {
		t.Fatalf("failed to seed user: %v", err)
	}
}

func dropUsersTable(t *testing.T, database db.Database) {
	t.Helper()

	_, err := database.SQLDB().ExecContext(context.Background(),
		"DROP TABLE IF EXISTS users CASCADE")
	if err != nil {
		t.Fatalf("failed to drop users table: %v", err)
	}
}

func stripUserTimestamps(users ...*models.User) {
	for _, u := range users {
		u.CreatedAt = time.Time{}
		u.UpdatedAt = time.Time{}
	}
}

func TestNewUserRepo(t *testing.T) {
	database := newUserTestDB(t)
	userRepo := repositories.NewUserRepo(database)

	assert.NotEmpty(t, userRepo)
}

func TestGetAllUsers(t *testing.T) {
	ctx := context.Background()
	filter := models.AdminUserFilter{}

	setupUsers := func(t *testing.T) (db.Database, repositories.UserRepository,
		models.User, models.User) {
		t.Helper()
		database := newUserTestDB(t)

		mockCountry := testmodels.NewCountry("", nil)
		mockCountry.ID = seedCountry(t, database, mockCountry.Code,
			mockCountry.Names)

		mockUser := testmodels.NewLoginUser()
		mockUser.CountryID = mockCountry.ID
		mockUser.Country = mockCountry
		seedUser(t, database, mockUser)

		mockUser2 := testmodels.NewAdminLoginUser()
		mockUser2.ID = uuid.New()
		mockUser2.CountryID = mockCountry.ID
		mockUser2.Country = mockCountry
		seedUser(t, database, mockUser2)

		return database, repositories.NewUserRepo(database), mockUser, mockUser2
	}

	t.Run("Success", func(t *testing.T) {
		_, userRepo, mockUser, mockUser2 := setupUsers(t)

		users, total, err := userRepo.GetUsers(ctx, filter, 0, 0)

		for i := range users {
			stripUserTimestamps(&users[i])
		}
		stripUserTimestamps(&mockUser, &mockUser2)

		expected := []models.User{mockUser2, mockUser}

		assert.NoError(t, err)
		assert.Zero(t, total)
		assert.Equal(t, expected, users)
	})

	t.Run("Success - Pagination", func(t *testing.T) {
		_, userRepo, mockUser, _ := setupUsers(t)

		users, total, err := userRepo.GetUsers(ctx, filter, 1, 1)

		assert.NoError(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, users, 1)
		assert.Equal(t, mockUser.Username, users[0].Username)
	})

	t.Run("Success - Filter by Input", func(t *testing.T) {
		_, userRepo, mockUser, _ := setupUsers(t)

		users, _, err := userRepo.GetUsers(ctx,
			models.AdminUserFilter{Input: "nick"}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, users, 1)
		assert.Equal(t, mockUser.Username, users[0].Username)
	})

	t.Run("Success - Filter by UserRole", func(t *testing.T) {
		_, userRepo, _, mockUser2 := setupUsers(t)

		users, _, err := userRepo.GetUsers(ctx,
			models.AdminUserFilter{UserRole: models.Admin}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, users, 1)
		assert.Equal(t, mockUser2.Username, users[0].Username)
	})

	t.Run("Success - Filter by Active true", func(t *testing.T) {
		database, userRepo, mockUser, _ := setupUsers(t)

		inactiveUser := testmodels.NewInactiveUser()
		inactiveUser.CountryID = mockUser.CountryID
		inactiveUser.Country = mockUser.Country
		seedUser(t, database, inactiveUser)

		active := true
		users, total, err := userRepo.GetUsers(ctx,
			models.AdminUserFilter{Active: &active}, 10, 0)

		assert.NoError(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, users, 2)
	})

	t.Run("Success - Filter by Active false", func(t *testing.T) {
		database, userRepo, mockUser, _ := setupUsers(t)

		inactiveUser := testmodels.NewInactiveUser()
		inactiveUser.CountryID = mockUser.CountryID
		inactiveUser.Country = mockUser.Country
		seedUser(t, database, inactiveUser)

		inactive := false
		users, total, err := userRepo.GetUsers(ctx,
			models.AdminUserFilter{Active: &inactive}, 10, 0)

		assert.NoError(t, err)
		assert.Equal(t, int64(1), total)
		assert.Len(t, users, 1)
		assert.Equal(t, inactiveUser.Username, users[0].Username)
	})

	t.Run("Success - Filter Input + UserRole combined", func(t *testing.T) {
		_, userRepo, _, mockUser2 := setupUsers(t)

		users, _, err := userRepo.GetUsers(ctx, models.AdminUserFilter{
			Input:    "admin",
			UserRole: models.Admin,
		}, 0, 0)

		assert.NoError(t, err)
		assert.Len(t, users, 1)
		assert.Equal(t, mockUser2.Username, users[0].Username)
	})

	t.Run("Success - Filter no match", func(t *testing.T) {
		_, userRepo, _, _ := setupUsers(t)

		users, total, err := userRepo.GetUsers(ctx,
			models.AdminUserFilter{Input: "nonexistent"}, 10, 0)

		assert.NoError(t, err)
		assert.Zero(t, total)
		assert.Empty(t, users)
	})

	t.Run("Error", func(t *testing.T) {
		database, userRepo, _, _ := setupUsers(t)
		dropUsersTable(t, database)

		users, _, err := userRepo.GetUsers(ctx, filter, 0, 0)

		assert.Empty(t, users)
		assert.Error(t, err)
	})
}

func TestGetUserByID(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	mockUser := testmodels.NewLoginUser()
	mockUser.CountryID = mockCountry.ID
	mockUser.Country = mockCountry
	seedUser(t, database, mockUser)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success", func(t *testing.T) {
		user, err := userRepo.GetUserByID(ctx, mockUser.ID)

		stripUserTimestamps(user, &mockUser)

		assert.NoError(t, err)
		assert.Equal(t, &mockUser, user)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		user, err := userRepo.GetUserByID(ctx, uuid.New())

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropUsersTable(t, database)

		user, err := userRepo.GetUserByID(ctx, mockUser.ID)

		assert.Nil(t, user)
		assert.Error(t, err)
	})
}

func TestGetUserByUsername(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	mockUser := testmodels.NewLoginUser()
	mockUser.CountryID = mockCountry.ID
	mockUser.Country = mockCountry
	seedUser(t, database, mockUser)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success", func(t *testing.T) {
		user, err := userRepo.GetUserByUsername(ctx, mockUser.Username)

		stripUserTimestamps(user, &mockUser)

		assert.NoError(t, err)
		assert.Equal(t, &mockUser, user)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		user, err := userRepo.GetUserByUsername(ctx, "unknown")

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropUsersTable(t, database)

		user, err := userRepo.GetUserByUsername(ctx, mockUser.Username)

		assert.Nil(t, user)
		assert.Error(t, err)
	})
}

func TestGetUserByEmail(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	mockUser := testmodels.NewLoginUser()
	mockUser.CountryID = mockCountry.ID
	mockUser.Country = mockCountry
	seedUser(t, database, mockUser)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success", func(t *testing.T) {
		user, err := userRepo.GetUserByEmail(ctx, mockUser.Email)

		stripUserTimestamps(user, &mockUser)

		assert.NoError(t, err)
		assert.Equal(t, &mockUser, user)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		user, err := userRepo.GetUserByEmail(ctx, "unknown@mail.com")

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropUsersTable(t, database)

		user, err := userRepo.GetUserByEmail(ctx, mockUser.Email)

		assert.Nil(t, user)
		assert.Error(t, err)
	})
}

func TestExistsByEmail(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	mockUser := testmodels.NewLoginUser()
	mockUser.CountryID = mockCountry.ID
	mockUser.Country = mockCountry
	seedUser(t, database, mockUser)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success - With ID", func(t *testing.T) {
		user, err := userRepo.ExistsByEmail(ctx, &mockUser.Email, uuid.New())

		stripUserTimestamps(user, &mockUser)

		assert.NoError(t, err)
		assert.Equal(t, &mockUser, user)
	})

	t.Run("Success - Without ID", func(t *testing.T) {
		user, err := userRepo.ExistsByEmail(ctx, &mockUser.Email, uuid.Nil)

		stripUserTimestamps(user, &mockUser)

		assert.NoError(t, err)
		assert.Equal(t, &mockUser, user)
	})

	t.Run("Success - Own ID excluded", func(t *testing.T) {
		user, err := userRepo.ExistsByEmail(ctx, &mockUser.Email, mockUser.ID)

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		email := "other@mail.com"
		user, err := userRepo.ExistsByEmail(ctx, &email, uuid.Nil)

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Empty input", func(t *testing.T) {
		user, err := userRepo.ExistsByEmail(ctx, nil, uuid.New())

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrInvalidValue)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropUsersTable(t, database)

		user, err := userRepo.ExistsByEmail(ctx, &mockUser.Email, uuid.New())

		assert.Nil(t, user)
		assert.Error(t, err)
		assert.NotErrorIs(t, err, repositories.ErrNotFound)
	})
}

func TestExistsByUsername(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	mockUser := testmodels.NewLoginUser()
	mockUser.CountryID = mockCountry.ID
	mockUser.Country = mockCountry
	seedUser(t, database, mockUser)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success - With ID", func(t *testing.T) {
		user, err := userRepo.ExistsByUsername(
			ctx, &mockUser.Username, uuid.New(),
		)

		stripUserTimestamps(user, &mockUser)

		assert.NoError(t, err)
		assert.Equal(t, &mockUser, user)
	})

	t.Run("Success - Without ID", func(t *testing.T) {
		user, err := userRepo.ExistsByUsername(
			ctx, &mockUser.Username, uuid.Nil,
		)

		stripUserTimestamps(user, &mockUser)

		assert.NoError(t, err)
		assert.Equal(t, &mockUser, user)
	})

	t.Run("Success - Own ID excluded", func(t *testing.T) {
		user, err := userRepo.ExistsByUsername(
			ctx, &mockUser.Username, mockUser.ID,
		)

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		username := "other"
		user, err := userRepo.ExistsByUsername(ctx, &username, uuid.Nil)

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Empty input", func(t *testing.T) {
		user, err := userRepo.ExistsByUsername(ctx, nil, uuid.New())

		assert.Nil(t, user)
		assert.ErrorIs(t, err, repositories.ErrInvalidValue)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropUsersTable(t, database)

		user, err := userRepo.ExistsByUsername(
			ctx, &mockUser.Username, uuid.New())

		assert.Nil(t, user)
		assert.Error(t, err)
		assert.NotErrorIs(t, err, repositories.ErrNotFound)
	})
}

func TestCreateUser(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success - Auto generated ID", func(t *testing.T) {
		mockUser := testmodels.NewLoginUser()
		mockUser.ID = uuid.Nil
		mockUser.CountryID = mockCountry.ID
		mockUser.Country = mockCountry

		err := userRepo.CreateUser(ctx, &mockUser)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, mockUser.ID,
			"ID should be generated by the database")

		result, err := userRepo.GetUserByID(ctx, mockUser.ID)
		assert.NoError(t, err)
		stripUserTimestamps(result, &mockUser)
		assert.Equal(t, &mockUser, result)
	})

	t.Run("Success - Preserves pre-generated ID", func(t *testing.T) {
		preID, err := uuid.NewV7()
		assert.NoError(t, err)

		mockUser := testmodels.NewInactiveUser()
		mockUser.ID = preID
		mockUser.CountryID = mockCountry.ID
		mockUser.Country = mockCountry

		err = userRepo.CreateUser(ctx, &mockUser)
		assert.NoError(t, err)
		assert.Equal(t, preID, mockUser.ID)

		result, err := userRepo.GetUserByID(ctx, preID)
		assert.NoError(t, err)
		stripUserTimestamps(result, &mockUser)
		assert.Equal(t, &mockUser, result)
	})

	t.Run("Error", func(t *testing.T) {
		dropUsersTable(t, database)

		err := userRepo.CreateUser(ctx, &models.User{})

		assert.Error(t, err)
	})
}

func TestUpdateUser(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	mockUser := testmodels.NewLoginUser()
	mockUser.CountryID = mockCountry.ID
	mockUser.Country = mockCountry
	seedUser(t, database, mockUser)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success", func(t *testing.T) {
		interest := "AMR"
		activatedBy := "admin"
		activatedOn := time.Now().UTC().Truncate(time.Microsecond)

		mockUser.Name = "Nicolas Updated"
		mockUser.Interest = &interest
		mockUser.ActivatedBy = &activatedBy
		mockUser.ActivatedOn = &activatedOn

		err := userRepo.UpdateUser(ctx, &mockUser)
		assert.NoError(t, err)

		result, err := userRepo.GetUserByID(ctx, mockUser.ID)
		assert.NoError(t, err)
		if result.ActivatedOn != nil {
			utc := result.ActivatedOn.UTC()
			result.ActivatedOn = &utc
		}
		stripUserTimestamps(result, &mockUser)
		assert.Equal(t, &mockUser, result)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		missingUser := models.User{
			ID:        uuid.New(),
			Name:      "Missing",
			Username:  "missing",
			Email:     "missing@mail.com",
			CountryID: mockCountry.ID,
			UserRole:  models.Collaborator,
			Language:  "en",
		}

		err := userRepo.UpdateUser(ctx, &missingUser)

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropUsersTable(t, database)

		err := userRepo.UpdateUser(ctx, &mockUser)

		assert.Error(t, err)
	})
}

func TestDeleteUser(t *testing.T) {
	ctx := context.Background()
	database := newUserTestDB(t)

	mockCountry := testmodels.NewCountry("", nil)
	mockCountry.ID = seedCountry(t, database, mockCountry.Code,
		mockCountry.Names)

	mockUser := testmodels.NewLoginUser()
	mockUser.CountryID = mockCountry.ID
	mockUser.Country = mockCountry
	seedUser(t, database, mockUser)

	userRepo := repositories.NewUserRepo(database)

	t.Run("Success", func(t *testing.T) {
		err := userRepo.DeleteUser(ctx, &mockUser)
		assert.NoError(t, err)

		result, err := userRepo.GetUserByID(ctx, mockUser.ID)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - Record not found", func(t *testing.T) {
		err := userRepo.DeleteUser(ctx, &models.User{ID: uuid.New()})

		assert.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("Error - DB error", func(t *testing.T) {
		dropUsersTable(t, database)

		err := userRepo.DeleteUser(ctx, &mockUser)

		assert.Error(t, err)
	})
}
