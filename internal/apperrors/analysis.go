package apperrors

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

const MaxAnalysesPerSample = 2

var (
	ErrDeleteRunningAnalysis   = errors.New("cannot delete analysis")
	ErrExceededDownloadLimit   = errors.New("exceeded download limit")
	ErrFastQCDownload          = errors.New("FASTQC analysis cannot be downloaded")
	ErrNoDashboardData         = errors.New("no analyses for in-network samples")
	ErrZipNotFound             = errors.New("zip file not available for this analysis")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
	ErrAnalysisSampleLimit     = fmt.Errorf("sample already has %d analyses", MaxAnalysesPerSample)
	ErrExceededAnalysisBatch   = errors.New("exceeded analysis batch size")
	ErrDuplicateSample         = errors.New("duplicate sample ids")
)

// AnalysisBatchSampleError carries the sample that caused a batch creation
// failure, while keeping errors.Is compatible with the original sentinel.
type AnalysisBatchSampleError struct {
	SampleID   uuid.UUID
	SampleName string
	Err        error
}

func (e *AnalysisBatchSampleError) Error() string { return e.Err.Error() }

func (e *AnalysisBatchSampleError) Unwrap() error { return e.Err }
