package admin

import (
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/email"
	"github.com/gin-gonic/gin"
)

func SetupAdminEmailRoutes(r *gin.RouterGroup,
	handler *email.AdminEmailHandler) {
	emailRouter := r.Group("/emails")

	emailRouter.POST("", handler.SendDirect)
	emailRouter.POST("/users/:userId", handler.SendToUser)
	emailRouter.POST("/broadcast", handler.BroadcastEmail)
}
