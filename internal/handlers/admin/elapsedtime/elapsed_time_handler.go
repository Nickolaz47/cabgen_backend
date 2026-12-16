package elapsedtime

import (
	"context"
	"net/http"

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

type ElapsedTimeService interface {
	FindAll(ctx context.Context) ([]models.ElapsedTime, error)
	FindByStep(ctx context.Context,
		step models.AnalysisStep) ([]models.ElapsedTime, error)
	FindByAnalysisID(ctx context.Context,
		analysisID uuid.UUID) ([]models.ElapsedTime, error)
	FindByID(ctx context.Context,
		id uuid.UUID) (*models.ElapsedTime, error)
	GetTotalByAnalysisID(ctx context.Context,
		analysisID uuid.UUID) (int64, error)
	GetStatsByStep(ctx context.Context,
		step models.AnalysisStep) ([]models.StepElapsedTime, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type AdminElapsedTimeHandler struct {
	Service ElapsedTimeService
}

func NewAdminElapsedTimeHandler(
	service ElapsedTimeService) *AdminElapsedTimeHandler {
	return &AdminElapsedTimeHandler{
		Service: service,
	}
}

func (h *AdminElapsedTimeHandler) GetElapsedTimes(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminElapsedTimesGet, nil)

	elapsedTimes, err := h.Service.FindAll(c.Request.Context())
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminElapsedTimesGetFailed, nil)
		code, errMsg := handlererrors.HandleElapsedTimeError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToElapsedTimeResponses(elapsedTimes),
	})
}

func (h *AdminElapsedTimeHandler) GetElapsedTimesByStep(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	step := utils.SanitizeQuery(c.Query("step"))

	var metadata map[string]string
	if step != "" {
		metadata = map[string]string{"step": step}
	}
	validations.SetAuditEvent(c, models.AuditEventAdminElapsedTimesGetByStep, metadata)

	elapsedTimes, err := h.Service.FindByStep(
		c.Request.Context(), models.AnalysisStep(step))
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetByStepFailed, metadata)
		code, errMsg := handlererrors.HandleElapsedTimeError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToElapsedTimeResponses(elapsedTimes),
	})
}

func (h *AdminElapsedTimeHandler) GetElapsedTimesByAnalysisID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("analysisId")
	metadata := map[string]string{"analysis_id": rawID}
	validations.SetAuditEvent(c,
		models.AuditEventAdminElapsedTimesGetByAnalysisID, metadata)

	analysisID, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetByAnalysisIDFailed, metadata)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	elapsedTimes, err := h.Service.FindByAnalysisID(c.Request.Context(), analysisID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetByAnalysisIDFailed, metadata)
		code, errMsg := handlererrors.HandleElapsedTimeError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToElapsedTimeResponses(elapsedTimes),
	})
}

func (h *AdminElapsedTimeHandler) GetElapsedTimeByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("elapsedTimeId")
	metadata := map[string]string{"elapsed_time_id": rawID}
	validations.SetAuditEvent(c, models.AuditEventAdminElapsedTimesGetByID, metadata)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetByIDFailed, metadata)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	elapsedTime, err := h.Service.FindByID(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetByIDFailed, metadata)
		code, errMsg := handlererrors.HandleElapsedTimeError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToElapsedTimeResponse(elapsedTime),
	})
}

func (h *AdminElapsedTimeHandler) GetTotalElapsedTimeByAnalysisID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("analysisId")
	metadata := map[string]string{"analysis_id": rawID}
	validations.SetAuditEvent(c,
		models.AuditEventAdminElapsedTimesGetTotal, metadata)

	analysisID, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetTotalFailed, metadata)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	total, err := h.Service.GetTotalByAnalysisID(c.Request.Context(), analysisID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetTotalFailed, metadata)
		code, errMsg := handlererrors.HandleElapsedTimeError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToTotalElapsedTimeResponse(analysisID, total),
	})
}

func (h *AdminElapsedTimeHandler) GetElapsedTimeStatsByStep(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	step := utils.SanitizeQuery(c.Query("step"))

	var metadata map[string]string
	if step != "" {
		metadata = map[string]string{"step": step}
	}
	validations.SetAuditEvent(c, models.AuditEventAdminElapsedTimesGetStats, metadata)

	stats, err := h.Service.GetStatsByStep(
		c.Request.Context(), models.AnalysisStep(step))
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesGetStatsFailed, metadata)
		code, errMsg := handlererrors.HandleElapsedTimeError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToStepElapsedTimeResponses(stats),
	})
}

func (h *AdminElapsedTimeHandler) DeleteElapsedTime(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("elapsedTimeId")
	metadata := map[string]string{"elapsed_time_id": rawID}
	validations.SetAuditEvent(c, models.AuditEventAdminElapsedTimesDelete, metadata)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesDeleteFailed, metadata)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err := h.Service.Delete(c.Request.Context(), id); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminElapsedTimesDeleteFailed, metadata)
		code, errMsg := handlererrors.HandleElapsedTimeError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.ElapsedTimeDeleted),
	})
}
