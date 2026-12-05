package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminHandler "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/audit"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildAuditService(db db.Database, logger *zap.Logger) services.AuditService {
	auditRepo := repositories.NewAuditRepository(db.DB())
	userRepo := repositories.NewUserRepo(db)
	auditService := services.NewAuditService(auditRepo, userRepo, logger)

	return auditService
}

func BuildAdminAuditHandler(svc services.AuditService,
) *adminHandler.AdminAuditHandler {
	return adminHandler.NewAdminAuditHandler(svc)
}
