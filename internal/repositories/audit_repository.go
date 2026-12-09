package repositories

import (
	"context"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type AuditRepository interface {
	GetAuditLogs(ctx context.Context, auditFilter models.AuditFilter) (
		[]models.Audit, error)
	CreateAudit(ctx context.Context, audit *models.Audit) error
}

type auditRepo struct {
	DB db.Database
}

func NewAuditRepository(db db.Database) AuditRepository {
	return &auditRepo{DB: db}
}

func (r *auditRepo) toDomain(a sqlc.Audit, actorID uuid.NullUUID,
	actorUsername pgtype.Text) models.Audit {
	audit := models.Audit{
		ID:        a.ID,
		Event:     a.Event,
		Source:    a.Source,
		Status:    int(a.Status),
		CreatedAt: a.CreatedAt.Time,
		UserID:    uuidToPtr(a.UserID),
	}

	if len(a.Metadata) > 0 {
		metadata := string(a.Metadata)
		audit.Metadata = &metadata
	}

	if actorID.Valid {
		audit.User = &models.User{
			ID:       actorID.UUID,
			Username: actorUsername.String,
		}
	}

	return audit
}

func (r *auditRepo) GetAuditLogs(ctx context.Context,
	auditFilter models.AuditFilter) ([]models.Audit, error) {
	queries := r.DB.Queries()

	var dateStart, dateEnd pgtype.Timestamptz
	if auditFilter.Date != nil {
		start := *auditFilter.Date
		end := start.Add(24 * time.Hour)
		dateStart = nullTimestamptzPtr(&start)
		dateEnd = nullTimestamptzPtr(&end)
	}

	rows, err := queries.GetAuditLogs(ctx, sqlc.GetAuditLogsParams{
		Event:     nullText(auditFilter.Event),
		Source:    nullText(auditFilter.Source),
		Status:    nullInt4(auditFilter.Status),
		DateStart: dateStart,
		DateEnd:   dateEnd,
		UserID:    nullUUIDPtr(auditFilter.UserID),
	})
	if err != nil {
		return nil, err
	}

	return toDomainSlice(rows, func(row sqlc.GetAuditLogsRow) models.Audit {
		return r.toDomain(row.Audit, row.ActorID, row.ActorUsername)
	}), nil
}

func (r *auditRepo) CreateAudit(ctx context.Context, audit *models.Audit) error {
	queries := r.DB.Queries()

	var metadata []byte
	if audit.Metadata != nil && *audit.Metadata != "" {
		metadata = []byte(*audit.Metadata)
	}

	created, err := queries.CreateAudit(ctx, sqlc.CreateAuditParams{
		ID:       nullUUID(audit.ID),
		Event:    audit.Event,
		Source:   audit.Source,
		Status:   int32(audit.Status),
		Metadata: metadata,
		UserID:   nullUUIDPtr(audit.UserID),
	})
	if err != nil {
		return err
	}

	audit.ID = created.ID
	audit.CreatedAt = created.CreatedAt.Time

	return nil
}
