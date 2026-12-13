package selectoptions

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type SelectOptionsService interface {
	FindAllEnumSelects(ctx context.Context, language string) (
		*models.EnumSelectsResponse, error)
	FindAllFormSelects(ctx context.Context, language string) (
		*models.FormSelectsResponse, error)
}

type SelectOptionsHandler struct {
	Service SelectOptionsService
}

func NewSelectOptionsHandler(
	svc SelectOptionsService) *SelectOptionsHandler {
	return &SelectOptionsHandler{Service: svc}
}

func (h *SelectOptionsHandler) GetEnumSelects(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)

	opts, err := h.Service.FindAllEnumSelects(c.Request.Context(), language)
	if err != nil {
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(
				localizer, responses.GenericInternalServerError),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: opts,
	})
}

func (h *SelectOptionsHandler) GetFormSelects(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)

	opts, err := h.Service.FindAllFormSelects(c.Request.Context(), language)
	if err != nil {
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(
				localizer, responses.GenericInternalServerError),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: opts,
	})
}
