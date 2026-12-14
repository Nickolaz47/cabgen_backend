package metrics

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type MetricsService interface {
	GetMetrics(ctx context.Context) (*models.AdminMetrics, error)
}

type MetricsHandler struct {
	Service MetricsService
}

func NewMetricsHandler(svc MetricsService) *MetricsHandler {
	return &MetricsHandler{
		Service: svc,
	}
}

func (h *MetricsHandler) GetMetrics(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)

	metrics, err := h.Service.GetMetrics(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToPublicMetricsResponse(metrics),
	})
}
