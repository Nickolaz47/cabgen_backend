package apperrors

import "errors"

var (
	ErrTicketAlreadyResolvedStatus = errors.New("ticket already resolved")
	ErrTicketResolvedReply         = errors.New("cannot reply to resolved ticket")
	ErrTicketIsNotOpen             = errors.New("ticket in progress or resolved")
	ErrDeleteActiveTicket          = errors.New("cannot delete active ticket")
)
