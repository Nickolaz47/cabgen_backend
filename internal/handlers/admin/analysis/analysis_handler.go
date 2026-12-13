package analysis

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AnalysisService interface {
	FindAll(ctx context.Context, userID uuid.UUID, filter dtos.AnalysisFilter,
		offset int, language string) ([]models.AnalysisResponse, int, error)
	FindByID(ctx context.Context, analysisID, userID uuid.UUID,
		language string) (*models.AnalysisResponse, error)
	Create(ctx context.Context, input dtos.AnalysisCreateDTO,
		language string) (*models.AnalysisResponse, error)
	CreateBatch(ctx context.Context, input dtos.AnalysisCreateBatchDTO,
		language string) ([]models.AnalysisResponse, error)
	Update(ctx context.Context, analysisID uuid.UUID,
		input dtos.AdminAnalysisUpdateInput,
		language string) (*models.AnalysisResponse, error)
	Delete(ctx context.Context, analysisID, userID uuid.UUID) error
	DownloadZip(ctx context.Context, analysisID, userID uuid.UUID) (string, error)
	DownloadBatchTSV(ctx context.Context, analysisIDs []uuid.UUID,
		userID uuid.UUID, language string) ([]models.AnalysisResponse, error)
	DownloadDashboardTSV(ctx context.Context) ([]models.Analysis, error)
}

type AdminAnalysisHandler struct {
	Service AnalysisService
}

func NewAdminAnalysisHandler(svc AnalysisService,
) *AdminAnalysisHandler {
	return &AdminAnalysisHandler{
		Service: svc,
	}
}

func (h *AdminAnalysisHandler) GetAnalyses(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGet, nil)
	language := translation.GetLanguageFromContext(c)

	var filter dtos.AnalysisFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	page, ok := validations.GetPage(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	offset := (page - 1) * validations.ListPageLimit

	analyses, pages, err := h.Service.FindAll(c.Request.Context(), uuid.Nil,
		filter, offset, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFailed, nil)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: analyses, TotalPages: &pages})
}

func (h *AdminAnalysisHandler) GetAnalysisByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetByID, nil)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("analysisId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetByIDFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	analysis, err := h.Service.FindByID(c.Request.Context(), id, uuid.Nil, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetByIDFailed, nil)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetByID, map[string]string{
		"analysis_id":   analysis.ID.String(),
		"sample_id":     analysis.SampleID.String(),
		"analysis_type": string(analysis.Type),
	})

	c.JSON(http.StatusOK, responses.APIResponse{Data: analysis})
}

func (h *AdminAnalysisHandler) GetAnalysisFastQCByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFastQCReport, nil)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("analysisId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		handlererrors.RespondHTMLError(c, http.StatusBadRequest,
			responses.GetResponse(localizer, responses.InvalidURLID))
		return
	}

	analysis, err := h.Service.FindByID(c.Request.Context(), id, uuid.Nil, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		code, errMsg := handlererrors.HandleAnalysisError(err)
		handlererrors.RespondHTMLError(c, code,
			responses.GetResponse(localizer, errMsg))
		return
	}

	var htmlPath *string
	switch c.Param("fastqcReport") {
	case "fastqc1":
		htmlPath = analysis.FastQC1
	case "fastqc2":
		htmlPath = analysis.FastQC2
	default:
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		handlererrors.RespondHTMLError(c, http.StatusNotFound,
			responses.GetResponse(localizer,
				responses.AnalysisInvalidFastQCReport))
		return
	}

	if htmlPath == nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		handlererrors.RespondHTMLError(c, http.StatusNotFound,
			responses.GetResponse(localizer,
				responses.AnalysisFastQCReportNotAvailable))
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesGetFastQCReport,
		map[string]string{
			"analysis_id": analysis.ID.String(),
			"sample_id":   analysis.SampleID.String(),
		})

	c.File(*htmlPath)
}

func (h *AdminAnalysisHandler) CreateAnalysis(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesCreate, nil)
	language := translation.GetLanguageFromContext(c)

	var newAnalysis dtos.AdminAnalysisCreateInput
	if errMsg, valid := validations.Validate(c, localizer, &newAnalysis); !valid {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if !newAnalysis.Type.IsValid() {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.AnalysisInvalidType),
		})
		return
	}

	payload := dtos.AnalysisCreateDTO(newAnalysis)
	analysis, err := h.Service.Create(c.Request.Context(), payload, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminAnalysesCreateFailed, map[string]string{
			"sample_id":     newAnalysis.SampleID.String(),
			"analysis_type": string(newAnalysis.Type),
		})
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponseWithData(localizer, errMsg,
				map[string]any{"Param": apperrors.MaxAnalysesPerSample}),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesCreate, map[string]string{
		"analysis_id":   analysis.ID.String(),
		"sample_id":     analysis.SampleID.String(),
		"analysis_type": string(analysis.Type),
	})

	c.JSON(http.StatusCreated, responses.APIResponse{
		Data: analysis,
		Message: responses.GetResponse(localizer,
			responses.AnalysisCreationSuccess),
	})
}

func (h *AdminAnalysisHandler) CreateAnalyses(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesCreateBatch, nil)
	language := translation.GetLanguageFromContext(c)

	var newAnalyses dtos.AdminAnalysisCreateBatchInput
	if errMsg, valid := validations.Validate(c, localizer, &newAnalyses); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesCreateBatchFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if !newAnalyses.Type.IsValid() {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesCreateBatchFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.AnalysisInvalidType),
		})
		return
	}

	sampleIDs := make([]string, len(newAnalyses.SampleIDs))
	for i, sampleID := range newAnalyses.SampleIDs {
		sampleIDs[i] = sampleID.String()
	}

	payload := dtos.AnalysisCreateBatchDTO{
		Type:      newAnalyses.Type,
		SampleIDs: newAnalyses.SampleIDs,
		UserID:    newAnalyses.UserID,
	}
	analyses, err := h.Service.CreateBatch(c.Request.Context(), payload,
		language)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesCreateBatchFailed,
			map[string]string{
				"user_id":       newAnalyses.UserID.String(),
				"analysis_type": string(newAnalyses.Type),
				"sample_ids":    strings.Join(sampleIDs, ","),
			})
		code, errMsg, data := handlererrors.HandleAnalysisBatchError(err)
		if data == nil {
			c.JSON(code, responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
			return
		}

		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponseWithData(localizer, errMsg, data),
		})
		return
	}

	analysisIDs := make([]string, len(analyses))
	for i, analysis := range analyses {
		analysisIDs[i] = analysis.ID.String()
	}

	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesCreateBatch,
		map[string]string{
			"user_id":       newAnalyses.UserID.String(),
			"analysis_type": string(newAnalyses.Type),
			"sample_ids":    strings.Join(sampleIDs, ","),
			"analysis_ids":  strings.Join(analysisIDs, ","),
		})

	c.JSON(http.StatusCreated, responses.APIResponse{
		Data: analyses,
		Message: responses.GetResponse(localizer,
			responses.AnalysisCreateBatchSuccess),
	})
}

func (h *AdminAnalysisHandler) UpdateAnalysis(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesUpdate, nil)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("analysisId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesUpdateFailed,
			map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	var updateInput dtos.AdminAnalysisUpdateInput
	if errMsg, valid := validations.Validate(c, localizer, &updateInput); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesUpdateFailed,
			map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if updateInput.Status != nil && !updateInput.Status.IsValid() {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesUpdateFailed,
			map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.AnalysisInvalidStatus),
		})
		return
	}

	analysisUpdated, err := h.Service.Update(c.Request.Context(),
		id, updateInput, language)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesUpdateFailed,
			map[string]string{"analysis_id": rawID})
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesUpdate, map[string]string{
		"analysis_id":   analysisUpdated.ID.String(),
		"sample_id":     analysisUpdated.SampleID.String(),
		"analysis_type": string(analysisUpdated.Type),
	})
	c.JSON(http.StatusOK, responses.APIResponse{Data: analysisUpdated})
}

func (h *AdminAnalysisHandler) DeleteAnalysis(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesDelete, nil)
	rawID := c.Param("analysisId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDeleteFailed,
			map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	if err = h.Service.Delete(c.Request.Context(), id, uuid.Nil); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDeleteFailed,
			map[string]string{"analysis_id": rawID})
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesDelete, map[string]string{"analysis_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.AnalysisDeleted),
	})
}

func (h *AdminAnalysisHandler) DownloadZip(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("analysisId")
	metadata := map[string]string{"analysis_id": rawID}
	validations.SetAuditEvent(c, models.AuditEventAdminAnalysesDownloadZip,
		metadata)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDownloadZipFailed,
			metadata)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	zipPath, err := h.Service.DownloadZip(c.Request.Context(), id, uuid.Nil)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDownloadZipFailed,
			metadata)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.Header("Content-Disposition",
		"attachment; filename="+filepath.Base(zipPath))
	c.File(zipPath)
}

func (h *AdminAnalysisHandler) DownloadBatchTSV(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c,
		models.AuditEventAdminAnalysesDownloadBatchTSV,
		nil)
	language := translation.GetLanguageFromContext(c)

	var downloadInput dtos.AnalysisTSVDownloadInput
	if errMsg, valid := validations.Validate(c, localizer,
		&downloadInput); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDownloadBatchTSVFailed,
			nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	analysisIDs := make([]string, len(downloadInput.IDs))
	for i, id := range downloadInput.IDs {
		analysisIDs[i] = id.String()
	}
	metadata := map[string]string{
		"analysis_ids": strings.Join(analysisIDs, ","),
	}

	analyses, err := h.Service.DownloadBatchTSV(c.Request.Context(),
		downloadInput.IDs, uuid.Nil, language)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDownloadBatchTSVFailed,
			metadata)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	tsvBytes, err := utils.GenerateMetricsTSV(analyses)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDownloadBatchTSVFailed,
			metadata)
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError),
		})
		return
	}

	validations.SetAuditEvent(c,
		models.AuditEventAdminAnalysesDownloadBatchTSV,
		metadata)

	c.Header("Content-Disposition", "attachment; filename=cabgen_results.tsv")
	c.Data(http.StatusOK, "text/tab-separated-values; charset=utf-8", tsvBytes)
}

func (h *AdminAnalysisHandler) DownloadDashboardTSV(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c,
		models.AuditEventAdminAnalysesDownloadDashboard,
		nil)
	language := translation.GetLanguageFromContext(c)

	analyses, err := h.Service.DownloadDashboardTSV(c.Request.Context())
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDownloadDashboardFailed,
			nil)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	tsvBytes, err := utils.GenerateDashboardTSV(analyses, language)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminAnalysesDownloadDashboardFailed,
			nil)
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError),
		})
		return
	}

	c.Header("Content-Disposition",
		"attachment; filename=cabgen_dashboard.tsv")
	c.Data(http.StatusOK, "text/tab-separated-values; charset=utf-8", tsvBytes)
}
