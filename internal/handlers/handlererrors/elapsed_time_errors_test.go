package handlererrors_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/stretchr/testify/assert"
)

func TestHandleElapsedTimeError(t *testing.T) {
	testutils.SetupTestContext()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{"InvalidValue", apperrors.ErrInvalidValue, http.StatusBadRequest,
			responses.ElapsedTimeInvalidStepError},
		{"NotFound", apperrors.ErrNotFound, http.StatusNotFound,
			responses.ElapsedTimeNotFoundError},
		{"Internal", apperrors.ErrInternal, http.StatusInternalServerError,
			responses.GenericInternalServerError},
		{"Default", errors.New("unknown"), http.StatusInternalServerError,
			responses.GenericInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, msg := handlererrors.HandleElapsedTimeError(tt.err)
			assert.Equal(t, tt.wantStatus, status)
			assert.Equal(t, tt.wantMsg, msg)
		})
	}
}
