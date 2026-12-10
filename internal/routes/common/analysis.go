package common

import (
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/analysis"
	"github.com/CABGenOrg/cabgen_backend/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupAnalysisRoutes(r *gin.RouterGroup,
	handler *analysis.AnalysisHandler,
	platformCfg middlewares.PlatformStatusConfig) {
	analysisRouter := r.Group("/analyses",
		middlewares.AnalysisDisabledMiddleware(platformCfg))

	analysisRouter.GET("", handler.GetAnalyses)
	analysisRouter.GET("/:analysisId", handler.GetAnalysisByID)
	analysisRouter.GET("/:analysisId/:fastqcReport", handler.GetAnalysisFastQCByID)
	analysisRouter.GET("/:analysisId/download/zip", handler.DownloadZip)
	analysisRouter.POST("", handler.CreateAnalysis)
	analysisRouter.POST("/batch", handler.CreateAnalyses)
	analysisRouter.POST("/download/tsv", handler.DownloadBatchTSV)
	analysisRouter.DELETE("/:analysisId", handler.DeleteAnalysis)
}
