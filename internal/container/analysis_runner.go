package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/pipeline"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildAnalysisRunnerService(db db.Database, toolsCfg pipeline.ToolsConfig,
	taskQueue services.TaskQueue, runnerCfg services.AnalysisRunnerConfig,
	logger *zap.Logger) *services.AnalysisRunnerService {
	analysisRepo := repositories.NewAnalysisRepository(db)
	elapsedTimeRepo := repositories.NewElapsedTimeRepository(db)
	cmdr := &pipeline.RealCommander{}
	runner := pipeline.NewToolRunner(cmdr)
	pipeline := pipeline.NewCabgenPipeline(runner, toolsCfg, logger)

	return services.NewAnalysisRunnerService(
		analysisRepo, elapsedTimeRepo, pipeline, cmdr, taskQueue, logger, runnerCfg,
	)
}
