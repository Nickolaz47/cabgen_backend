package middlewares

import (
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type OriginCheckConfig struct {
	FrontendURL string
}

func OriginCheckMiddleware(cfg OriginCheckConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		origin := c.GetHeader("Origin")
		if origin != "" && origin != cfg.FrontendURL {
			localizer := translation.GetLocalizerFromContext(c)
			c.JSON(http.StatusForbidden, responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.ForbiddenError),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
