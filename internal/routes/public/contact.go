package public

import (
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/contact"
	"github.com/CABGenOrg/cabgen_backend/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupContactRoutes(r *gin.RouterGroup, handler *contact.TicketHandler) {
	contactRouter := r.Group("/contact")

	contactRouter.POST("", middlewares.RateLimitPerMinute(5),
		handler.CreateTicket)
	contactRouter.GET("/tickets/:token", middlewares.RateLimitPerMinute(30),
		handler.GetTicketByToken)
	contactRouter.POST("/tickets/:token/messages",
		middlewares.RateLimitPerMinute(5), handler.ReplyTicket)
}
