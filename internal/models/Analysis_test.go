package models_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestAnalysisStatusCanTransitionTo(t *testing.T) {
	tests := []struct {
		name   string
		from   models.AnalysisStatus
		to     models.AnalysisStatus
		expect bool
	}{
		{"DONE to PENDING", models.AnalysisStatusDone,
			models.AnalysisStatusPending, true},
		{"DONE to FAILED", models.AnalysisStatusDone,
			models.AnalysisStatusFailed, true},
		{"DONE to RUNNING", models.AnalysisStatusDone,
			models.AnalysisStatusRunning, false},
		{"DONE to DONE", models.AnalysisStatusDone,
			models.AnalysisStatusDone, false},

		{"FAILED to PENDING", models.AnalysisStatusFailed,
			models.AnalysisStatusPending, true},
		{"FAILED to FAILED", models.AnalysisStatusFailed,
			models.AnalysisStatusFailed, true},
		{"FAILED to RUNNING", models.AnalysisStatusFailed,
			models.AnalysisStatusRunning, false},

		{"RUNNING to FAILED", models.AnalysisStatusRunning,
			models.AnalysisStatusFailed, true},
		{"RUNNING to PENDING", models.AnalysisStatusRunning,
			models.AnalysisStatusPending, false},
		{"RUNNING to DONE", models.AnalysisStatusRunning,
			models.AnalysisStatusDone, false},

		{"PENDING to FAILED", models.AnalysisStatusPending,
			models.AnalysisStatusFailed, true},
		{"PENDING to PENDING", models.AnalysisStatusPending,
			models.AnalysisStatusPending, false},
		{"PENDING to RUNNING", models.AnalysisStatusPending,
			models.AnalysisStatusRunning, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expect, tt.from.CanTransitionTo(tt.to))
		})
	}
}

func TestAnalysisTaskID(t *testing.T) {
	t.Run("Default is nil", func(t *testing.T) {
		analysis := models.Analysis{}
		assert.Nil(t, analysis.TaskID)
	})

	t.Run("Can be set", func(t *testing.T) {
		taskID := "asynq:task-123"
		analysis := models.Analysis{TaskID: &taskID}
		assert.NotNil(t, analysis.TaskID)
		assert.Equal(t, "asynq:task-123", *analysis.TaskID)
	})
}

func TestAnalysisTypeToTranslatedString(t *testing.T) {
	tests := []struct {
		name         string
		language     string
		analysisType models.AnalysisType
		expected     string
	}{
		{
			name:         "FastQC to portuguese",
			language:     "pt",
			analysisType: models.AnalysisTypeFastQC,
			expected:     "Qualidade",
		},
		{
			name:         "Genome to english",
			language:     "en",
			analysisType: models.AnalysisTypeGenome,
			expected:     "Genomic",
		},
		{
			name:         "Complete to spanish",
			language:     "es",
			analysisType: models.AnalysisTypeComplete,
			expected:     "Completo",
		},
		{
			name:         "Complete to portuguese",
			language:     "pt",
			analysisType: models.AnalysisTypeComplete,
			expected:     "Completa",
		},
		{
			name:         "Invalid language",
			language:     "an",
			analysisType: models.AnalysisTypeFastQC,
			expected:     "Quality",
		},
		{
			name:         "Unknown analysis type",
			language:     "pt",
			analysisType: models.AnalysisType("Ghost"),
			expected:     "Ghost",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.analysisType.ToTranslatedString(tt.language)

			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAnalysisStepIsValid(t *testing.T) {
	tests := []struct {
		name   string
		step   models.AnalysisStep
		expect bool
	}{
		{"FastQC", models.StepFastQC, true},
		{"Unicycler", models.StepUnicycler, true},
		{"Bakta", models.StepBakta, true},
		{"CheckM2", models.StepCheckM2, true},
		{"Kraken2", models.StepKraken2, true},
		{"Species", models.StepSpecies, true},
		{"Abricate", models.StepAbricate, true},
		{"Coverage", models.StepCoverage, true},
		{"Empty", models.AnalysisStep(""), false},
		{"Unknown", models.AnalysisStep("Unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expect, tt.step.IsValid())
		})
	}
}
