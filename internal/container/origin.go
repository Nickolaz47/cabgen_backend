package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminOrigin "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/origin"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildOriginService(db db.Database, logger *zap.Logger) *services.OriginService {
	originRepo := repositories.NewOriginRepo(db)
	originService := services.NewOriginService(originRepo, logger)

	return originService
}

func BuildAdminOriginHandler(svc *services.OriginService) *adminOrigin.AdminOriginHandler {
	return adminOrigin.NewAdminOriginHandler(svc)
}
