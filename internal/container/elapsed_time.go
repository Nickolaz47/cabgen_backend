package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminElapsedTime "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/elapsedtime"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildElapsedTimeService(
	db db.Database, logger *zap.Logger,
) *services.ElapsedTimeService {
	elapsedTimeRepo := repositories.NewElapsedTimeRepository(db)
	return services.NewElapsedTimeService(elapsedTimeRepo, logger)
}

func BuildAdminElapsedTimeHandler(
	svc *services.ElapsedTimeService,
) *adminElapsedTime.AdminElapsedTimeHandler {
	return adminElapsedTime.NewAdminElapsedTimeHandler(svc)
}
