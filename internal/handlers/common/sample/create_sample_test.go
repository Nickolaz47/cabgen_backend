package sample_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/sample"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/data"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateSample(t *testing.T) {
	testutils.SetupTestContext()

	const validUUID = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

	mockSample := testmodels.CreateMockSample()
	mockResponse := presenters.ToSampleResponse(&mockSample, "en")

	mockUserID := uuid.New()

	validInput := map[string]any{
		"origin_code":       "BR-RJ-01",
		"collection_date":   "2026-05-20",
		"run_number":        "RUN-2026-XYZ",
		"run_date":          "2026-05-25",
		"city":              "Maricá",
		"in_network":        false,
		"gender":            "Male",
		"date_of_birth":     "1990-01-01",
		"country_code":      "BRA",
		"origin_id":         validUUID,
		"sample_source_id":  validUUID,
		"microorganism_id":  validUUID,
		"sequencer_id":      validUUID,
		"laboratory_id":     validUUID,
		"health_service_id": validUUID,
	}

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			CreateFunc: func(ctx context.Context,
				input dtos.SampleCreateDTO) (*models.Sample, error) {
				assert.Equal(t, mockUserID, input.UserID)
				return &mockSample, nil
			},
		}

		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/sample",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

		handler.CreateSample(c)

		expected := testutils.ToJSON(
			map[string]any{
				"data":    mockResponse,
				"message": "Sample created successfully.",
			},
		)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Success - Minimal Payload", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			CreateFunc: func(ctx context.Context,
				input dtos.SampleCreateDTO) (*models.Sample, error) {
				assert.Equal(t, mockUserID, input.UserID)
				return &mockSample, nil
			},
		}

		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		minimalInput := map[string]any{
			"origin_code":       "Minimal-Sample",
			"collection_date":   "2026-05-20",
			"run_number":        "RUN-01",
			"run_date":          "2026-05-25",
			"city":              "Maricá",
			"in_network":        false,
			"country_code":      "BRA",
			"origin_id":         validUUID,
			"sample_source_id":  validUUID,
			"microorganism_id":  validUUID,
			"sequencer_id":      validUUID,
			"laboratory_id":     validUUID,
			"health_service_id": validUUID,
		}

		c, w := testutils.SetupGinContext(http.MethodPost, "/api/sample",
			testutils.ToJSON(minimalInput), nil, nil)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

		handler.CreateSample(c)

		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("Error - Invalid Gender", func(t *testing.T) {
		svc := &mocks.MockSampleService{}

		originalGender := validInput["gender"]
		validInput["gender"] = "monkey"
		defer func() {
			validInput["gender"] = originalGender
		}()

		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/sample",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

		handler.CreateSample(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Invalid gender for sample.",
			},
		)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Bad Request", func(t *testing.T) {
		svc := &mocks.MockSampleService{}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		for _, test := range data.CreateSampleTests {
			if test.Name == "Missing user_id" {
				t.Skip()
			}
			t.Run(test.Name, func(t *testing.T) {
				c, w := testutils.SetupGinContext(
					http.MethodPost,
					"/api/sample",
					test.Body,
					nil,
					nil,
				)
				c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

				handler.CreateSample(c)

				assert.Equal(t, http.StatusBadRequest, w.Code)
				assert.JSONEq(t, test.Expected, w.Body.String())
			})
		}
	})

	t.Run("Error - Unauthorized", func(t *testing.T) {
		svc := &mocks.MockSampleService{}
		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/sample",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)

		handler.CreateSample(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "Unauthorized. Please log in to continue.",
			},
		)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockSampleService{
			CreateFunc: func(ctx context.Context,
				input dtos.SampleCreateDTO) (*models.Sample, error) {
				return nil, apperrors.ErrInternal
			},
		}

		handler := sample.NewSampleHandler(svc, nil, sample.Config{})

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/sample",
			testutils.ToJSON(validInput),
			nil,
			nil,
		)
		c.Set(validations.UserTokenKey, &models.UserToken{ID: mockUserID})

		handler.CreateSample(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
