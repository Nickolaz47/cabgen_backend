package audit

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/gin-gonic/gin"
)

type AuditService interface {
	FindAll(ctx context.Context, auditFilter dtos.AuditFilter) (
		[]models.Audit, error)
	FindAuditSelectOptions(ctx context.Context) ([]models.User, error)
}

type AdminAuditHandler struct {
	Service AuditService
}

func NewAdminAuditHandler(svc AuditService) *AdminAuditHandler {
	return &AdminAuditHandler{
		Service: svc,
	}
}

func (h *AdminAuditHandler) GetAuditSelectOptions(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)

	users, err := h.Service.FindAuditSelectOptions(c.Request.Context())
	if err != nil {
		code, errMsg := handlererrors.HandleAuditError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToAuditSelectOptionsResponse(users),
	})
}

func (h *AdminAuditHandler) GetAuditLogs(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	var filter dtos.AuditFilter

	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	auditLogs, err := h.Service.FindAll(c.Request.Context(), filter)
	if err != nil {
		code, errMsg := handlererrors.HandleAuditError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToAuditResponses(auditLogs),
	})
}
