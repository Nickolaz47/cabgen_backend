package apperrors

import "errors"

var (
	ErrInvalidCredentials      = errors.New("invalid credentials")
	ErrDisabledUser            = errors.New("disabled user")
	ErrInvalidToken            = errors.New("invalid token")
	ErrExpiredToken            = errors.New("token is expired")
	ErrInvalidEmailUpdateToken = errors.New("invalid email update token")
	ErrExpiredEmailUpdateToken = errors.New("email update token is expired")
)
