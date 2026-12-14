package user

import (
	"context"
	"net/http"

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

type AdminUserService interface {
	Find(ctx context.Context, filter dtos.AdminUserFilter,
		offset int) ([]models.User, int, error)
	FindAllUsernames(ctx context.Context) ([]string, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.User, error)
	Create(ctx context.Context, input dtos.AdminUserCreateInput,
		adminName, language string) (*models.User, error)
	Update(ctx context.Context, ID uuid.UUID,
		input dtos.AdminUserUpdateInput) (*models.User, error)
	ActivateUser(ctx context.Context, ID uuid.UUID, adminName string) error
	DeactivateUser(ctx context.Context, ID uuid.UUID) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type AdminUserHandler struct {
	Service AdminUserService
}

func NewAdminUserHandler(svc AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{Service: svc}
}

func (h *AdminUserHandler) GetUsers(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersGet, nil)
	language := translation.GetLanguageFromContext(c)

	var filter dtos.AdminUserFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersGetFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	page, ok := validations.GetPage(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersGetFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	offset := (page - 1) * validations.ListPageLimit

	users, pages, err := h.Service.Find(c.Request.Context(), filter, offset)
	if err != nil {
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToAdminUserResponses(users, language), TotalPages: &pages})
}

func (h *AdminUserHandler) GetUsernames(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersGetUsernames, nil)

	usernames, err := h.Service.FindAllUsernames(c.Request.Context())
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersGetUsernamesFailed, nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: usernames,
	})
}

func (h *AdminUserHandler) GetUserByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersGetByID, nil)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("userId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersGetByIDFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	user, err := h.Service.FindByID(c.Request.Context(), id)
	if err != nil {
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToAdminUserResponse(user, language),
	})
}

func (h *AdminUserHandler) CreateUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersCreate, nil)
	language := translation.GetLanguageFromContext(c)

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersCreateFailed, nil)
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	var newUser dtos.AdminUserCreateInput
	if errMsg, valid := validations.Validate(c, localizer, &newUser); !valid {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if !newUser.UserRole.IsValid() {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersCreateFailed, nil)
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, responses.InvalidUserRoleError)},
		)
		return
	}

	createdUser, err := h.Service.Create(c.Request.Context(), newUser, userToken.Username, language)

	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersCreateFailed, nil)
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminUsersCreate, map[string]string{"user_id": createdUser.ID.String()})
	c.JSON(http.StatusCreated,
		responses.APIResponse{
			Data:    presenters.ToAdminUserResponse(createdUser, language),
			Message: responses.GetResponse(localizer, responses.AdminRegisterSuccess),
		},
	)
}

func (h *AdminUserHandler) UpdateUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersUpdate, nil)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("userId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersUpdateFailed,
			map[string]string{"user_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	var updateInput dtos.AdminUserUpdateInput
	if errMsg, valid := validations.Validate(c, localizer, &updateInput); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersUpdateFailed,
			map[string]string{"user_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if updateInput.UserRole != nil {
		if !updateInput.UserRole.IsValid() {
			validations.SetAuditEvent(c, models.AuditEventAdminUsersUpdateFailed, map[string]string{"user_id": rawID})
			c.JSON(http.StatusBadRequest,
				responses.APIResponse{Error: responses.GetResponse(localizer, responses.InvalidUserRoleError)},
			)
			return
		}
	}

	updateUser, err := h.Service.Update(c.Request.Context(), id, updateInput)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminUsersUpdateFailed, map[string]string{"user_id": rawID})
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminUsersUpdate, map[string]string{"user_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToAdminUserResponse(updateUser, language),
	})
}

func (h *AdminUserHandler) ActivateUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersActivate, nil)
	rawID := c.Param("userId")

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersActivateFailed,
			map[string]string{"user_id": rawID})
		c.JSON(http.StatusUnauthorized,
			responses.APIResponse{Error: responses.GetResponse(localizer,
				responses.UnauthorizedError)})
		return
	}

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersActivateFailed,
			map[string]string{"user_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err := h.Service.ActivateUser(c.Request.Context(), id, userToken.Username); err != nil {
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminUsersActivate, map[string]string{"user_id": rawID})

	c.JSON(http.StatusNoContent, nil)
}

func (h *AdminUserHandler) DeactivateUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersDeactivate, nil)
	rawID := c.Param("userId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersDeactivateFailed,
			map[string]string{"user_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err := h.Service.DeactivateUser(c.Request.Context(), id); err != nil {
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *AdminUserHandler) DeleteUser(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminUsersDelete, nil)
	rawID := c.Param("userId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminUsersDeleteFailed,
			map[string]string{"user_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err := h.Service.Delete(c.Request.Context(), id); err != nil {
		code, errMsg := handlererrors.HandleUserError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminUsersDelete, map[string]string{"user_id": rawID})

	c.JSON(http.StatusOK,
		responses.APIResponse{Message: responses.GetResponse(
			localizer, responses.UserDeleted)},
	)
}
