package handlererrors

import (
	"errors"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
)

func HandleTicketError(err error) (int, string) {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		return http.StatusNotFound, responses.TicketNotFoundError
	case errors.Is(err, apperrors.ErrDeleteActiveTicket):
		return http.StatusBadRequest, responses.TicketDeleteInProgressError
	case errors.Is(err, apperrors.ErrTicketAlreadyResolvedStatus):
		return http.StatusBadRequest, responses.TicketAlreadyResolvedError
	case errors.Is(err, apperrors.ErrTicketResolvedReply):
		return http.StatusBadRequest, responses.TicketResolvedReplyError
	case errors.Is(err, apperrors.ErrTicketIsNotOpen):
		return http.StatusBadRequest, responses.TickedIsNotOpenError
	default:
		return http.StatusInternalServerError, responses.GenericInternalServerError
	}
}
