package city

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type CityService interface {
	FindAll(ctx context.Context, language string) ([]models.SelectOption, error)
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

	cities, err := h.Service.FindAll(c.Request.Context(), language)
	if err != nil {
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(
				localizer, responses.GenericInternalServerError),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: cities,
	})
}
