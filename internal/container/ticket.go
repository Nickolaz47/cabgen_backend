package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminHandler "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/ticket"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/contact"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildTicketService(db db.Database, taskQueue services.TaskQueue,
	logger *zap.Logger) *services.TicketService {
	ticketRepo := repositories.NewTicketRepo(db)
	ticketService := services.NewTicketService(
		ticketRepo, taskQueue, logger,
	)

	return ticketService
}

func BuildTicketHandler(svc *services.TicketService,
) *contact.TicketHandler {
	return contact.NewTicketHandler(svc)
}

func BuildAdminTicketHandler(svc *services.TicketService,
) *adminHandler.AdminTicketHandler {
	return adminHandler.NewAdminTicketHandler(svc)
}
