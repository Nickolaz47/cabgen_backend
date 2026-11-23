package handlererrors

import (
	"errors"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
)

func HandleAdminEmailError(err error) (int, string) {
	switch {
	case errors.Is(err, services.ErrUserNotFound):
		return http.StatusNotFound, responses.UserNotFoundError
	case errors.Is(err, services.ErrNotFound):
		return http.StatusNotFound, responses.UserNotFoundError
	default:
		return http.StatusInternalServerError,
			responses.GenericInternalServerError
	}
}
