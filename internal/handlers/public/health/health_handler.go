package health

import (
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/gin-gonic/gin"
)

type Config struct {
	PlatformStatus models.PlatformStatus
}

type HealthHandler struct {
	Config Config
}

func NewHealthHandler(cfg Config) *HealthHandler {
	return &HealthHandler{Config: cfg}
}

func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK,
		responses.APIResponse{
			Message: h.Config.PlatformStatus.String(),
		},
	)
}
