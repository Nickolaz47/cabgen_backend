package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type TicketRepository struct {
	DB db.Database
}

func NewTicketRepo(db db.Database) *TicketRepository {
	return &TicketRepository{DB: db}
}

func (r *TicketRepository) toDomain(t sqlc.Ticket, adminUserID uuid.NullUUID,
	adminUsername, adminName, adminEmail, adminLanguage pgtype.Text) models.Ticket {
	ticket := models.Ticket{
		ID:              t.ID,
		Name:            t.Name,
		Email:           t.Email,
		Institution:     t.Institution,
		Subject:         t.Subject,
		Message:         t.Message,
		Status:          t.Status,
		Language:        t.Language,
		CreatedAt:       t.CreatedAt.Time,
		UpdatedAt:       t.UpdatedAt.Time,
		AdminID:         uuidToPtr(t.AdminID),
		AccessTokenHash: t.AccessTokenHash,
	}

	if adminUserID.Valid {
		ticket.Admin = &models.User{
			ID:       adminUserID.UUID,
			Username: adminUsername.String,
			Name:     adminName.String,
			Email:    adminEmail.String,
			Language: adminLanguage.String,
		}
	}

	return ticket
}

func (r *TicketRepository) messageToDomain(m sqlc.TicketMessage,
	adminUserID uuid.NullUUID, adminUsername,
	adminName pgtype.Text) models.TicketMessage {
	msg := models.TicketMessage{
		ID:         m.ID,
		TicketID:   m.TicketID,
		SenderType: m.SenderType,
		AdminID:    uuidToPtr(m.AdminID),
		Message:    m.Message,
		CreatedAt:  m.CreatedAt.Time,
	}

	if adminUserID.Valid {
		msg.Admin = &models.User{
			ID:       adminUserID.UUID,
			Username: adminUsername.String,
			Name:     adminName.String,
		}
	}

	return msg
}

func (r *TicketRepository) GetTickets(ctx context.Context,
	filter dtos.TicketFilter) ([]models.Ticket, error) {
	queries := r.DB.Queries()

	rows, err := queries.GetTickets(ctx, sqlc.GetTicketsParams{
		Status:  nullText(filter.Status),
		AdminID: nullUUIDPtr(filter.AdminID),
	})
	if err != nil {
		return nil, err
	}

	return toDomainSlice(rows, func(row sqlc.GetTicketsRow) models.Ticket {
		return r.toDomain(row.Ticket, row.AdminUserID, row.AdminUsername,
			row.AdminName, row.AdminEmail, row.AdminLanguage)
	}), nil
}

func (r *TicketRepository) GetTicketByID(ctx context.Context,
	id uuid.UUID) (*models.Ticket, error) {
	queries := r.DB.Queries()

	row, err := queries.GetTicketByID(ctx, id)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	ticket := r.toDomain(row.Ticket, row.AdminUserID, row.AdminUsername,
		row.AdminName, row.AdminEmail, row.AdminLanguage)

	return &ticket, nil
}

func (r *TicketRepository) GetTicketByTokenHash(ctx context.Context,
	tokenHash string) (*models.Ticket, error) {
	queries := r.DB.Queries()

	row, err := queries.GetTicketByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	ticket := r.toDomain(row.Ticket, row.AdminUserID, row.AdminUsername,
		row.AdminName, row.AdminEmail, row.AdminLanguage)

	return &ticket, nil
}

func (r *TicketRepository) CreateTicket(ctx context.Context,
	ticket *models.Ticket) error {
	queries := r.DB.Queries()

	created, err := queries.CreateTicket(ctx, sqlc.CreateTicketParams{
		ID:              nullUUID(ticket.ID),
		Name:            ticket.Name,
		Email:           ticket.Email,
		Institution:     ticket.Institution,
		Subject:         ticket.Subject,
		Message:         ticket.Message,
		Status:          ticket.Status,
		Language:        ticket.Language,
		AdminID:         nullUUIDPtr(ticket.AdminID),
		AccessTokenHash: ticket.AccessTokenHash,
	})
	if err != nil {
		return err
	}

	ticket.ID = created.ID
	ticket.CreatedAt = created.CreatedAt.Time
	ticket.UpdatedAt = created.UpdatedAt.Time
	ticket.AccessTokenHash = created.AccessTokenHash

	return nil
}

func (r *TicketRepository) UpdateTicket(ctx context.Context,
	ticket *models.Ticket) error {
	queries := r.DB.Queries()

	updated, err := queries.UpdateTicket(ctx, sqlc.UpdateTicketParams{
		ID:          ticket.ID,
		Name:        ticket.Name,
		Email:       ticket.Email,
		Institution: ticket.Institution,
		Subject:     ticket.Subject,
		Message:     ticket.Message,
		Status:      ticket.Status,
		Language:    ticket.Language,
		AdminID:     nullUUIDPtr(ticket.AdminID),
	})
	if err != nil {
		return mapErrNotFound(err)
	}

	ticket.UpdatedAt = updated.UpdatedAt.Time

	return nil
}

func (r *TicketRepository) DeleteTicket(ctx context.Context,
	ticket *models.Ticket) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteTicket(ctx, ticket.ID)

	return mapExecRows(rows, err)
}

func (r *TicketRepository) UnassignTicketsByAdminID(ctx context.Context,
	adminID uuid.UUID) error {
	queries := r.DB.Queries()

	return queries.UnassignTicketsByAdminID(ctx, adminID)
}

func (r *TicketRepository) CreateTicketMessage(ctx context.Context,
	msg *models.TicketMessage) error {
	queries := r.DB.Queries()

	created, err := queries.CreateTicketMessage(ctx, sqlc.CreateTicketMessageParams{
		ID:         nullUUID(msg.ID),
		TicketID:   msg.TicketID,
		SenderType: msg.SenderType,
		AdminID:    nullUUIDPtr(msg.AdminID),
		Message:    msg.Message,
	})
	if err != nil {
		return err
	}

	msg.ID = created.ID
	msg.CreatedAt = created.CreatedAt.Time

	return nil
}

func (r *TicketRepository) GetTicketMessagesByTicketID(ctx context.Context,
	ticketID uuid.UUID) ([]models.TicketMessage, error) {
	queries := r.DB.Queries()

	rows, err := queries.GetTicketMessagesByTicketID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	return toDomainSlice(rows, func(row sqlc.GetTicketMessagesByTicketIDRow) models.TicketMessage {
		return r.messageToDomain(row.TicketMessage, row.AdminUserID,
			row.AdminUsername, row.AdminName)
	}), nil
}

func (r *TicketRepository) GetTicketMessageByID(ctx context.Context,
	id uuid.UUID) (*models.TicketMessage, error) {
	queries := r.DB.Queries()

	row, err := queries.GetTicketMessageByID(ctx, id)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	msg := r.messageToDomain(row.TicketMessage, row.AdminUserID,
		row.AdminUsername, row.AdminName)

	return &msg, nil
}
