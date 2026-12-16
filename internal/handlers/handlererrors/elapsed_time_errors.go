package handlererrors

import (
	"errors"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
)

func HandleElapsedTimeError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidValue):
		return http.StatusBadRequest, responses.ElapsedTimeInvalidStepError
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound, responses.ElapsedTimeNotFoundError
	default:
		return http.StatusInternalServerError, responses.GenericInternalServerError
	}
}
