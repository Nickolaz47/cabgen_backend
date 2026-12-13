package handlererrors

import (
	"errors"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
)

func HandleAuditError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrInternal):
		return http.StatusInternalServerError, responses.GenericInternalServerError
	default:
		return http.StatusInternalServerError, responses.GenericInternalServerError
	}
}
