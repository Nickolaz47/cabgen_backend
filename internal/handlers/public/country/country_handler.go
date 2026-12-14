package country

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type CountryService interface {
	FindAll(ctx context.Context) ([]models.Country, error)
}

type PublicCountryHandler struct {
	Service CountryService
}

func NewPublicCountryHandler(svc CountryService) *PublicCountryHandler {
	return &PublicCountryHandler{Service: svc}
}

func (h *PublicCountryHandler) GetCountries(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)

	countries, err := h.Service.FindAll(c.Request.Context())
	if err != nil {
		code, errMsg := handlererrors.HandleCountryError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToCountrySelectOptions(countries, language),
	})
}
