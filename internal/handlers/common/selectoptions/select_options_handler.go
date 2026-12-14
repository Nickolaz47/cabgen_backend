package selectoptions

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type SelectOptionsService interface {
	FindAllFormSelects(ctx context.Context) (*models.FormSelects, error)
}

type SelectOptionsHandler struct {
	Service SelectOptionsService
}

func NewSelectOptionsHandler(
	svc SelectOptionsService) *SelectOptionsHandler {
	return &SelectOptionsHandler{Service: svc}
}

func (h *SelectOptionsHandler) GetEnumSelects(c *gin.Context) {
	language := translation.GetLanguageFromContext(c)

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToEnumSelectsResponse(language),
	})
}

func (h *SelectOptionsHandler) GetFormSelects(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)

	opts, err := h.Service.FindAllFormSelects(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(
				localizer, responses.GenericInternalServerError),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToFormSelectsResponse(opts, language),
	})
}
