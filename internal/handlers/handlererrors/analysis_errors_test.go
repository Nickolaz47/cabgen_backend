package handlererrors_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHandleAnalysisError(t *testing.T) {
	testutils.SetupTestContext()

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"NotFound", apperrors.ErrNotFound, http.StatusNotFound},
		{"ExceededDownloadLimit", apperrors.ErrExceededDownloadLimit, http.StatusBadRequest},
		{"FastQCDownload", apperrors.ErrFastQCDownload, http.StatusBadRequest},
		{"ZipNotFound", apperrors.ErrZipNotFound, http.StatusNotFound},
		{"MissingFiles", apperrors.ErrMissingFiles, http.StatusBadRequest},
		{"Unauthorized", apperrors.ErrUnauthorized, http.StatusUnauthorized},
		{"SampleNotFound", apperrors.ErrSampleNotFound, http.StatusNotFound},
		{"UserNotFound", apperrors.ErrUserNotFound, http.StatusNotFound},
		{"MissingFastq1", apperrors.ErrMissingFastq1, http.StatusBadRequest},
		{"MissingFastq2", apperrors.ErrMissingFastq2, http.StatusBadRequest},
		{"DeleteRunningAnalysis", apperrors.ErrDeleteRunningAnalysis, http.StatusBadRequest},
		{"AnalysisSampleLimit", apperrors.ErrAnalysisSampleLimit, http.StatusBadRequest},
		{"Default", errors.New("unknown"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, msg := handlererrors.HandleAnalysisError(tt.err)
			assert.Equal(t, tt.wantStatus, status)
			assert.NotEmpty(t, msg)
		})
	}
}

func TestRespondHTMLError(t *testing.T) {
	testutils.SetupTestContext()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	handlererrors.RespondHTMLError(c, http.StatusNotFound, "Not found")

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
	assert.True(t, strings.Contains(w.Body.String(), "Not found"))
}
