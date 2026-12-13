package auth

import (
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
)

type AuthService interface{}

type AuthHandler struct {
	Service AuthService
}

func NewAuthHandler(svc AuthService) *AuthHandler {
	return &AuthHandler{Service: svc}
}

func (h *AuthHandler) Me(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventMe, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventMeFailed, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	meResponse := models.MeResponse{
		ID:       userToken.ID,
		Username: userToken.Username,
		UserRole: userToken.UserRole,
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: meResponse,
	})
}
