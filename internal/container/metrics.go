package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminHandler "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/metrics"
	commonMetrics "github.com/CABGenOrg/cabgen_backend/internal/handlers/common/metrics"
	publicHandler "github.com/CABGenOrg/cabgen_backend/internal/handlers/public/metrics"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildMetricsService(db db.Database, logger *zap.Logger) services.MetricsService {
	sampleRepo := repositories.NewSampleRepo(db.DB())
	analysisRepo := repositories.NewAnalysisRepository(db.DB())
	userRepo := repositories.NewUserRepo(db)
	return services.NewMetricsService(sampleRepo, analysisRepo, userRepo, logger)
}

func BuildMetricsHandler(svc services.MetricsService) *publicHandler.MetricsHandler {
	return publicHandler.NewMetricsHandler(svc)
}

func BuildAdminMetricsHandler(svc services.MetricsService) *adminHandler.AdminMetricsHandler {
	return adminHandler.NewAdminMetricsHandler(svc)
}

func BuildUserMetricsHandler(svc services.MetricsService) *commonMetrics.MetricsHandler {
	return commonMetrics.NewMetricsHandler(svc)
}
