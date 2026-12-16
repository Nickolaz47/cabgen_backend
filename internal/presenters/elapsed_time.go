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
	TotalRuns       int64               `json:"total_runs"`
	AverageDuration float64             `json:"average_duration"`
	MinDuration     int64               `json:"min_duration"`
	MaxDuration     int64               `json:"max_duration"`
	P50Duration     float64             `json:"p50_duration"`
	P95Duration     float64             `json:"p95_duration"`
	P99Duration     float64             `json:"p99_duration"`
}

func ToStepElapsedTimeResponse(
	s *models.StepElapsedTime) StepElapsedTimeResponse {
	return StepElapsedTimeResponse{
		Step:            s.Step,
		TotalRuns:       s.TotalRuns,
		AverageDuration: s.AverageDuration,
		MinDuration:     s.MinDuration,
		MaxDuration:     s.MaxDuration,
		P50Duration:     s.P50Duration,
		P95Duration:     s.P95Duration,
		P99Duration:     s.P99Duration,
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

type TotalElapsedTimeResponse struct {
	AnalysisID    uuid.UUID `json:"analysis_id"`
	TotalDuration int64     `json:"total_duration"`
}

func ToTotalElapsedTimeResponse(
	analysisID uuid.UUID, totalDuration int64,
) TotalElapsedTimeResponse {
	return TotalElapsedTimeResponse{
		AnalysisID:    analysisID,
		TotalDuration: totalDuration,
	}
}
