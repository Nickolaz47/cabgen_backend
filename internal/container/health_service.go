package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminHealthService "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/healthservice"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildHealthServiceService(
	db db.Database, logger *zap.Logger) services.HealthServiceService {
	healthServiceRepo := repositories.NewHealthServiceRepo(db.DB())
	countryRepo := repositories.NewCountryRepo(db)
	healthServiceService := services.NewHealthServiceService(
		healthServiceRepo, countryRepo, logger)

	return healthServiceService
}

func BuildAdminHealthServiceHandler(
	svc services.HealthServiceService) *adminHealthService.AdminHealthServiceHandler {
	return adminHealthService.NewAdminHealthServiceHandler(svc)
}
