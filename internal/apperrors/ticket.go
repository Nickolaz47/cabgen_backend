package apperrors

import "errors"

var (
	ErrTicketAlreadyResolvedStatus = errors.New("ticket already resolved")
	ErrTicketIsNotOpen             = errors.New("ticket in progress or resolved")
	ErrDeleteActiveTicket          = errors.New("cannot delete active ticket")
)
