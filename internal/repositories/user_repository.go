package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
)

type UserRepository interface {
	GetUsers(ctx context.Context, filter models.AdminUserFilter,
		limit, offset int) ([]models.User, int64, error)
	GetUserByID(ctx context.Context, ID uuid.UUID) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ExistsByUsername(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error)
	ExistsByEmail(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error)
	CreateUser(ctx context.Context, user *models.User) error
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, user *models.User) error
}

type userRepository struct {
	DB db.Database
}

func NewUserRepo(db db.Database) UserRepository {
	return &userRepository{DB: db}
}

func (r *userRepository) toDomain(u sqlc.User, c sqlc.Country) (
	models.User, error) {
	countryNames, err := fromJSON(c.Names)
	if err != nil {
		return models.User{}, err
	}

	return models.User{
		ID:        u.ID,
		Name:      u.Name,
		Username:  u.Username,
		Email:     u.Email,
		Password:  u.Password,
		CountryID: uint(u.CountryID),
		Country: models.Country{
			ID:    uint(c.ID),
			Code:  c.Code,
			Names: countryNames,
		},
		IsActive:        u.IsActive,
		IsPartOfNetwork: u.IsPartOfNetwork,
		UserRole:        models.UserRole(u.UserRole),
		Language:        u.Language,
		Interest:        textToPtr(u.Interest),
		Role:            textToPtr(u.Role),
		Institution:     textToPtr(u.Institution),
		CreatedBy:       u.CreatedBy,
		ActivatedBy:     textToPtr(u.ActivatedBy),
		ActivatedOn:     timestamptzToPtr(u.ActivatedOn),
		CreatedAt:       u.CreatedAt.Time,
		UpdatedAt:       u.UpdatedAt.Time,
	}, nil
}

func (r *userRepository) GetUsers(ctx context.Context,
	filter models.AdminUserFilter, limit, offset int) (
	[]models.User, int64, error) {
	queries := r.DB.Queries()
	var total int64

	if limit > 0 {
		count, err := queries.CountUsers(ctx, sqlc.CountUsersParams{
			Input:    nullText(filter.Input),
			UserRole: nullText(string(filter.UserRole)),
			IsActive: nullBoolPtr(filter.Active),
		})
		if err != nil {
			return nil, 0, err
		}
		total = count
	}

	rows, err := queries.GetUsers(ctx, sqlc.GetUsersParams{
		Input:      nullText(filter.Input),
		UserRole:   nullText(string(filter.UserRole)),
		IsActive:   nullBoolPtr(filter.Active),
		PageOffset: nullInt4(offset),
		PageLimit:  nullInt4(limit),
	})
	if err != nil {
		return nil, 0, err
	}

	users, err := toDomainSliceErr(rows,
		func(row sqlc.GetUsersRow) (models.User, error) {
			return r.toDomain(row.User, row.Country)
		})
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepository) GetUserByID(ctx context.Context,
	ID uuid.UUID) (*models.User, error) {
	queries := r.DB.Queries()

	row, err := queries.GetUserByID(ctx, ID)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	user, err := r.toDomain(row.User, row.Country)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetUserByUsername(ctx context.Context,
	username string) (*models.User, error) {
	queries := r.DB.Queries()

	row, err := queries.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	user, err := r.toDomain(row.User, row.Country)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetUserByEmail(ctx context.Context,
	email string) (*models.User, error) {
	queries := r.DB.Queries()

	row, err := queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	user, err := r.toDomain(row.User, row.Country)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) ExistsByEmail(
	ctx context.Context, email *string, ID uuid.UUID) (*models.User, error) {
	if email == nil {
		return nil, ErrInvalidValue
	}

	queries := r.DB.Queries()

	row, err := queries.ExistsByEmail(ctx, sqlc.ExistsByEmailParams{
		Email:     *email,
		ExcludeID: nullUUID(ID),
	})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	user, err := r.toDomain(row.User, row.Country)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) ExistsByUsername(
	ctx context.Context, username *string, ID uuid.UUID) (*models.User, error) {
	if username == nil {
		return nil, ErrInvalidValue
	}

	queries := r.DB.Queries()

	row, err := queries.ExistsByUsername(ctx, sqlc.ExistsByUsernameParams{
		Username:  *username,
		ExcludeID: nullUUID(ID),
	})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	user, err := r.toDomain(row.User, row.Country)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) CreateUser(ctx context.Context,
	user *models.User) error {
	queries := r.DB.Queries()

	created, err := queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:              nullUUID(user.ID),
		Name:            user.Name,
		Username:        user.Username,
		Email:           user.Email,
		Password:        user.Password,
		CountryID:       int64(user.CountryID),
		IsActive:        user.IsActive,
		IsPartOfNetwork: user.IsPartOfNetwork,
		UserRole:        string(user.UserRole),
		Language:        user.Language,
		Interest:        nullTextPtr(user.Interest),
		Role:            nullTextPtr(user.Role),
		Institution:     nullTextPtr(user.Institution),
		CreatedBy:       user.CreatedBy,
		ActivatedBy:     nullTextPtr(user.ActivatedBy),
		ActivatedOn:     nullTimestamptzPtr(user.ActivatedOn),
	})
	if err != nil {
		return err
	}

	user.ID = created.ID
	user.CreatedAt = created.CreatedAt.Time
	user.UpdatedAt = created.UpdatedAt.Time

	return nil
}

func (r *userRepository) UpdateUser(ctx context.Context,
	user *models.User) error {
	queries := r.DB.Queries()

	updated, err := queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:              user.ID,
		Name:            user.Name,
		Username:        user.Username,
		Email:           user.Email,
		Password:        user.Password,
		CountryID:       int64(user.CountryID),
		IsActive:        user.IsActive,
		IsPartOfNetwork: user.IsPartOfNetwork,
		UserRole:        string(user.UserRole),
		Language:        user.Language,
		Interest:        nullTextPtr(user.Interest),
		Role:            nullTextPtr(user.Role),
		Institution:     nullTextPtr(user.Institution),
		CreatedBy:       user.CreatedBy,
		ActivatedBy:     nullTextPtr(user.ActivatedBy),
		ActivatedOn:     nullTimestamptzPtr(user.ActivatedOn),
	})
	if err != nil {
		return mapErrNotFound(err)
	}

	user.UpdatedAt = updated.UpdatedAt.Time

	return nil
}

func (r *userRepository) DeleteUser(ctx context.Context,
	user *models.User) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteUser(ctx, user.ID)

	return mapExecRows(rows, err)
}
