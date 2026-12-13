package sample_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/sample"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/data"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAdminUpdateSample(t *testing.T) {
	testutils.SetupTestContext()

	mockSample := testmodels.CreateMockSample()
	mockResponse := mockSample.ToResponse("")

	validUpdateInput := map[string]any{
		"origin_code": "Updated-Origin-Code",
		"run_number":  "RUN-UPDATED-01",
		"city":        "Niterói",
		"gender":      "Female",
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			UpdateFunc: func(ctx context.Context, sampleID, userID uuid.UUID,
				input dtos.SampleUpdateDTO, language string) (
				*models.SampleResponse, error) {
				return &mockResponse, nil
			},
		}

		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/sample",
			testutils.ToJSON(validUpdateInput),
			nil,
			gin.Params{{Key: "sampleId", Value: mockSample.ID.String()}},
		)

		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})
		handler.UpdateSample(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data": mockResponse,
			},
		)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - Add To Network", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			UpdateFunc: func(ctx context.Context, sampleID, userID uuid.UUID,
				input dtos.SampleUpdateDTO, language string) (
				*models.SampleResponse, error) {
				assert.True(t, *input.InNetwork)
				return &mockResponse, nil
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		body := testutils.CopyMap(validUpdateInput)
		body["in_network"] = true

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/sample",
			testutils.ToJSON(body),
			nil,
			gin.Params{{Key: "sampleId", Value: mockSample.ID.String()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})
		handler.UpdateSample(c)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Success - Remove From Network", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			UpdateFunc: func(ctx context.Context, sampleID, userID uuid.UUID,
				input dtos.SampleUpdateDTO, language string) (
				*models.SampleResponse, error) {
				assert.False(t, *input.InNetwork)
				return &mockResponse, nil
			},
		}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		body := testutils.CopyMap(validUpdateInput)
		body["in_network"] = false

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/sample",
			testutils.ToJSON(body),
			nil,
			gin.Params{{Key: "sampleId", Value: mockSample.ID.String()}},
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})
		handler.UpdateSample(c)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Error - Invalid ID", func(t *testing.T) {
		svc := &mocks.MockSampleService{}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/sample",
			"",
			nil,
			nil,
		)

		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})
		handler.UpdateSample(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "The URL ID is invalid.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Bad Request", func(t *testing.T) {
		svc := &mocks.MockSampleService{}
		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		for _, test := range data.UpdateSampleTests {
			t.Run(test.Name, func(t *testing.T) {
				c, w := testutils.SetupGinContext(
					http.MethodPut,
					"/api/admin/sample",
					test.Body,
					nil,
					gin.Params{{Key: "sampleId", Value: mockSample.ID.String()}},
				)

				c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})
				handler.UpdateSample(c)

				assert.Equal(t, http.StatusBadRequest, w.Code)
				assert.JSONEq(t, test.Expected, w.Body.String())
			})
		}
	})

	t.Run("Error - Not Found", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			UpdateFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleUpdateDTO,
				language string) (*models.SampleResponse, error) {
				return nil, apperrors.ErrNotFound
			},
		}

		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/sample",
			testutils.ToJSON(validUpdateInput),
			nil,
			gin.Params{{Key: "sampleId", Value: uuid.NewString()}},
		)

		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})
		handler.UpdateSample(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Sample not found.",
			},
		)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			UpdateFunc: func(ctx context.Context, sampleID,
				userID uuid.UUID, input dtos.SampleUpdateDTO,
				language string) (*models.SampleResponse, error) {
				return nil, apperrors.ErrInternal
			},
		}

		handler := sample.NewAdminSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPut,
			"/api/admin/sample",
			testutils.ToJSON(validUpdateInput),
			nil,
			gin.Params{{Key: "sampleId", Value: mockSample.ID.String()}},
		)

		c.Set(validations.UserTokenKey, &models.UserToken{ID: uuid.New()})
		handler.UpdateSample(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
