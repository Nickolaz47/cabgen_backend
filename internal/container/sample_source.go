package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminSampleSource "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/samplesource"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildSampleSourceService(db db.Database, logger *zap.Logger) *services.SampleSourceService {
	sampleSourceRepo := repositories.NewSampleSourceRepo(db)
	sampleSourceService := services.NewSampleSourceService(
		sampleSourceRepo, logger)

	return sampleSourceService
}

func BuildAdminSampleSourceHandler(svc *services.SampleSourceService) *adminSampleSource.AdminSampleSourceHandler {
	return adminSampleSource.NewAdminSampleSourceHandler(svc)
}
