package sample_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/sample"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAdminGetSamples(t *testing.T) {
	testutils.SetupTestContext()

	mockSample := testmodels.CreateMockSample()
	mockResponse := presenters.ToSampleResponse(&mockSample, "en")

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			FindAllFunc: func(ctx context.Context, input string,
				userID uuid.UUID, offset int) (
				[]models.Sample, int, error) {
				assert.Equal(t, uuid.Nil, userID)
				return []models.Sample{mockSample}, 1, nil
			},
		}

		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/sample",
			"",
			nil,
			nil,
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})

		handler.GetSamples(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data":        []presenters.SampleResponse{mockResponse},
				"total_pages": 1,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			FindAllFunc: func(ctx context.Context, input string,
				userID uuid.UUID, offset int) (
				[]models.Sample, int, error) {
				return nil, 0, apperrors.ErrInternal
			},
		}

		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/sample",
			"",
			nil,
			nil,
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})

		handler.GetSamples(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
