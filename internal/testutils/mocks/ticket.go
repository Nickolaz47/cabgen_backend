package mocks

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type MockTicketRepository struct {
	GetTicketsFunc func(ctx context.Context, filter dtos.TicketFilter) (
		[]models.Ticket, error)
	GetTicketByIDFunc func(ctx context.Context, id uuid.UUID) (
		*models.Ticket, error)
	GetTicketByTokenHashFunc func(ctx context.Context, tokenHash string) (
		*models.Ticket, error)
	CreateTicketFunc                func(ctx context.Context, ticket *models.Ticket) error
	UpdateTicketFunc                func(ctx context.Context, ticket *models.Ticket) error
	DeleteTicketFunc                func(ctx context.Context, ticket *models.Ticket) error
	UnassignTicketsByAdminIDFunc    func(ctx context.Context, adminID uuid.UUID) error
	CreateTicketMessageFunc         func(ctx context.Context, msg *models.TicketMessage) error
	GetTicketMessagesByTicketIDFunc func(ctx context.Context,
		ticketID uuid.UUID) ([]models.TicketMessage, error)
	GetTicketMessageByIDFunc func(ctx context.Context,
		id uuid.UUID) (*models.TicketMessage, error)
}

func (r *MockTicketRepository) GetTickets(ctx context.Context, filter dtos.TicketFilter) (
	[]models.Ticket, error) {
	if r.GetTicketsFunc != nil {
		return r.GetTicketsFunc(ctx, filter)
	}
	return nil, nil
}

func (r *MockTicketRepository) GetTicketByID(ctx context.Context,
	id uuid.UUID) (*models.Ticket, error) {
	if r.GetTicketByIDFunc != nil {
		return r.GetTicketByIDFunc(ctx, id)
	}
	return nil, nil
}

func (r *MockTicketRepository) CreateTicket(ctx context.Context,
	ticket *models.Ticket) error {
	if r.CreateTicketFunc != nil {
		return r.CreateTicketFunc(ctx, ticket)
	}
	return nil
}

func (r *MockTicketRepository) UpdateTicket(ctx context.Context,
	ticket *models.Ticket) error {
	if r.UpdateTicketFunc != nil {
		return r.UpdateTicketFunc(ctx, ticket)
	}
	return nil
}
func (r *MockTicketRepository) DeleteTicket(ctx context.Context,
	ticket *models.Ticket) error {
	if r.DeleteTicketFunc != nil {
		return r.DeleteTicketFunc(ctx, ticket)
	}

	return nil
}

func (r *MockTicketRepository) UnassignTicketsByAdminID(
	ctx context.Context, adminID uuid.UUID) error {
	if r.UnassignTicketsByAdminIDFunc != nil {
		return r.UnassignTicketsByAdminIDFunc(ctx, adminID)
	}

	return nil
}

func (r *MockTicketRepository) GetTicketByTokenHash(ctx context.Context,
	tokenHash string) (*models.Ticket, error) {
	if r.GetTicketByTokenHashFunc != nil {
		return r.GetTicketByTokenHashFunc(ctx, tokenHash)
	}
	return nil, nil
}

func (r *MockTicketRepository) CreateTicketMessage(ctx context.Context,
	msg *models.TicketMessage) error {
	if r.CreateTicketMessageFunc != nil {
		return r.CreateTicketMessageFunc(ctx, msg)
	}
	return nil
}

func (r *MockTicketRepository) GetTicketMessagesByTicketID(ctx context.Context,
	ticketID uuid.UUID) ([]models.TicketMessage, error) {
	if r.GetTicketMessagesByTicketIDFunc != nil {
		return r.GetTicketMessagesByTicketIDFunc(ctx, ticketID)
	}
	return nil, nil
}

func (r *MockTicketRepository) GetTicketMessageByID(ctx context.Context,
	id uuid.UUID) (*models.TicketMessage, error) {
	if r.GetTicketMessageByIDFunc != nil {
		return r.GetTicketMessageByIDFunc(ctx, id)
	}
	return nil, nil
}

type MockTicketService struct {
	FindAllFunc func(ctx context.Context, filter dtos.TicketFilter) (
		[]models.Ticket, error)
	FindByIDFunc func(ctx context.Context, ID uuid.UUID) (
		*models.Ticket, error)
	FindByTokenFunc func(ctx context.Context, rawToken string) (
		*models.Ticket, error)
	CreateFunc func(ctx context.Context, input dtos.CreateTicketInput, language string) (
		*models.Ticket, error)
	AssignFunc func(ctx context.Context, ticketID, adminID uuid.UUID) (
		*models.Ticket, error)
	ResolveFunc func(ctx context.Context, ticketID uuid.UUID) (
		*models.Ticket, error)
	DeleteFunc                 func(ctx context.Context, ticketID uuid.UUID) error
	FindMessagesByTicketIDFunc func(ctx context.Context, ticketID uuid.UUID) (
		[]models.TicketMessage, error)
	ReplyAsAdminFunc func(ctx context.Context, ticketID, adminID uuid.UUID,
		input dtos.CreateTicketMessageInput) (*models.TicketMessage, error)
	ReplyAsUserFunc func(ctx context.Context, rawToken string,
		input dtos.CreateTicketMessageInput) (*models.TicketMessage, string, error)
}

func (s *MockTicketService) FindAll(ctx context.Context, filter dtos.TicketFilter) (
	[]models.Ticket, error) {
	if s.FindAllFunc != nil {
		return s.FindAllFunc(ctx, filter)
	}
	return nil, nil
}

func (s *MockTicketService) FindByID(ctx context.Context, ID uuid.UUID) (
	*models.Ticket, error) {
	if s.FindByIDFunc != nil {
		return s.FindByIDFunc(ctx, ID)
	}
	return nil, nil
}

func (s *MockTicketService) Create(ctx context.Context,
	input dtos.CreateTicketInput, language string) (*models.Ticket, error) {
	if s.CreateFunc != nil {
		return s.CreateFunc(ctx, input, language)
	}
	return nil, nil
}

func (s *MockTicketService) Assign(ctx context.Context, ticketID,
	adminID uuid.UUID) (*models.Ticket, error) {
	if s.AssignFunc != nil {
		return s.AssignFunc(ctx, ticketID, adminID)
	}
	return nil, nil
}

func (s *MockTicketService) Resolve(ctx context.Context, ticketID uuid.UUID) (
	*models.Ticket, error) {
	if s.ResolveFunc != nil {
		return s.ResolveFunc(ctx, ticketID)
	}
	return nil, nil
}

func (s *MockTicketService) Delete(ctx context.Context,
	ticketID uuid.UUID) error {
	if s.DeleteFunc != nil {
		return s.DeleteFunc(ctx, ticketID)
	}
	return nil
}

func (s *MockTicketService) FindByToken(ctx context.Context,
	rawToken string) (*models.Ticket, error) {
	if s.FindByTokenFunc != nil {
		return s.FindByTokenFunc(ctx, rawToken)
	}
	return nil, nil
}

func (s *MockTicketService) FindMessagesByTicketID(ctx context.Context,
	ticketID uuid.UUID) ([]models.TicketMessage, error) {
	if s.FindMessagesByTicketIDFunc != nil {
		return s.FindMessagesByTicketIDFunc(ctx, ticketID)
	}
	return nil, nil
}

func (s *MockTicketService) ReplyAsAdmin(ctx context.Context, ticketID,
	adminID uuid.UUID, input dtos.CreateTicketMessageInput) (
	*models.TicketMessage, error) {
	if s.ReplyAsAdminFunc != nil {
		return s.ReplyAsAdminFunc(ctx, ticketID, adminID, input)
	}
	return nil, nil
}

func (s *MockTicketService) ReplyAsUser(ctx context.Context, rawToken string,
	input dtos.CreateTicketMessageInput) (*models.TicketMessage, string, error) {
	if s.ReplyAsUserFunc != nil {
		return s.ReplyAsUserFunc(ctx, rawToken, input)
	}
	return nil, "", nil
}
