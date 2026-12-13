package handlererrors

import (
	"errors"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
)

func HandleAdminEmailError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrUserNotFound):
		return http.StatusNotFound, responses.UserNotFoundError
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound, responses.UserNotFoundError
	default:
		return http.StatusInternalServerError,
			responses.GenericInternalServerError
	}
}
