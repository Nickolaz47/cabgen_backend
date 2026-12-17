package elapsedtime_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/elapsedtime"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetTotalElapsedTimeByAnalysisID(t *testing.T) {
	testutils.SetupTestContext()

	analysisID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetTotalByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) (int64, error) {
				assert.Equal(t, analysisID, id)
				return 310, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/elapsed-times/analyses/"+analysisID.String()+"/total",
			"", nil, gin.Params{{Key: "analysisId", Value: analysisID.String()}})
		handler.GetTotalElapsedTimeByAnalysisID(c)

		expected := testutils.ToJSON(map[string]any{
			"data": presenters.ToTotalElapsedTimeResponse(analysisID, 310),
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid ID", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/analyses/123/total",
			"", nil, gin.Params{{Key: "analysisId", Value: "123"}})
		handler.GetTotalElapsedTimeByAnalysisID(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			GetTotalByAnalysisIDFunc: func(
				ctx context.Context, id uuid.UUID,
			) (int64, error) {
				return 0, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/elapsed-times/analyses/"+analysisID.String()+"/total",
			"", nil, gin.Params{{Key: "analysisId", Value: analysisID.String()}})
		handler.GetTotalElapsedTimeByAnalysisID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
