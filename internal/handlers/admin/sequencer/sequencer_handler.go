package sequencer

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

type SequencerService interface {
	FindAll(ctx context.Context) ([]models.Sequencer, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.Sequencer, error)
	FindByBrandOrModel(ctx context.Context, input string) (
		[]models.Sequencer, error)
	Create(ctx context.Context, input dtos.SequencerCreateInput) (
		*models.Sequencer, error)
	Update(ctx context.Context, ID uuid.UUID, input dtos.SequencerUpdateInput) (
		*models.Sequencer, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type AdminSequencerHandler struct {
	Service SequencerService
}

func NewAdminSequencerHandler(svc SequencerService) *AdminSequencerHandler {
	return &AdminSequencerHandler{Service: svc}
}

func (h *AdminSequencerHandler) GetSequencers(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSequencersGet, nil)

	sequencers, err := h.Service.FindAll(c.Request.Context())
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminSequencersGetFailed, nil)
		code, errMsg := handlererrors.HandleSequencerError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSequencerAdminTableResponses(sequencers),
	})
}

func (h *AdminSequencerHandler) GetSequencerByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSequencersGetByID, nil)
	rawID := c.Param("sequencerId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersGetByIDFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	sequencer, err := h.Service.FindByID(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersGetByIDFailed,
			nil)
		code, errMsg := handlererrors.HandleSequencerError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSequencerAdminTableResponse(sequencer),
	})
}

func (h *AdminSequencerHandler) GetSequencersByBrandOrModel(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSequencersSearch, nil)
	brandOrModel := utils.SanitizeQuery(c.Query("brandOrModel"))

	var (
		sequencers []models.Sequencer
		err        error
	)

	if brandOrModel == "" {
		sequencers, err = h.Service.FindAll(c.Request.Context())
	} else {
		sequencers, err = h.Service.FindByBrandOrModel(c.Request.Context(), brandOrModel)
	}

	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersSearchFailed,
			nil)
		code, errMsg := handlererrors.HandleSequencerError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSequencerAdminTableResponses(sequencers),
	})
}

func (h *AdminSequencerHandler) CreateSequencer(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSequencersCreate, nil)

	var newSequencer dtos.SequencerCreateInput
	if errMsg, valid := validations.Validate(c, localizer, &newSequencer); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersCreateFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	sequencer, err := h.Service.Create(c.Request.Context(), newSequencer)

	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminSequencersCreateFailed, nil)
		code, errMsg := handlererrors.HandleSequencerError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminSequencersCreate, map[string]string{"sequencer_id": sequencer.ID.String()})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.SequencerCreationSuccess),
		Data:    presenters.ToSequencerAdminTableResponse(sequencer),
	})
}

func (h *AdminSequencerHandler) UpdateSequencer(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSequencersUpdate, nil)
	rawID := c.Param("sequencerId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersUpdateFailed,
			map[string]string{"sequencer_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	var sequencerUpdateInput dtos.SequencerUpdateInput
	errMsg, ok := validations.Validate(c, localizer, &sequencerUpdateInput)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersUpdateFailed,
			map[string]string{"sequencer_id": rawID})
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: errMsg,
			})
		return
	}

	sequencerUpdated, err := h.Service.Update(c.Request.Context(), id, sequencerUpdateInput)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminSequencersUpdateFailed, map[string]string{"sequencer_id": rawID})
		code, errMsg := handlererrors.HandleSequencerError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminSequencersUpdate, map[string]string{"sequencer_id": rawID})
	validations.SetAuditEvent(c, models.AuditEventAdminSequencersUpdate, map[string]string{"sequencer_id": rawID})
	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSequencerAdminTableResponse(sequencerUpdated),
	})
}

func (h *AdminSequencerHandler) DeleteSequencer(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSequencersDelete, nil)
	rawID := c.Param("sequencerId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersDeleteFailed,
			map[string]string{"sequencer_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err := h.Service.Delete(c.Request.Context(), id); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSequencersDeleteFailed,
			map[string]string{"sequencer_id": rawID})
		code, errMsg := handlererrors.HandleSequencerError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminSequencersDelete, map[string]string{"sequencer_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.SequencerDeleted),
	})
}
