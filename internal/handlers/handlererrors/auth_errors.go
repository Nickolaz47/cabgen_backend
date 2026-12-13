package handlererrors

import (
	"errors"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
)

func HandleAuthError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrConflictEmail):
		return http.StatusConflict, responses.RegisterEmailAlreadyExistsError
	case errors.Is(err, apperrors.ErrConflictUsername):
		return http.StatusConflict, responses.RegisterUsernameAlreadyExistsError
	case errors.Is(err, apperrors.ErrEmailMismatch):
		return http.StatusBadRequest, responses.RegisterValidationEmailMismatch
	case errors.Is(err, apperrors.ErrPasswordMismatch):
		return http.StatusBadRequest, responses.RegisterValidationPasswordMismatch
	case errors.Is(err, apperrors.ErrInvalidCountryCode):
		return http.StatusNotFound, responses.CountryNotFoundError
	case errors.Is(err, apperrors.ErrInvalidCredentials):
		return http.StatusUnauthorized, responses.LoginInvalidCredentialsError
	case errors.Is(err, apperrors.ErrDisabledUser):
		return http.StatusForbidden, responses.LoginInactiveUser
	case errors.Is(err, apperrors.ErrUnauthorized):
		return http.StatusUnauthorized, responses.UnauthorizedError
	case errors.Is(err, apperrors.ErrInvalidToken):
		return http.StatusBadRequest, responses.InvalidTokenError
	case errors.Is(err, apperrors.ErrExpiredToken):
		return http.StatusGone, responses.ResetTokenExpiredError
	default:
		return http.StatusInternalServerError, responses.GenericInternalServerError
	}
}
