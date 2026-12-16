package admin

import (
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/elapsedtime"
	"github.com/gin-gonic/gin"
)

func SetupAdminElapsedTimeRoutes(r *gin.RouterGroup,
	handler *elapsedtime.AdminElapsedTimeHandler) {
	elapsedTimeRouter := r.Group("/elapsed-times")

	elapsedTimeRouter.GET("", handler.GetElapsedTimes)
	elapsedTimeRouter.GET("/step", handler.GetElapsedTimesByStep)
	elapsedTimeRouter.GET("/stats", handler.GetElapsedTimeStatsByStep)
	elapsedTimeRouter.GET("/analyses/:analysisId", handler.GetElapsedTimesByAnalysisID)
	elapsedTimeRouter.GET("/analyses/:analysisId/total", handler.GetTotalElapsedTimeByAnalysisID)
	elapsedTimeRouter.GET("/:elapsedTimeId", handler.GetElapsedTimeByID)
	elapsedTimeRouter.DELETE("/:elapsedTimeId", handler.DeleteElapsedTime)
}
