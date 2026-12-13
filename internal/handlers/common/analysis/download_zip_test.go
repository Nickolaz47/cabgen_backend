package analysis_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/analysis"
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

	mockUserID := uuid.New()

	zipPath := filepath.Join(t.TempDir(), "analysis_results.zip")
	testutils.WriteMockFile(t, zipPath, []byte("test"))

	mockAnalysis := testmodels.CreateMockAnalysis()

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			DownloadZipFunc: func(ctx context.Context, id uuid.UUID,
				userID uuid.UUID) (string, error) {
				assert.Equal(t, mockUserID, userID)
				return zipPath, nil
			},
		}

		handler := analysis.NewAnalysisHandler(svc)
		auditInput := &dtos.AuditInput{}

		router := gin.New()
		router.GET("/api/analysis/:analysisId/download/zip",
			func(c *gin.Context) {
				c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
				c.Set(validations.AuditKey, auditInput)
				handler.DownloadZip(c)
			})

		req := httptest.NewRequest(
			http.MethodGet,
			"/api/analysis/"+mockAnalysis.ID.String()+"/download/zip",
			nil,
		)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "test", w.Body.String())
		assert.Equal(t, "attachment; filename=analysis_results.zip",
			w.Header().Get("Content-Disposition"))
		assert.Equal(t, models.AuditEventAnalysesDownloadZip,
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
			DownloadZipFunc: func(ctx context.Context, id uuid.UUID,
				userID uuid.UUID) (string, error) {
				return "", apperrors.ErrZipNotFound
			},
		}

		handler := analysis.NewAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId",
			Value: mockAnalysis.ID.String()}}
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		auditInput := &dtos.AuditInput{}
		c.Set(validations.AuditKey, auditInput)

		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The zip file is not available for this analysis.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventAnalysesDownloadZipFailed,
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
		handler := analysis.NewAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId", Value: "not-a-valid-uuid"}}
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})
		auditInput := &dtos.AuditInput{}
		c.Set(validations.AuditKey, auditInput)

		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
		assert.Equal(t, models.AuditEventAnalysesDownloadZipFailed,
			auditInput.Event)
		if assert.NotNil(t, auditInput.Metadata) {
			assert.JSONEq(t,
				testutils.ToJSON(map[string]string{
					"analysis_id": "not-a-valid-uuid",
				}),
				*auditInput.Metadata)
		}
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{}
		handler := analysis.NewAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId",
			Value: mockAnalysis.ID.String()}}

		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Unauthorized. Please log in to continue.",
		})

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			DownloadZipFunc: func(ctx context.Context, id uuid.UUID,
				userID uuid.UUID) (string, error) {
				return "", apperrors.ErrNotFound
			},
		}

		handler := analysis.NewAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId",
			Value: mockAnalysis.ID.String()}}
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "Analysis not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockAnalysisService{
			DownloadZipFunc: func(ctx context.Context, id uuid.UUID,
				userID uuid.UUID) (string, error) {
				return "", apperrors.ErrInternal
			},
		}

		handler := analysis.NewAnalysisHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/analysis/:analysisId/download/zip",
			"",
			nil,
			nil,
		)
		c.Params = gin.Params{{Key: "analysisId",
			Value: mockAnalysis.ID.String()}}
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

		handler.DownloadZip(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
