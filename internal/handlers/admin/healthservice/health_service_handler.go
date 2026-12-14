package healthservice

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type HealthServiceService interface {
	FindAll(ctx context.Context) ([]models.HealthService, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.HealthService, error)
	FindByName(ctx context.Context, name string) ([]models.HealthService, error)
	Create(ctx context.Context, input dtos.HealthServiceCreateInput) (
		*models.HealthService, error)
	Update(ctx context.Context, ID uuid.UUID,
		input dtos.HealthServiceUpdateInput) (
		*models.HealthService, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type AdminHealthServiceHandler struct {
	Service HealthServiceService
}

func NewAdminHealthServiceHandler(
	svc HealthServiceService) *AdminHealthServiceHandler {
	return &AdminHealthServiceHandler{
		Service: svc,
	}
}

func (h *AdminHealthServiceHandler) GetAllHealthServices(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesGet, nil)

	healthServices, err := h.Service.FindAll(c.Request.Context())
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesGetFailed,
			nil)
		code, errMsg := handlererrors.HandleHealthServiceError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToHealthServiceAdminTableResponses(healthServices),
	})
}

func (h *AdminHealthServiceHandler) GetHealthServiceByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesGetByID, nil)
	rawID := c.Param("healthServiceId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesGetByIDFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	healthService, err := h.Service.FindByID(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesGetByIDFailed,
			nil)
		code, errMsg := handlererrors.HandleHealthServiceError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToHealthServiceAdminTableResponse(healthService),
	})
}

func (h *AdminHealthServiceHandler) GetHealthServicesByName(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesSearch, nil)
	name := utils.SanitizeQuery(c.Query("name"))

	var (
		healthServices []models.HealthService
		err            error
	)

	if name == "" {
		healthServices, err = h.Service.FindAll(c.Request.Context())
	} else {
		healthServices, err = h.Service.FindByName(c.Request.Context(), name)
	}

	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesSearchFailed,
			nil)
		code, errMsg := handlererrors.HandleHealthServiceError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToHealthServiceAdminTableResponses(healthServices),
	})
}

func (h *AdminHealthServiceHandler) CreateHealthService(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesCreate, nil)
	var newHealthService dtos.HealthServiceCreateInput

	if errMsg, valid := validations.Validate(c, localizer,
		&newHealthService); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesCreateFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if !newHealthService.Type.IsValid() {
		validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesCreateFailed, nil)
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: responses.GetResponse(
					localizer, responses.HealthServiceInvalidType),
			})
		return
	}

	healthService, err := h.Service.Create(
		c.Request.Context(), newHealthService)

	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesCreateFailed, nil)
		code, errMsg := handlererrors.HandleHealthServiceError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			},
		)
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesCreate, map[string]string{"health_service_id": healthService.ID.String()})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Data: presenters.ToHealthServiceAdminTableResponse(healthService),
		Message: responses.GetResponse(
			localizer,
			responses.HealthServiceCreationSuccess),
	})
}

func (h *AdminHealthServiceHandler) UpdateHealthService(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesUpdate, nil)
	rawID := c.Param("healthServiceId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesUpdateFailed,
			map[string]string{"health_service_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	var healthServiceUpdateInput dtos.HealthServiceUpdateInput
	errMsg, ok := validations.Validate(c, localizer, &healthServiceUpdateInput)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesUpdateFailed, map[string]string{"health_service_id": rawID})
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: errMsg,
			})
		return
	}

	if healthServiceUpdateInput.Type != nil &&
		!healthServiceUpdateInput.Type.IsValid() {
		validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesUpdateFailed, map[string]string{"health_service_id": rawID})
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: responses.GetResponse(
					localizer, responses.HealthServiceInvalidType),
			})
		return
	}

	healthServiceUpdated, err := h.Service.Update(
		c.Request.Context(), id, healthServiceUpdateInput)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesUpdateFailed, map[string]string{"health_service_id": rawID})
		code, errMsg := handlererrors.HandleHealthServiceError(err)
		c.JSON(code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesUpdate, map[string]string{"health_service_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToHealthServiceAdminTableResponse(healthServiceUpdated),
	})
}

func (h *AdminHealthServiceHandler) DeleteHealthService(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesDelete, nil)
	rawID := c.Param("healthServiceId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesDeleteFailed,
			map[string]string{"health_service_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err := h.Service.Delete(c.Request.Context(), id); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminHealthServicesDeleteFailed,
			map[string]string{"health_service_id": rawID})
		code, errMsg := handlererrors.HandleHealthServiceError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			},
		)
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminHealthServicesDelete, map[string]string{"health_service_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(
			localizer, responses.HealthServiceDeleted),
	})
}
