package city

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type CityService interface {
	FindAll(ctx context.Context) ([]string, error)
}

type CityHandler struct {
	Service CityService
}

func NewCityHandler(svc CityService) *CityHandler {
	return &CityHandler{Service: svc}
}

func (h *CityHandler) GetCities(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)

	cities, err := h.Service.FindAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(
				localizer, responses.GenericInternalServerError),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToCitySelectOptions(cities, language),
	})
}
