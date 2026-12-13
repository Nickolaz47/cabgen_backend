package apperrors

import "errors"

var (
	ErrNotFound     = errors.New("record not found")
	ErrInternal     = errors.New("internal system error")
	ErrConflict     = errors.New("record already exists")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInvalidValue = errors.New("invalid value")

	ErrInvalidCountryCode    = errors.New("invalid country code")
	ErrOriginNotFound        = errors.New("origin not found")
	ErrSampleSourceNotFound  = errors.New("sample source not found")
	ErrMicroorganismNotFound = errors.New("microorganism not found")
	ErrSequencerNotFound     = errors.New("sequencer not found")
	ErrLaboratoryNotFound    = errors.New("laboratory not found")
	ErrHealthServiceNotFound = errors.New("health service not found")
	ErrCreateFolder          = errors.New("cannot create folder")
	ErrDuplicateTask         = errors.New("duplicate task already pending")
)
