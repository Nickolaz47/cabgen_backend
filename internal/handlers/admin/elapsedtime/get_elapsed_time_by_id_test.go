package elapsedtime_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/elapsedtime"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetElapsedTimeByID(t *testing.T) {
	testutils.SetupTestContext()

	id := uuid.New()
	et := models.ElapsedTime{
		ID:       id,
		Step:     models.StepCheckM2,
		Duration: 35,
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				assert.Equal(t, id, targetID)
				return &et, nil
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]any{
			"data": presenters.ToElapsedTimeResponse(&et),
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Invalid ID", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/123",
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: "123"}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "The URL ID is invalid.",
		})

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Not Found", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "Elapsed time record not found.",
		})

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB Error", func(t *testing.T) {
		svc := &mocks.MockElapsedTimeService{
			FindByIDFunc: func(
				ctx context.Context, targetID uuid.UUID,
			) (*models.ElapsedTime, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := elapsedtime.NewAdminElapsedTimeHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/elapsed-times/"+id.String(),
			"", nil, gin.Params{{Key: "elapsedTimeId", Value: id.String()}})
		handler.GetElapsedTimeByID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
