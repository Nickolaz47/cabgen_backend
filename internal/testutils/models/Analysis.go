package models

import (
	"encoding/json"
	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"time"

	rModels "github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type Analysis struct {
	ID string `gorm:"primaryKey;default:(hex(randomblob(16)))"`

	// Pipeline Control
	Type   rModels.AnalysisType   `gorm:"type:varchar(20);not null"`
	Status rModels.AnalysisStatus `gorm:"type:varchar(20);not null;default:'PENDING'"`
	Step   string                 `gorm:"type:varchar(20);default:''"`
	TaskID *string                `gorm:"type:varchar(255)"`

	// Results
	Metrics        json.RawMessage `gorm:"type:jsonb"`
	FastQC1        *string         `gorm:"type:varchar(255)"`
	FastQC2        *string         `gorm:"type:varchar(255)"`
	ResultsZipPath *string         `gorm:"type:varchar(255)"`

	// Run Metadata
	ErrorMessage *string `gorm:"type:text"`
	StartedAt    *time.Time
	FinishedAt   *time.Time

	// Datetime
	CreatedAt time.Time
	UpdatedAt time.Time

	// Foreign Keys
	SampleID string         `gorm:"type:not null;index"`
	Sample   rModels.Sample `gorm:"foreignKey:SampleID;references:ID;constraint:OnDelete:CASCADE"`
	UserID   string         `gorm:"type:not null;index"`
	User     rModels.User   `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

func NewAnalysis(
	id string, analysisType rModels.AnalysisType,
	analysisStatus rModels.AnalysisStatus, fastqc1, fastqc2,
	resultZipPath string, metrics map[string]any, errorMessage string,
	startedAt, finishedAt time.Time, sample rModels.Sample,
	user rModels.User) rModels.Analysis {

	var metricsBytes json.RawMessage
	if metrics != nil {
		bytes, err := json.Marshal(metrics)
		if err != nil {
			return rModels.Analysis{}
		}
		metricsBytes = json.RawMessage(bytes)
	}

	return rModels.Analysis{
		ID:             uuid.MustParse(id),
		Type:           analysisType,
		Status:         analysisStatus,
		FastQC1:        &fastqc1,
		FastQC2:        &fastqc2,
		Metrics:        metricsBytes,
		ResultsZipPath: &resultZipPath,
		ErrorMessage:   &errorMessage,
		StartedAt:      &startedAt,
		FinishedAt:     &finishedAt,
		SampleID:       sample.ID,
		Sample:         sample,
		UserID:         user.ID,
		User:           user,
	}
}

func CreateMockAnalysis() rModels.Analysis {
	fastqc1 := "/result/fastqc_reads1.html"
	fastqc2 := "/result/fastqc_reads2.html"
	startedAt := time.Date(2024, time.May, 11, 0, 0, 0, 0, time.UTC)
	sample := CreateMockSample()
	user := NewLoginUser()
	metrics := map[string]any{
		"coverage":        30.5,
		"completeness":    "95.89",
		"contamination":   "1.23",
		"contigs":         "312",
		"primary_species": "Acinetobacter sp",
		"mlst":            "ST502",
		"poli_mutations":  []string{"blaOXA-23"},
		"gene":            []string{"blaOXA-23", "armA"},
	}
	resultZipPath := "result.zip"
	var metricsBytes json.RawMessage
	bytes, err := json.Marshal(metrics)
	if err != nil {
		return rModels.Analysis{}
	}
	metricsBytes = json.RawMessage(bytes)

	return rModels.Analysis{
		ID:             uuid.New(),
		Type:           rModels.AnalysisTypeComplete,
		Status:         rModels.AnalysisStatusDone,
		Metrics:        metricsBytes,
		FastQC1:        &fastqc1,
		FastQC2:        &fastqc2,
		ResultsZipPath: &resultZipPath,
		StartedAt:      &startedAt,
		SampleID:       sample.ID,
		Sample:         sample,
		UserID:         user.ID,
		User:           user,
	}
}

func NewAnalysisCreateDTO(analysis rModels.Analysis) dtos.AnalysisCreateDTO {
	return dtos.AnalysisCreateDTO{
		Type:     analysis.Type,
		SampleID: analysis.Sample.ID,
		UserID:   analysis.User.ID,
	}
}
