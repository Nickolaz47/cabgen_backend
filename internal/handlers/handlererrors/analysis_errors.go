package handlererrors

import (
	"errors"
	"html/template"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/gin-gonic/gin"
)

func HandleAnalysisError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound, responses.AnalysisNotFoundError
	case errors.Is(err, apperrors.ErrExceededDownloadLimit):
		return http.StatusBadRequest, responses.AnalysisExceededLimitError
	case errors.Is(err, apperrors.ErrFastQCDownload):
		return http.StatusBadRequest, responses.AnalysisFastQCDownloadError
	case errors.Is(err, apperrors.ErrNoDashboardData):
		return http.StatusNotFound, responses.AnalysisDashboardNoData
	case errors.Is(err, apperrors.ErrZipNotFound):
		return http.StatusNotFound, responses.AnalysisZipNotFound
	case errors.Is(err, apperrors.ErrUnauthorized):
		return http.StatusUnauthorized, responses.UnauthorizedError
	case errors.Is(err, apperrors.ErrSampleNotFound):
		return http.StatusNotFound, responses.SampleNotFoundError
	case errors.Is(err, apperrors.ErrUserNotFound):
		return http.StatusNotFound, responses.UserNotFoundError
	case errors.Is(err, apperrors.ErrMissingFiles):
		return http.StatusBadRequest, responses.SampleMissingFiles
	case errors.Is(err, apperrors.ErrMissingFastq1):
		return http.StatusBadRequest, responses.SampleMissingFastq1
	case errors.Is(err, apperrors.ErrMissingFastq2):
		return http.StatusBadRequest, responses.SampleMissingFastq2
	case errors.Is(err, apperrors.ErrDeleteRunningAnalysis):
		return http.StatusBadRequest, responses.AnalysisDeleteRunningError
	case errors.Is(err, apperrors.ErrInvalidStatusTransition):
		return http.StatusBadRequest, responses.AnalysisInvalidStatus
	case errors.Is(err, apperrors.ErrAnalysisSampleLimit):
		return http.StatusBadRequest, responses.AnalysisSampleLimitError
	case errors.Is(err, apperrors.ErrExceededAnalysisBatch):
		return http.StatusBadRequest, responses.AnalysisExceededBatchError
	case errors.Is(err, apperrors.ErrDuplicateSample):
		return http.StatusBadRequest, responses.AnalysisDuplicateSampleError
	default:
		return http.StatusInternalServerError,
			responses.GenericInternalServerError
	}
}

func HandleAnalysisBatchError(err error) (int, string, map[string]any) {
	var batchErr *apperrors.AnalysisBatchSampleError
	if !errors.As(err, &batchErr) {
		status, messageID := HandleAnalysisError(err)
		return status, messageID, nil
	}

	data := map[string]any{
		"SampleID":   batchErr.SampleID.String(),
		"SampleName": batchErr.SampleName,
	}

	switch {
	case errors.Is(batchErr.Err, apperrors.ErrSampleNotFound):
		return http.StatusNotFound,
			responses.AnalysisBatchSampleNotFound, data
	case errors.Is(batchErr.Err, apperrors.ErrMissingFiles):
		return http.StatusBadRequest,
			responses.AnalysisBatchMissingFiles, data
	case errors.Is(batchErr.Err, apperrors.ErrMissingFastq1):
		return http.StatusBadRequest,
			responses.AnalysisBatchMissingFastq1, data
	case errors.Is(batchErr.Err, apperrors.ErrMissingFastq2):
		return http.StatusBadRequest,
			responses.AnalysisBatchMissingFastq2, data
	case errors.Is(batchErr.Err, apperrors.ErrAnalysisSampleLimit):
		data["Param"] = apperrors.MaxAnalysesPerSample
		return http.StatusBadRequest,
			responses.AnalysisBatchSampleLimit, data
	case errors.Is(batchErr.Err, apperrors.ErrDuplicateSample):
		return http.StatusBadRequest,
			responses.AnalysisBatchDuplicateSample, data
	default:
		status, messageID := HandleAnalysisError(batchErr.Err)
		return status, messageID, data
	}
}

var errorPageTemplate = template.Must(template.New(
	"error").Parse(`<!DOCTYPE html>
<html lang="pt-br">
<head>
	<meta charset="utf-8">
	<title>HTTP {{.Code}}</title>
	<style>
		body { font-family: sans-serif; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; background: #f5f5f5; }
		.box { text-align: center; padding: 2rem; }
		h1 { font-size: 3rem; margin-bottom: 0.5rem; color: #333; }
		p { color: #666; }
	</style>
</head>
<body>
	<div class="box">
		<h1>{{.Code}}</h1>
		<p>{{.Message}}</p>
	</div>
</body>
</html>`))

type errorPageData struct {
	Code    int
	Message string
}

func RespondHTMLError(c *gin.Context, code int, message string) {
	c.Status(code)
	c.Header("Content-Type", "text/html; charset=utf-8")
	_ = errorPageTemplate.Execute(c.Writer, errorPageData{Code: code,
		Message: message})
}
