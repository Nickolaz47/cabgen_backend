package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminHandler "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/analysis"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/analysis"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildAnalysisService(db db.Database,
	taskQueue services.TaskQueue, logger *zap.Logger,
	rootDir string) services.AnalysisService {
	analysisRepo := repositories.NewAnalysisRepository(db.DB())
	sampleRepo := repositories.NewSampleRepo(db.DB())
	userRepo := repositories.NewUserRepo(db)
	analysisService := services.NewAnalysisService(
		analysisRepo, sampleRepo,
		userRepo, taskQueue, logger, rootDir,
	)

	return analysisService
}

func BuildAnalysisHandler(svc services.AnalysisService,
) *analysis.AnalysisHandler {
	return analysis.NewAnalysisHandler(svc)
}

func BuildAdminAnalysisHandler(svc services.AnalysisService,
) *adminHandler.AdminAnalysisHandler {
	return adminHandler.NewAdminAnalysisHandler(svc)
}
