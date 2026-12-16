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
	AverageDuration float64
}
