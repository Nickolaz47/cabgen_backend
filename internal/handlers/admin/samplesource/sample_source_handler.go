package samplesource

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

type SampleSourceService interface {
	FindAll(ctx context.Context) ([]models.SampleSource, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*models.SampleSource, error)
	FindByNameOrGroup(ctx context.Context, input, language string) (
		[]models.SampleSource, error)
	Create(ctx context.Context, input dtos.SampleSourceCreateInput) (
		*models.SampleSource, error)
	Update(ctx context.Context, ID uuid.UUID,
		input dtos.SampleSourceUpdateInput) (
		*models.SampleSource, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type AdminSampleSourceHandler struct {
	Service SampleSourceService
}

func NewAdminSampleSourceHandler(svc SampleSourceService) *AdminSampleSourceHandler {
	return &AdminSampleSourceHandler{Service: svc}
}

func (h *AdminSampleSourceHandler) GetSampleSources(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesGet, nil)
	language := translation.GetLanguageFromContext(c)

	sampleSources, err := h.Service.FindAll(c.Request.Context())
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesGetFailed,
			nil)
		code, errMsg := handlererrors.HandleSampleSourceError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSampleSourceAdminTableResponses(sampleSources, language),
	})
}

func (h *AdminSampleSourceHandler) GetSampleSourceByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesGetByID, nil)
	rawID := c.Param("sampleSourceId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesGetByIDFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	sampleSource, err := h.Service.FindByID(c.Request.Context(), id)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesGetByIDFailed,
			nil)
		code, errMsg := handlererrors.HandleSampleSourceError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSampleSourceAdminDetailResponse(sampleSource),
	})
}

func (h *AdminSampleSourceHandler) GetSampleSourcesByNameOrGroup(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesSearch, nil)
	language := translation.GetLanguageFromContext(c)
	input := utils.SanitizeQuery(c.Query("nameOrGroup"))

	var (
		sampleSources []models.SampleSource
		err           error
	)

	if input == "" {
		sampleSources, err = h.Service.FindAll(c.Request.Context())
	} else {
		sampleSources, err = h.Service.FindByNameOrGroup(
			c.Request.Context(),
			input,
			language,
		)
	}

	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesSearchFailed,
			nil)
		code, errMsg := handlererrors.HandleSampleSourceError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSampleSourceAdminTableResponses(sampleSources, language),
	})
}

func (h *AdminSampleSourceHandler) CreateSampleSource(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesCreate, nil)

	var input dtos.SampleSourceCreateInput
	if errMsg, valid := validations.Validate(c, localizer, &input); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesCreateFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if errMsg, ok := validations.ValidateTranslationMap(c, "sampleSource", input.Names); !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesCreateFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if errMsg, ok := validations.ValidateTranslationMap(c, "sampleSource", input.Groups); !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesCreateFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	sampleSource, err := h.Service.Create(c.Request.Context(), input)

	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesCreateFailed,
			nil)
		code, errMsg := handlererrors.HandleSampleSourceError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesCreate, map[string]string{"sample_source_id": sampleSource.ID.String()})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Data:    presenters.ToSampleSourceAdminDetailResponse(sampleSource),
		Message: responses.GetResponse(localizer, responses.SampleSourceCreationSuccess),
	})
}

func (h *AdminSampleSourceHandler) UpdateSampleSource(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesUpdate, nil)
	rawID := c.Param("sampleSourceId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesUpdateFailed,
			map[string]string{"sample_source_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	var input dtos.SampleSourceUpdateInput
	errMsg, ok := validations.Validate(c, localizer, &input)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesUpdateFailed,
			map[string]string{"sample_source_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if input.Names != nil {
		if errMsg, ok = validations.ValidateTranslationMap(c, "sampleSource", input.Names); !ok {
			validations.SetAuditEvent(c,
				models.AuditEventAdminSampleSourcesUpdateFailed,
				map[string]string{"sample_source_id": rawID})
			c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
			return
		}
	}

	if input.Groups != nil {
		if errMsg, ok = validations.ValidateTranslationMap(c, "sampleSource", input.Groups); !ok {
			validations.SetAuditEvent(c,
				models.AuditEventAdminSampleSourcesUpdateFailed,
				map[string]string{"sample_source_id": rawID})
			c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
			return
		}
	}

	updated, err := h.Service.Update(c.Request.Context(), id, input)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesUpdateFailed,
			map[string]string{"sample_source_id": rawID})
		code, errMsg := handlererrors.HandleSampleSourceError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesUpdate, map[string]string{"sample_source_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: presenters.ToSampleSourceAdminDetailResponse(updated),
	})
}

func (h *AdminSampleSourceHandler) DeleteSampleSource(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesDelete, nil)
	rawID := c.Param("sampleSourceId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesDeleteFailed,
			map[string]string{"sample_source_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err := h.Service.Delete(c.Request.Context(), id); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminSampleSourcesDeleteFailed,
			map[string]string{"sample_source_id": rawID})
		code, errMsg := handlererrors.HandleSampleSourceError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminSampleSourcesDelete, map[string]string{"sample_source_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.SampleSourceDeleted),
	})
}
