package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type ElapsedTimeResponse struct {
	ID         uuid.UUID           `json:"id"`
	Step       models.AnalysisStep `json:"step"`
	Duration   int64               `json:"duration"`
	AnalysisID *uuid.UUID          `json:"analysis_id,omitempty"`
}

func ToElapsedTimeResponse(e *models.ElapsedTime) ElapsedTimeResponse {
	return ElapsedTimeResponse{
		ID:         e.ID,
		Step:       e.Step,
		Duration:   e.Duration,
		AnalysisID: e.AnalysisID,
	}
}

func ToElapsedTimeResponses(items []models.ElapsedTime) []ElapsedTimeResponse {
	responses := make([]ElapsedTimeResponse, len(items))
	for i := range items {
		responses[i] = ToElapsedTimeResponse(&items[i])
	}
	return responses
}

type StepElapsedTimeResponse struct {
	Step            models.AnalysisStep `json:"step"`
	AverageDuration float64             `json:"average_duration"`
}

func ToStepElapsedTimeResponse(
	s *models.StepElapsedTime) StepElapsedTimeResponse {
	return StepElapsedTimeResponse{
		Step:            s.Step,
		AverageDuration: s.AverageDuration,
	}
}

func ToStepElapsedTimeResponses(
	items []models.StepElapsedTime) []StepElapsedTimeResponse {
	responses := make([]StepElapsedTimeResponse, len(items))
	for i := range items {
		responses[i] = ToStepElapsedTimeResponse(&items[i])
	}
	return responses
}
