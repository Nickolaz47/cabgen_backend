package handlererrors

import (
	"errors"
	"net/http"
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
)

func HandleSampleError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound, responses.SampleNotFoundError
	case errors.Is(err, apperrors.ErrUnauthorized):
		return http.StatusUnauthorized, responses.UnauthorizedError
	case errors.Is(err, apperrors.ErrInvalidCountryCode):
		return http.StatusNotFound, responses.CountryNotFoundError
	case errors.Is(err, apperrors.ErrUserNotFound):
		return http.StatusNotFound, responses.UserNotFoundError
	case errors.Is(err, apperrors.ErrOriginNotFound):
		return http.StatusNotFound, responses.OriginNotFoundError
	case errors.Is(err, apperrors.ErrSampleSourceNotFound):
		return http.StatusNotFound, responses.SampleSourceNotFoundError
	case errors.Is(err, apperrors.ErrMicroorganismNotFound):
		return http.StatusNotFound, responses.MicroorganismNotFoundError
	case errors.Is(err, apperrors.ErrSequencerNotFound):
		return http.StatusNotFound, responses.SequencerNotFoundError
	case errors.Is(err, apperrors.ErrLaboratoryNotFound):
		return http.StatusNotFound, responses.LaboratoryNotFoundError
	case errors.Is(err, apperrors.ErrHealthServiceNotFound):
		return http.StatusNotFound, responses.HealthServiceNotFoundError
	case errors.Is(err, apperrors.ErrMissingFastq1):
		return http.StatusBadRequest, responses.SampleMissingFastq1
	case errors.Is(err, apperrors.ErrMissingFastq2):
		return http.StatusBadRequest, responses.SampleMissingFastq2
	case errors.Is(err, apperrors.ErrDuplicateFastqFiles):
		return http.StatusBadRequest, responses.SampleDuplicateFastqFiles
	case errors.Is(err, apperrors.ErrMissingFiles):
		return http.StatusBadRequest, responses.SampleMissingFiles
	default:
		return http.StatusInternalServerError,
			responses.GenericInternalServerError
	}
}

func HandleTableError(err error) (int, string, map[string]any) {
	var thErr *apperrors.TableHeadersError
	var tvErr *apperrors.TableValueError
	switch {
	case errors.As(err, &thErr):
		return http.StatusBadRequest, responses.SampleTableHeadersError,
			map[string]any{"Param": strings.Join(thErr.Invalid, ", ")}
	case errors.As(err, &tvErr):
		return http.StatusBadRequest, responses.SampleTableValueError,
			map[string]any{"Row": tvErr.Row, "Col": tvErr.Col}
	case errors.Is(err, apperrors.ErrEmptyTable):
		return http.StatusBadRequest, responses.SampleTableEmptyError, nil
	case errors.Is(err, apperrors.ErrInvalidTable):
		return http.StatusBadRequest, responses.SampleTableReadError, nil
	case errors.Is(err, apperrors.ErrTooManyRows):
		return http.StatusBadRequest, responses.SampleTableTooManyRowsError,
			map[string]any{"Param": utils.MaxTableRows}
	default:
		return http.StatusInternalServerError,
			responses.GenericInternalServerError, nil
	}
}
