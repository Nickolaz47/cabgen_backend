package laboratory_test

import (
	"context"
	"net/http"
	"testing"

	"errors"
	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/laboratory"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/data"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateLaboratory(t *testing.T) {
	testutils.SetupTestContext()

	lab := testmodels.NewLaboratory(
		uuid.NewString(),
		"Laboratory 1",
		"LAB1",
		true,
	)

	createInput := dtos.LaboratoryCreateInput{
		Name:         lab.Name,
		Abbreviation: lab.Abbreviation,
		IsActive:     lab.IsActive,
	}

	adminResponse := presenters.ToLaboratoryAdminTableResponse(&lab)

	t.Run("Success", func(t *testing.T) {
		svc := &mocks.MockLaboratoryService{
			CreateFunc: func(
				ctx context.Context,
				input dtos.LaboratoryCreateInput,
			) (*models.Laboratory, error) {
				return &lab, nil
			},
		}
		handler := laboratory.NewAdminLaboratoryHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/laboratory",
			testutils.ToJSON(createInput),
			nil,
			nil,
		)
		handler.CreateLaboratory(c)

		expected := testutils.ToJSON(
			map[string]any{
				"message": "Laboratory registered successfully.",
				"data":    adminResponse,
			},
		)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	for _, tt := range data.CreateLaboratoryTests {
		t.Run(tt.Name, func(t *testing.T) {
			svc := &mocks.MockLaboratoryService{}
			handler := laboratory.NewAdminLaboratoryHandler(svc)

			c, w := testutils.SetupGinContext(
				http.MethodPost,
				"/api/admin/laboratory",
				tt.Body,
				nil,
				nil,
			)
			handler.CreateLaboratory(c)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, tt.Expected, w.Body.String())
		})
	}

	t.Run("Error - Conflict", func(t *testing.T) {
		svc := &mocks.MockLaboratoryService{
			CreateFunc: func(
				ctx context.Context,
				input dtos.LaboratoryCreateInput,
			) (*models.Laboratory, error) {
				return nil, apperrors.ErrConflict
			},
		}
		handler := laboratory.NewAdminLaboratoryHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/laboratory",
			testutils.ToJSON(createInput),
			nil,
			nil,
		)
		handler.CreateLaboratory(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "A laboratory with this name already exists.",
			},
		)

		assert.Equal(t, http.StatusConflict, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})

	t.Run("Error - Internal Server", func(t *testing.T) {
		svc := &mocks.MockLaboratoryService{
			CreateFunc: func(
				ctx context.Context,
				input dtos.LaboratoryCreateInput,
			) (*models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}
		handler := laboratory.NewAdminLaboratoryHandler(svc)

		c, w := testutils.SetupGinContext(
			http.MethodPost,
			"/api/admin/laboratory",
			testutils.ToJSON(createInput),
			nil,
			nil,
		)
		handler.CreateLaboratory(c)

		expected := testutils.ToJSON(
			map[string]string{
				"error": "There was a server error. Please try again.",
			},
		)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, expected, w.Body.String())
	})
}
