package city_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/city"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/stretchr/testify/assert"
)

func TestGetCities(t *testing.T) {
	testutils.SetupTestContext()

	cities := []string{
		"Belo Horizonte - MG",
		"Maricá - RJ",
		"São Paulo - SP",
	}
	mockResponse := presenters.ToCitySelectOptions(cities, "en")

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockCityService{
			FindAllFunc: func(ctx context.Context) ([]string, error) {
				return cities, nil
			},
		}
		handler := city.NewCityHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/cities",
			"", nil, nil,
		)
		handler.GetCities(c)

		expected := testutils.ToJSON(map[string]any{
			"data": mockResponse,
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error", func(t *testing.T) {
		svc := &mocks.MockCityService{
			FindAllFunc: func(ctx context.Context) ([]string, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := city.NewCityHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet, "/api/cities",
			"", nil, nil,
		)
		handler.GetCities(c)

		expected := testutils.ToJSON(map[string]string{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
