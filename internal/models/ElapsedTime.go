package models

import (
	"github.com/google/uuid"
)

type ElapsedTime struct {
	ID         uuid.UUID
	Step       AnalysisStep
	Duration   int64
	AnalysisID *uuid.UUID
}

type StepElapsedTime struct {
	Step            AnalysisStep
	TotalRuns       int64
	AverageDuration float64
	MinDuration     int64
	MaxDuration     int64
	P50Duration     float64
	P95Duration     float64
	P99Duration     float64
}
