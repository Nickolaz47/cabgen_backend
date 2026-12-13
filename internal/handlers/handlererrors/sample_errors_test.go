package handlererrors_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/stretchr/testify/assert"
)

func TestHandleTableError(t *testing.T) {
	testutils.SetupTestContext()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
		wantData   map[string]any
	}{
		{"TableHeaders", &apperrors.TableHeadersError{
			Invalid: []string{"city", "foo"}}, http.StatusBadRequest,
			responses.SampleTableHeadersError,
			map[string]any{"Param": "city, foo"}},
		{"TableValue", &apperrors.TableValueError{Row: 2, Col: "city"},
			http.StatusBadRequest, responses.SampleTableValueError,
			map[string]any{"Row": 2, "Col": "city"}},
		{"WrappedTableHeaders",
			fmt.Errorf("validate: %w",
				&apperrors.TableHeadersError{Invalid: []string{"city"}}),
			http.StatusBadRequest, responses.SampleTableHeadersError,
			map[string]any{"Param": "city"}},
		{"EmptyTable", apperrors.ErrEmptyTable, http.StatusBadRequest,
			responses.SampleTableEmptyError, nil},
		{"InvalidTable", apperrors.ErrInvalidTable, http.StatusBadRequest,
			responses.SampleTableReadError, nil},
		{"TooManyRows", apperrors.ErrTooManyRows, http.StatusBadRequest,
			responses.SampleTableTooManyRowsError,
			map[string]any{"Param": 1000}},
		{"Default", errors.New("unknown"),
			http.StatusInternalServerError,
			responses.GenericInternalServerError, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, msg, data := handlererrors.HandleTableError(tt.err)

			assert.Equal(t, tt.wantStatus, status)
			assert.Equal(t, tt.wantMsg, msg)
			assert.Equal(t, tt.wantData, data)
		})
	}
}

func TestHandleSampleErrorDuplicateFastqFiles(t *testing.T) {
	status, msg := handlererrors.HandleSampleError(apperrors.ErrDuplicateFastqFiles)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Equal(t, responses.SampleDuplicateFastqFiles, msg)
}
