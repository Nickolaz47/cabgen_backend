package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminMicroorganism "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/microorganism"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildMicroorganismService(db db.Database,
	logger *zap.Logger) *services.MicroorganismService {
	microRepo := repositories.NewMicroorganismRepository(db)
	microService := services.NewMicroorganismService(microRepo, logger)

	return microService
}

func BuildAdminMicroorganismHandler(
	svc *services.MicroorganismService) *adminMicroorganism.AdminMicroorganismHandler {
	return adminMicroorganism.NewAdminMicroorganismHandler(svc)
}
