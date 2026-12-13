package sequencer_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/sequencer"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetSequencerByBrandOrModel(t *testing.T) {
	testutils.SetupTestContext()

	mockSequencer := testmodels.NewSequencer(
		uuid.NewString(), "Illumina", "MiSeq", true,
	)
	mockResponse := mockSequencer.ToAdminTableResponse()

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockSequencerService{
			FindByBrandOrModelFunc: func(ctx context.Context, input string) ([]models.SequencerAdminTableResponse, error) {
				return []models.SequencerAdminTableResponse{mockResponse}, nil
			},
		}
		handler := sequencer.NewAdminSequencerHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/sequencer/search?brandOrModel=illumina",
			"", nil, nil,
		)
		handler.GetSequencersByBrandOrModel(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data": []models.SequencerAdminTableResponse{
					mockResponse},
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - Input empty", func(t *testing.T) {
		svc := &mocks.MockSequencerService{
			FindAllFunc: func(ctx context.Context) ([]models.SequencerAdminTableResponse, error) {
				return []models.SequencerAdminTableResponse{mockResponse}, nil
			},
		}
		handler := sequencer.NewAdminSequencerHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/sequencer/search?brandOrModel=", "", nil, nil,
		)
		handler.GetSequencersByBrandOrModel(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data": []models.SequencerAdminTableResponse{mockResponse},
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockSequencerService{
			FindByBrandOrModelFunc: func(ctx context.Context, input string) ([]models.SequencerAdminTableResponse, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := sequencer.NewAdminSequencerHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/admin/sequencer/search?brandOrModel=miseq", "",
			nil, nil,
		)
		handler.GetSequencersByBrandOrModel(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
