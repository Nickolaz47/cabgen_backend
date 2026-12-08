package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type EmailUpdateRepository interface {
	CreateRequest(ctx context.Context, req *models.EmailUpdateRequest) error
	GetByToken(ctx context.Context, token string) (*models.EmailUpdateRequest, error)
	DeleteRequestsByUserID(ctx context.Context, userID uuid.UUID) error
}

type emailUpdateRepository struct {
	DB db.Database
}

func NewEmailUpdateRepo(db db.Database) EmailUpdateRepository {
	return &emailUpdateRepository{DB: db}
}

func (r *emailUpdateRepository) toDomain(
	sqlcModel sqlc.EmailUpdateRequest) models.EmailUpdateRequest {
	return models.EmailUpdateRequest{
		ID:        sqlcModel.ID,
		UserID:    sqlcModel.UserID,
		OldEmail:  sqlcModel.OldEmail,
		NewEmail:  sqlcModel.NewEmail,
		Token:     sqlcModel.Token,
		ExpiresAt: sqlcModel.ExpiresAt.Time,
		CreatedAt: sqlcModel.CreatedAt.Time,
	}
}

func (r *emailUpdateRepository) CreateRequest(ctx context.Context,
	req *models.EmailUpdateRequest) error {
	queries := r.DB.Queries()

	created, err := queries.CreateEmailUpdateRequest(ctx,
		sqlc.CreateEmailUpdateRequestParams{
			ID:        nullUUID(req.ID),
			UserID:    req.UserID,
			OldEmail:  req.OldEmail,
			NewEmail:  req.NewEmail,
			Token:     req.Token,
			ExpiresAt: pgtype.Timestamptz{Time: req.ExpiresAt, Valid: true},
		})
	if err != nil {
		return err
	}

	req.ID = created.ID
	req.CreatedAt = created.CreatedAt.Time

	return nil
}

func (r *emailUpdateRepository) GetByToken(ctx context.Context,
	token string) (*models.EmailUpdateRequest, error) {
	queries := r.DB.Queries()

	row, err := queries.GetEmailUpdateRequestByToken(ctx, token)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	req := r.toDomain(row)

	return &req, nil
}

func (r *emailUpdateRepository) DeleteRequestsByUserID(ctx context.Context,
	userID uuid.UUID) error {
	queries := r.DB.Queries()

	return queries.DeleteEmailUpdateRequestsByUserID(ctx, userID)
}
