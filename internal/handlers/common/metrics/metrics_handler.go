package metrics

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MetricsService interface {
	GetUserMetrics(ctx context.Context, userID uuid.UUID) (
		*models.UserMetrics, error)
}

type MetricsHandler struct {
	Service MetricsService
}

func NewMetricsHandler(svc MetricsService) *MetricsHandler {
	return &MetricsHandler{Service: svc}
}

func (h *MetricsHandler) GetUserMetrics(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.UnauthorizedError),
		})
		return
	}

	metrics, err := h.Service.GetUserMetrics(c.Request.Context(),
		userToken.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToUserMetricsResponse(metrics),
	})
}
