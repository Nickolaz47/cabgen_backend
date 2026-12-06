package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type TicketRepository interface {
	GetTickets(ctx context.Context, filter models.TicketFilter) (
		[]models.Ticket, error)
	GetTicketByID(ctx context.Context, id uuid.UUID) (*models.Ticket, error)
	CreateTicket(ctx context.Context, ticket *models.Ticket) error
	UpdateTicket(ctx context.Context, ticket *models.Ticket) error
	DeleteTicket(ctx context.Context, ticket *models.Ticket) error
	UnassignTicketsByAdminID(ctx context.Context, adminID uuid.UUID) error
}

type ticketRepository struct {
	DB db.Database
}

func NewTicketRepo(db db.Database) TicketRepository {
	return &ticketRepository{DB: db}
}

func (r *ticketRepository) toDomain(t sqlc.Ticket, adminUserID uuid.NullUUID,
	adminUsername, adminName, adminEmail pgtype.Text) models.Ticket {
	ticket := models.Ticket{
		ID:          t.ID,
		Name:        t.Name,
		Email:       t.Email,
		Institution: t.Institution,
		Subject:     t.Subject,
		Message:     t.Message,
		Status:      t.Status,
		Language:    t.Language,
		CreatedAt:   t.CreatedAt.Time,
		UpdatedAt:   t.UpdatedAt.Time,
		AdminID:     uuidToPtr(t.AdminID),
	}

	if adminUserID.Valid {
		ticket.Admin = &models.User{
			ID:       adminUserID.UUID,
			Username: adminUsername.String,
			Name:     adminName.String,
			Email:    adminEmail.String,
		}
	}

	return ticket
}

func (r *ticketRepository) GetTickets(ctx context.Context,
	filter models.TicketFilter) ([]models.Ticket, error) {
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
			row.AdminName, row.AdminEmail)
	}), nil
}

func (r *ticketRepository) GetTicketByID(ctx context.Context,
	id uuid.UUID) (*models.Ticket, error) {
	queries := r.DB.Queries()

	row, err := queries.GetTicketByID(ctx, id)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	ticket := r.toDomain(row.Ticket, row.AdminUserID, row.AdminUsername,
		row.AdminName, row.AdminEmail)

	return &ticket, nil
}

func (r *ticketRepository) CreateTicket(ctx context.Context,
	ticket *models.Ticket) error {
	queries := r.DB.Queries()

	created, err := queries.CreateTicket(ctx, sqlc.CreateTicketParams{
		ID:          nullUUID(ticket.ID),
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
		return err
	}

	ticket.ID = created.ID
	ticket.CreatedAt = created.CreatedAt.Time
	ticket.UpdatedAt = created.UpdatedAt.Time

	return nil
}

func (r *ticketRepository) UpdateTicket(ctx context.Context,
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

func (r *ticketRepository) DeleteTicket(ctx context.Context,
	ticket *models.Ticket) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteTicket(ctx, ticket.ID)

	return mapExecRows(rows, err)
}

func (r *ticketRepository) UnassignTicketsByAdminID(ctx context.Context,
	adminID uuid.UUID) error {
	queries := r.DB.Queries()

	return queries.UnassignTicketsByAdminID(ctx, adminID)
}
