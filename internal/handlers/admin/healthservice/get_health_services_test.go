package healthservice_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/healthservice"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetHealthServices(t *testing.T) {
	testutils.SetupTestContext()

	country := testmodels.NewCountry("BRA", nil)
	mockHealthService := testmodels.NewHealthService(
		uuid.NewString(), "Hospital A", models.Public, country,
		"Rio de Janeiro", "John Doe", "john@example.com", "123456789",
		true,
	)

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockHealthServiceService{
			FindAllFunc: func(ctx context.Context) (
				[]models.HealthService, error) {
				return []models.HealthService{
					mockHealthService,
				}, nil
			},
		}
		handler := healthservice.NewAdminHealthServiceHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/health-service",
			"", nil, nil,
		)
		handler.GetAllHealthServices(c)

		expected := testutils.ToJSON(map[string]any{
			"data": []presenters.HealthServiceAdminTableResponse{
				presenters.ToHealthServiceAdminTableResponse(&mockHealthService),
			},
		})

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error", func(t *testing.T) {
		svc := &mocks.MockHealthServiceService{
			FindAllFunc: func(ctx context.Context) (
				[]models.HealthService, error) {
				return nil, apperrors.ErrInternal
			},
		}
		handler := healthservice.NewAdminHealthServiceHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodGet,
			"/api/admin/health-service",
			"", nil, nil,
		)
		handler.GetAllHealthServices(c)

		expected := testutils.ToJSON(map[string]any{
			"error": "There was a server error. Please try again.",
		})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
