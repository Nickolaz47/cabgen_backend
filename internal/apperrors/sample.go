package apperrors

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrSampleNotFound      = errors.New("sample not found")
	ErrMissingFiles        = errors.New("missing files")
	ErrMissingFastq1       = errors.New("missing fastq1 file")
	ErrMissingFastq2       = errors.New("missing fastq2 file")
	ErrDuplicateFastqFiles = errors.New("fastq1 and fastq2 cannot be the same file")
	ErrInvalidTable        = errors.New("invalid template table")
	ErrEmptyTable          = errors.New("template table has no rows")
	ErrTooManyRows         = errors.New("template table exceeds row limit")
)

type TableHeadersError struct {
	Invalid []string
}

func (e *TableHeadersError) Error() string {
	return "missing or invalid table headers: " +
		strings.Join(e.Invalid, ", ")
}

type TableValueError struct {
	Row int
	Col string
}

func (e *TableValueError) Error() string {
	return fmt.Sprintf("invalid value at row %d, column %s", e.Row, e.Col)
}
