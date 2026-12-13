package analysis_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/analysis"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestDownloadZip(t *testing.T) {
	testutils.SetupTestContext()

	zipPath := filepath.Join(t.TempDir(), "analysis_results.zip")
	testutils.WriteMockFile(t, zipPath, []byte("test"))

	mockAnalysis := testmodels.CreateMockAnalysis()

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			DownloadZipFunc: func(ctx context.Context, id, userID uuid.UUID) (
				string, error) {
				assert.Equal(t, uuid.Nil, userID)
				return zipPath, nil
			},
		}

		handler := analysis.NewAdminAnalysisHandler(svc)
		auditInput := &dtos.AuditInput{}

		router := gin.New()
		router.GET("/api/admin/analysis/:analysisId/download/zip",
			func(c *gin.Context) {
				c.Set(validations.AuditKey, auditInput)
				handler.DownloadZip(c)
			})

		req := httptest.NewRequest(
			http.MethodGet,
			"/api/admin/analysis/"+mockAnalysis.ID.String()+"/download/zip",
			nil,
		)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "test", w.Body.String())
		assert.Equal(t, "attachment; filename=analysis_results.zip",
			w.Header().Get("Content-Disposition"))
		assert.Equal(t, models.AuditEventAdminAnalysesDownloadZip,
			auditInput.Event)
		if assert.NotNil(t, auditInput.Metadata) {
			assert.JSONEq(t,
				testutils.ToJSON(map[string]string{
					"analysis_id": mockAnalysis.ID.String(),
				}),
				*auditInput.Metadata)
		}
	})

	t.Run("Error - Zip Not Found", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			DownloadZipFunc: func(ctx context.Context, id, userID uuid.UUID) (
				string, error) {
				return "", apperrors.ErrZipNotFound
			},
		}

		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId",
			Value: mockAnalysis.ID.String()}}
		auditInput := &dtos.AuditInput{}
		c.Set(validations.AuditKey, auditInput)
		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The zip file is not available for this analysis.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventAdminAnalysesDownloadZipFailed,
			auditInput.Event)
		if assert.NotNil(t, auditInput.Metadata) {
			assert.JSONEq(t,
				testutils.ToJSON(map[string]string{
					"analysis_id": mockAnalysis.ID.String(),
				}),
				*auditInput.Metadata)
		}
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{}
		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId", Value: "not-a-valid-uuid"}}
		auditInput := &dtos.AuditInput{}
		c.Set(validations.AuditKey, auditInput)
		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventAdminAnalysesDownloadZipFailed,
			auditInput.Event)
		if assert.NotNil(t, auditInput.Metadata) {
			assert.JSONEq(t,
				testutils.ToJSON(map[string]string{
					"analysis_id": "not-a-valid-uuid",
				}),
				*auditInput.Metadata)
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			DownloadZipFunc: func(ctx context.Context, id, userID uuid.UUID) (
				string, error) {
				return "", apperrors.ErrNotFound
			},
		}

		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId",
			Value: mockAnalysis.ID.String()}}
		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Analysis not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			DownloadZipFunc: func(ctx context.Context, id, userID uuid.UUID) (
				string, error) {
				return "", apperrors.ErrInternal
			},
		}

		handler := analysis.NewAdminAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId",
			Value: mockAnalysis.ID.String()}}
		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
