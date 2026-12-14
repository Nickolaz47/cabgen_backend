package selectoptions_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/selectoptions"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetEnumSelects(t *testing.T) {
	testutils.SetupTestContext()

	mockResponse := presenters.ToEnumSelectsResponse("en")

	t.Run("Success", func(t *testing.T) {
		handler := selectoptions.NewSelectOptionsHandler(&mocks.MockSelectOptionsService{})

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/select-options/enum",
			"", nil, nil,
		)
		handler.GetEnumSelects(c)

		expected := testutils.ToJSON(map[string]any{
			"data": mockResponse,
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}

func TestGetFormSelects(t *testing.T) {
	testutils.SetupTestContext()

	labID := uuid.New()
	formSelects := &models.FormSelects{
		Laboratories: []models.Laboratory{
			{ID: labID, Abbreviation: "LACEN/RJ"},
		},
	}
	mockResponse := presenters.ToFormSelectsResponse(formSelects, "en")

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockSelectOptionsService{
			FindAllFormSelectsFunc: func(ctx context.Context) (
				*models.FormSelects, error) {
				return formSelects, nil
			},
		}
		handler := selectoptions.NewSelectOptionsHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/select-options/form",
			"", nil, nil,
		)
		handler.GetFormSelects(c)

		expected := testutils.ToJSON(map[string]any{
			"data": mockResponse,
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error", func(t *testing.T) {
		svc := &mocks.MockSelectOptionsService{
			FindAllFormSelectsFunc: func(ctx context.Context) (
				*models.FormSelects, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := selectoptions.NewSelectOptionsHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/select-options/form",
			"", nil, nil,
		)
		handler.GetFormSelects(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
