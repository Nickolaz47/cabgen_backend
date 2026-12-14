package user

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserService interface {
	FindByID(ctx context.Context, ID uuid.UUID) (*models.User, error)
	Update(ctx context.Context, ID uuid.UUID,
		input dtos.UserUpdateInput) (*models.User, error)
	Delete(ctx context.Context, ID uuid.UUID) error
	UpdatePassword(ctx context.Context, ID uuid.UUID,
		input dtos.UpdatePasswordInput) error
	RequestEmailUpdate(ctx context.Context, ID uuid.UUID,
		input dtos.RequestEmailUpdateInput) error
	ConfirmEmailUpdate(ctx context.Context, ID uuid.UUID,
		input dtos.ConfirmEmailUpdateInput) error
}

type UserHandler struct {
	Service    UserService
	AuthConfig auth.Config
}

func NewUserHandler(svc UserService,
	authCfg auth.Config) *UserHandler {
	return &UserHandler{Service: svc, AuthConfig: authCfg}
}

func (h *UserHandler) GetOwnUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventUsersGet, nil)
	language := translation.GetLanguageFromContext(c)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventUsersGetFailed, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	user, err := h.Service.FindByID(c.Request.Context(), userToken.ID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventUsersGetFailed, nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToUserResponse(user, language),
	})
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventUsersUpdate, nil)
	language := translation.GetLanguageFromContext(c)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventUsersUpdateFailed, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	var updateUser dtos.UserUpdateInput
	if errMsg, valid := validations.Validate(c, localizer, &updateUser); !valid {
		validations.SetAuditEvent(c, models.AuditEventUsersUpdateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	updatedUser, err := h.Service.Update(c.Request.Context(), userToken.ID,
		updateUser)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventUsersUpdateFailed, nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToUserResponse(updatedUser, language),
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventUsersDelete, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventUsersDeleteFailed, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	if err := h.Service.Delete(c.Request.Context(), userToken.ID); err != nil {
		validations.SetAuditEvent(c, models.AuditEventUsersDeleteFailed, nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	accessCookie := h.AuthConfig.DeleteCookie(auth.Access, "/")
	refreshCookie := h.AuthConfig.DeleteCookie(auth.Refresh,
		"/api/auth/refresh")
	http.SetCookie(c.Writer, accessCookie)
	http.SetCookie(c.Writer, refreshCookie)

	c.JSON(http.StatusOK,
		responses.APIResponse{Message: responses.GetResponse(
			localizer, responses.UserSelfDeleted)},
	)
}

func (h *UserHandler) UpdatePassword(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventUsersUpdatePassword, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventUsersUpdatePasswordFailed, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	var input dtos.UpdatePasswordInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c, models.AuditEventUsersUpdatePasswordFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if err := h.Service.UpdatePassword(c.Request.Context(),
		userToken.ID, input); err != nil {
		validations.SetAuditEvent(c, models.AuditEventUsersUpdatePasswordFailed,
			nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK,
		responses.APIResponse{Message: responses.GetResponse(
			localizer, responses.UpdatePasswordSuccess)},
	)
}

func (h *UserHandler) RequestEmailUpdate(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventUsersRequestEmailUpdate, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventUsersRequestEmailUpdateFailed,
			nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	var input dtos.RequestEmailUpdateInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventUsersRequestEmailUpdateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if err := h.Service.RequestEmailUpdate(c.Request.Context(),
		userToken.ID, input); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventUsersRequestEmailUpdateFailed, nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK,
		responses.APIResponse{Message: responses.GetResponse(
			localizer, responses.RequestEmailUpdateSuccess)},
	)
}

func (h *UserHandler) ConfirmEmailUpdate(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventUsersConfirmEmailUpdate, nil)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventUsersConfirmEmailUpdateFailed,
			nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	var input dtos.ConfirmEmailUpdateInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventUsersConfirmEmailUpdateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if err := h.Service.ConfirmEmailUpdate(c.Request.Context(),
		userToken.ID, input); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventUsersConfirmEmailUpdateFailed, nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK,
		responses.APIResponse{Message: responses.GetResponse(
			localizer, responses.ConfirmEmailUpdateSuccess)},
	)
}
