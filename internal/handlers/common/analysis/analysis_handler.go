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
	Delete(ctx context.Context, analysisID, userID uuid.UUID) error
	DownloadZip(ctx context.Context, analysisID, userID uuid.UUID) (string, error)
	DownloadBatchTSV(ctx context.Context, analysisIDs []uuid.UUID,
		userID uuid.UUID, language string) ([]models.AnalysisResponse, error)
}

type AnalysisHandler struct {
	Service AnalysisService
}

func NewAnalysisHandler(svc AnalysisService) *AnalysisHandler {
	return &AnalysisHandler{
		Service: svc,
	}
}

func (h *AnalysisHandler) GetAnalyses(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAnalysesGet, nil)
	language := translation.GetLanguageFromContext(c)

	var filter dtos.AnalysisFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFailed, nil)
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.UnauthorizedError),
		})
		return
	}

	page, ok := validations.GetPage(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.InvalidQueryParamError),
		})
		return
	}

	offset := (page - 1) * validations.ListPageLimit

	analyses, pages, err := h.Service.FindAll(c.Request.Context(),
		userToken.ID, filter, offset, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFailed, nil)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: analyses, TotalPages: &pages})
}

func (h *AnalysisHandler) GetAnalysisByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAnalysesGetByID, nil)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("analysisId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetByIDFailed, map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetByIDFailed, map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.UnauthorizedError),
		})
		return
	}

	analysis, err := h.Service.FindByID(c.Request.Context(), id, userToken.ID, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetByIDFailed, nil)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAnalysesGetByID, map[string]string{
		"analysis_id":   analysis.ID.String(),
		"sample_id":     analysis.SampleID.String(),
		"analysis_type": string(analysis.Type),
	})

	c.JSON(http.StatusOK, responses.APIResponse{Data: analysis})
}

func (h *AnalysisHandler) GetAnalysisFastQCByID(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAnalysesGetFastQCReport, nil)
	language := translation.GetLanguageFromContext(c)
	rawID := c.Param("analysisId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		handlererrors.RespondHTMLError(c, http.StatusBadRequest,
			responses.GetResponse(localizer, responses.InvalidURLID))
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		handlererrors.RespondHTMLError(c, http.StatusUnauthorized,
			responses.GetResponse(localizer, responses.UnauthorizedError))
		return
	}

	analysis, err := h.Service.FindByID(c.Request.Context(), id, userToken.ID, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		code, errMsg := handlererrors.HandleAnalysisError(err)
		handlererrors.RespondHTMLError(c, code,
			responses.GetResponse(localizer, errMsg))
		return
	}

	var htmlPath *string
	requestedFastqc := c.Param("fastqcReport")

	switch requestedFastqc {
	case "fastqc1":
		htmlPath = analysis.FastQC1
	case "fastqc2":
		htmlPath = analysis.FastQC2
	default:
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		handlererrors.RespondHTMLError(c, http.StatusNotFound,
			responses.GetResponse(localizer,
				responses.AnalysisInvalidFastQCReport))
		return
	}

	if htmlPath == nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesGetFastQCReportFailed,
			map[string]string{"analysis_id": rawID})
		handlererrors.RespondHTMLError(c, http.StatusNotFound,
			responses.GetResponse(localizer,
				responses.AnalysisFastQCReportNotAvailable))
		return
	}

	c.File(*htmlPath)
}

func (h *AnalysisHandler) CreateAnalysis(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAnalysesCreate, nil)
	language := translation.GetLanguageFromContext(c)

	var newAnalysis dtos.AnalysisCreateInput
	if errMsg, valid := validations.Validate(c, localizer, &newAnalysis); !valid {
		validations.SetAuditEvent(c, models.AuditEventAnalysesCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if !newAnalysis.Type.IsValid() {
		validations.SetAuditEvent(c, models.AuditEventAnalysesCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.AnalysisInvalidType),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAnalysesCreateFailed, nil)
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.UnauthorizedError),
		})
		return
	}

	payload := dtos.AnalysisCreateInputToDTO(newAnalysis, userToken.ID)
	analysis, err := h.Service.Create(c.Request.Context(), payload, language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesCreateFailed, nil)
		validations.SetAuditEvent(c, models.AuditEventAnalysesCreateFailed, nil)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponseWithData(localizer, errMsg,
				map[string]any{"Param": apperrors.MaxAnalysesPerSample}),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAnalysesCreate, map[string]string{
		"analysis_id":   analysis.ID.String(),
		"sample_id":     analysis.SampleID.String(),
		"analysis_type": string(analysis.Type),
	})

	validations.SetAuditEvent(c, models.AuditEventAnalysesCreate, map[string]string{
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

func (h *AnalysisHandler) CreateAnalyses(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAnalysesCreateBatch, nil)
	language := translation.GetLanguageFromContext(c)

	var newAnalyses dtos.AnalysisCreateBatchInput
	if errMsg, valid := validations.Validate(c, localizer, &newAnalyses); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAnalysesCreateBatchFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	if !newAnalyses.Type.IsValid() {
		validations.SetAuditEvent(c,
			models.AuditEventAnalysesCreateBatchFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.AnalysisInvalidType),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAnalysesCreateBatchFailed, nil)
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.UnauthorizedError),
		})
		return
	}

	sampleIDs := make([]string, len(newAnalyses.SampleIDs))
	for i, sampleID := range newAnalyses.SampleIDs {
		sampleIDs[i] = sampleID.String()
	}

	payload := dtos.AnalysisCreateBatchInputToDTO(newAnalyses,
		userToken.ID)
	analyses, err := h.Service.CreateBatch(c.Request.Context(), payload,
		language)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAnalysesCreateBatchFailed,
			map[string]string{
				"user_id":       userToken.ID.String(),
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

	validations.SetAuditEvent(c, models.AuditEventAnalysesCreateBatch,
		map[string]string{
			"user_id":       userToken.ID.String(),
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

func (h *AnalysisHandler) DeleteAnalysis(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAnalysesDelete, nil)
	rawID := c.Param("analysisId")

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesDeleteFailed, map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAnalysesDeleteFailed, map[string]string{"analysis_id": rawID})
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.UnauthorizedError),
		})
		return
	}

	if err = h.Service.Delete(c.Request.Context(), id, userToken.ID); err != nil {
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAnalysesDelete, map[string]string{"analysis_id": rawID})

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.AnalysisDeleted),
	})
}

func (h *AnalysisHandler) DownloadZip(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	rawID := c.Param("analysisId")
	metadata := map[string]string{"analysis_id": rawID}
	validations.SetAuditEvent(c, models.AuditEventAnalysesDownloadZip, metadata)

	id, err := uuid.Parse(rawID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesDownloadZipFailed,
			metadata)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: responses.GetResponse(localizer, responses.InvalidURLID),
		})
		return
	}

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAnalysesDownloadZipFailed,
			metadata)
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.UnauthorizedError),
		})
		return
	}

	zipPath, err := h.Service.DownloadZip(c.Request.Context(), id,
		userToken.ID)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAnalysesDownloadZipFailed,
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

func (h *AnalysisHandler) DownloadBatchTSV(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAnalysesDownloadBatchTSV, nil)
	language := translation.GetLanguageFromContext(c)

	var downloadInput dtos.AnalysisTSVDownloadInput
	if errMsg, valid := validations.Validate(c, localizer,
		&downloadInput); !valid {
		validations.SetAuditEvent(c, models.AuditEventAnalysesDownloadBatchTSVFailed, nil)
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

	userToken, ok := validations.GetUserTokenFromContext(c)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAnalysesDownloadBatchTSVFailed, metadata)
		c.JSON(http.StatusUnauthorized, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.UnauthorizedError),
		})
		return
	}

	analyses, err := h.Service.DownloadBatchTSV(c.Request.Context(),
		downloadInput.IDs, userToken.ID, language)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAnalysesDownloadBatchTSVFailed, metadata)
		code, errMsg := handlererrors.HandleAnalysisError(err)
		c.JSON(code, responses.APIResponse{
			Error: responses.GetResponse(localizer, errMsg),
		})
		return
	}

	tsvBytes, err := utils.GenerateMetricsTSV(analyses)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAnalysesDownloadBatchTSVFailed, metadata)
		c.JSON(http.StatusInternalServerError, responses.APIResponse{
			Error: responses.GetResponse(localizer,
				responses.GenericInternalServerError),
		})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAnalysesDownloadBatchTSV,
		metadata)

	c.Header("Content-Disposition", "attachment; filename=cabgen_results.tsv")
	c.Data(http.StatusOK, "text/tab-separated-values; charset=utf-8", tsvBytes)
}
