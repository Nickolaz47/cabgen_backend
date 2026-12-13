package apperrors

import "errors"

var (
	ErrConflictEmail           = errors.New("email already exists")
	ErrConflictUsername        = errors.New("username already exists")
	ErrEmailMismatch           = errors.New("emails must match")
	ErrPasswordMismatch        = errors.New("passwords must match")
	ErrUserNotFound            = errors.New("user not found")
	ErrUserPartOfNetwork       = errors.New("user is part of the network")
	ErrCurrentPasswordMismatch = errors.New("current password is incorrect")
	ErrEmailSame               = errors.New("new email is the same as current email")
)
