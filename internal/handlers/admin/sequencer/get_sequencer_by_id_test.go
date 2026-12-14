package sequencer_test

import (
	"context"
	"net/http"
	"testing"

	"errors"
	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/sequencer"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetSequencerByID(t *testing.T) {
	testutils.SetupTestContext()

	mockSequencer := testmodels.NewSequencer(
		uuid.NewString(), "Illumina", "MiSeq", true,
	)
	mockResponse := presenters.ToSequencerAdminTableResponse(&mockSequencer)

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockSequencerService{
			FindByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.Sequencer, error) {
				return &mockSequencer, nil
			},
		}
		handler := sequencer.NewAdminSequencerHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/sequencer", "",
			nil, gin.Params{{Key: "sequencerId",
				Value: mockSequencer.ID.String()}},
		)
		handler.GetSequencerByID(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data": mockResponse,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockSequencerService{}
		handler := sequencer.NewAdminSequencerHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/sequencer", "",
			nil, gin.Params{{Key: "sequencerId", Value: "132"}},
		)
		handler.GetSequencerByID(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "The URL ID is invalid.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Sequencer not found", func(t *testing.T) {
		svc := &mocks.MockSequencerService{
			FindByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.Sequencer, error) {
				return nil, apperrors.ErrNotFound
			},
		}
		handler := sequencer.NewAdminSequencerHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/sequencer", "",
			nil, gin.Params{{Key: "sequencerId", Value: uuid.NewString()}},
		)

		handler.GetSequencerByID(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Sequencer not found.",
			},
		)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("DB error", func(t *testing.T) {
		svc := &mocks.MockSequencerService{
			FindByIDFunc: func(ctx context.Context, ID uuid.UUID) (
				*models.Sequencer, error) {
				return nil, errors.New("database error")
			},
		}
		handler := sequencer.NewAdminSequencerHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/sequencer", "",
			nil, gin.Params{{Key: "sequencerId", Value: uuid.NewString()}},
		)

		handler.GetSequencerByID(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
