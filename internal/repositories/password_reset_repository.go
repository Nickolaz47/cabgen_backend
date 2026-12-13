package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type PasswordResetRepository struct {
	DB db.Database
}

func NewPasswordResetRepo(db db.Database) *PasswordResetRepository {
	return &PasswordResetRepository{DB: db}
}

func (r *PasswordResetRepository) toDomain(
	sqlcModel sqlc.PasswordReset) models.PasswordReset {
	return models.PasswordReset{
		ID:        sqlcModel.ID,
		Email:     sqlcModel.Email,
		Token:     sqlcModel.Token,
		ExpiresAt: sqlcModel.ExpiresAt.Time,
		CreatedAt: sqlcModel.CreatedAt.Time,
	}
}

func (r *PasswordResetRepository) CreateToken(ctx context.Context,
	reset *models.PasswordReset) error {
	queries := r.DB.Queries()

	created, err := queries.CreatePasswordResetToken(ctx,
		sqlc.CreatePasswordResetTokenParams{
			ID:        nullUUID(reset.ID),
			Email:     reset.Email,
			Token:     reset.Token,
			ExpiresAt: pgtype.Timestamptz{Time: reset.ExpiresAt, Valid: true},
		})
	if err != nil {
		return err
	}

	reset.ID = created.ID
	reset.CreatedAt = created.CreatedAt.Time

	return nil
}

func (r *PasswordResetRepository) GetByToken(ctx context.Context,
	token string) (*models.PasswordReset, error) {
	queries := r.DB.Queries()

	row, err := queries.GetPasswordResetByToken(ctx, token)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	reset := r.toDomain(row)

	return &reset, nil
}

func (r *PasswordResetRepository) DeleteTokensByEmail(ctx context.Context,
	email string) error {
	queries := r.DB.Queries()

	return queries.DeletePasswordResetTokensByEmail(ctx, email)
}
