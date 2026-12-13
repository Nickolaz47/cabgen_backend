package email

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminEmailService interface {
	SendToUser(ctx context.Context, userID uuid.UUID,
		input dtos.AdminSendEmailInput) error
	SendToAllUsers(ctx context.Context, input dtos.AdminSendEmailInput) error
	SendDirect(ctx context.Context, input dtos.AdminDirectEmailInput,
		language string) error
}

type AdminEmailHandler struct {
	Service AdminEmailService
}

func NewAdminEmailHandler(svc AdminEmailService) *AdminEmailHandler {
	return &AdminEmailHandler{Service: svc}
}

func (h *AdminEmailHandler) SendToUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersSendEmail, nil)

	rawID := c.Param("userId")
	userID, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersSendEmailFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	var input dtos.AdminSendEmailInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersSendEmailFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if err := h.Service.SendToUser(c.Request.Context(), userID, input); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersSendEmailFailed,
			map[string]string{"user_id": userID.String()})
		code, errMsg := handlererrors.HandleAdminEmailError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminUsersSendEmail,
		map[string]string{"user_id": userID.String()})
	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer,
			responses.AdminSendEmailSuccess),
	})
}

func (h *AdminEmailHandler) BroadcastEmail(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersBroadcastEmail, nil)

	var input dtos.AdminSendEmailInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersBroadcastEmailFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if err := h.Service.SendToAllUsers(c.Request.Context(), input); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersBroadcastEmailFailed, nil)
		code, errMsg := handlererrors.HandleAdminEmailError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminUsersBroadcastEmail,
		map[string]string{"recipient": "all_users"})
	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer,
			responses.AdminBroadcastEmailSuccess),
	})
}

func (h *AdminEmailHandler) SendDirect(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	language := translation.GetLanguageFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminEmailsSend, nil)

	var input dtos.AdminDirectEmailInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminEmailsSendFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if err := h.Service.SendDirect(c.Request.Context(), input, language); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminEmailsSendFailed,
			map[string]string{"email": input.Email})
		code, errMsg := handlererrors.HandleAdminEmailError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminEmailsSend,
		map[string]string{"email": input.Email})
	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer,
			responses.AdminSendEmailSuccess),
	})
}
