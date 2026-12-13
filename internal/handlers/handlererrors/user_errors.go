package handlererrors

import (
	"errors"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
)

func HandleUserError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrConflictUsername):
		return http.StatusConflict, responses.RegisterUsernameAlreadyExistsError
	case errors.Is(err, apperrors.ErrConflictEmail):
		return http.StatusConflict, responses.RegisterEmailAlreadyExistsError
	case errors.Is(err, apperrors.ErrUserPartOfNetwork):
		return http.StatusForbidden, responses.UserPartOfNetworkDeleteError
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound, responses.UserNotFoundError
	case errors.Is(err, apperrors.ErrInvalidCountryCode):
		return http.StatusNotFound, responses.CountryNotFoundError
	case errors.Is(err, apperrors.ErrCurrentPasswordMismatch):
		return http.StatusBadRequest, responses.CurrentPasswordMismatchError
	case errors.Is(err, apperrors.ErrInvalidEmailUpdateToken):
		return http.StatusBadRequest, responses.InvalidEmailUpdateTokenError
	case errors.Is(err, apperrors.ErrExpiredEmailUpdateToken):
		return http.StatusBadRequest, responses.EmailUpdateTokenExpiredError
	case errors.Is(err, apperrors.ErrEmailSame):
		return http.StatusBadRequest, responses.EmailSameError
	case errors.Is(err, apperrors.ErrDuplicateTask):
		return http.StatusConflict, responses.DuplicateTaskError
	default:
		return http.StatusInternalServerError, responses.GenericInternalServerError
	}
}
