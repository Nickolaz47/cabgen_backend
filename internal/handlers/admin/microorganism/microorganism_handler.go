package microorganism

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

type MicroorganismService interface {
	FindAll(ctx context.Context) ([]models.Microorganism, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.Microorganism, error)
	FindBySpecies(ctx context.Context, species, language string) (
		[]models.Microorganism, error)
	Create(ctx context.Context, input dtos.MicroorganismCreateInput) (
		*models.Microorganism, error)
	Update(ctx context.Context, ID uuid.UUID,
		input dtos.MicroorganismUpdateInput) (
		*models.Microorganism, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type AdminMicroorganismHandler struct {
	Service MicroorganismService
}

func NewAdminMicroorganismHandler(svc MicroorganismService) *AdminMicroorganismHandler {
	return &AdminMicroorganismHandler{
		Service: svc,
	}
}

func (h *AdminMicroorganismHandler) GetMicroorganisms(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsGet, nil)
	language := translation.GetLanguageFromContext(c)

	micros, err := h.Service.FindAll(c.Request.Context())
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsGetFailed,
			nil)
		code, errMsg := handlererrors.HandleMicroorganismError(err)
		c.JSON(
			code, responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK,
		responses.APIResponse{
			Data: presenters.ToMicroorganismAdminTableResponses(micros, language),
		})
}

func (h *AdminMicroorganismHandler) GetMicroorganismByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsGetByID, nil)
	rawID := c.Param("microorganismId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsGetByIDFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	micro, err := h.Service.FindByID(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsGetByIDFailed,
			nil)
		code, errMsg := handlererrors.HandleMicroorganismError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			},
		)
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToMicroorganismAdminDetailResponse(micro),
	})
}

func (h *AdminMicroorganismHandler) GetMicroorganismBySpecies(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsSearch, nil)
	language := translation.GetLanguageFromContext(c)

	species := utils.SanitizeQuery(c.Query("species"))

	var (
		micros []models.Microorganism
		err    error
	)

	if species == "" {
		micros, err = h.Service.FindAll(c.Request.Context())
	} else {
		micros, err = h.Service.FindBySpecies(
			c.Request.Context(), species, language,
		)
	}

	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsSearchFailed,
			nil)
		code, errMsg := handlererrors.HandleMicroorganismError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			},
		)
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToMicroorganismAdminTableResponses(micros, language),
	})
}

func (h *AdminMicroorganismHandler) CreateMicroorganism(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsCreate, nil)

	var newMicro dtos.MicroorganismCreateInput

	if errMsg, valid := validations.Validate(c, localizer, &newMicro); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsCreateFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if !newMicro.Taxon.IsValid() {
		validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsCreateFailed, nil)
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.MicroorganismInvalidTaxon),
			})
		return
	}

	errMsg, ok := validations.ValidateTranslationMap(
		c, "microorganism", newMicro.Variety)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	micro, err := h.Service.Create(c.Request.Context(), newMicro)

	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsCreateFailed, nil)
		code, errMsg := handlererrors.HandleMicroorganismError(err)
		c.JSON(code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsCreate, map[string]string{"microorganism_id": micro.ID.String()})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Data: presenters.ToMicroorganismAdminDetailResponse(micro),
		Message: responses.GetResponse(localizer,
			responses.MicroorganismCreationSuccess),
	})
}

func (h *AdminMicroorganismHandler) UpdateMicroorganism(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsUpdate, nil)
	rawID := c.Param("microorganismId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsUpdateFailed,
			map[string]string{"microorganism_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	var microUpdateInput dtos.MicroorganismUpdateInput
	errMsg, ok := validations.Validate(c, localizer, &microUpdateInput)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsUpdateFailed,
			map[string]string{"microorganism_id": rawID})
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: errMsg,
			})
		return
	}

	if microUpdateInput.Taxon != nil {
		ok = microUpdateInput.Taxon.IsValid()
	}
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsUpdateFailed, map[string]string{"microorganism_id": rawID})
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: responses.GetResponse(localizer,
					responses.MicroorganismInvalidTaxon),
			})
		return
	}

	if microUpdateInput.Variety != nil {
		errMsg, ok = validations.ValidateTranslationMap(
			c, "microorganism", microUpdateInput.Variety)
	}
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsUpdateFailed, map[string]string{"microorganism_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	microUpdated, err := h.Service.Update(c.Request.Context(), id,
		microUpdateInput)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsUpdateFailed, map[string]string{"microorganism_id": rawID})
		code, errMsg := handlererrors.HandleMicroorganismError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsDelete, map[string]string{"microorganism_id": rawID})

	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsUpdate, map[string]string{"microorganism_id": rawID})

	c.JSON(http.StatusOK,
		responses.APIResponse{
			Data: presenters.ToMicroorganismAdminDetailResponse(microUpdated),
		})
}

func (h *AdminMicroorganismHandler) DeleteMicroorganism(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminMicroorganismsDelete, nil)
	rawID := c.Param("microorganismId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsDeleteFailed,
			map[string]string{"microorganism_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err = h.Service.Delete(c.Request.Context(), id); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminMicroorganismsDeleteFailed,
			map[string]string{"microorganism_id": rawID})
		code, errMsg := handlererrors.HandleMicroorganismError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(
		http.StatusOK,
		responses.APIResponse{Message: responses.GetResponse(
			localizer, responses.MicroorganismDeleted,
		)},
	)
}
