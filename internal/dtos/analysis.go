package dtos

import (
	"encoding/json"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type AdminAnalysisCreateInput struct {
	Type     models.AnalysisType `json:"type" binding:"required"`
	SampleID uuid.UUID           `json:"sample_id" binding:"required"`
	UserID   uuid.UUID           `json:"user_id" binding:"required"`
}

type AnalysisCreateInput struct {
	Type     models.AnalysisType `json:"type" binding:"required"`
	SampleID uuid.UUID           `json:"sample_id" binding:"required"`
}

type AnalysisCreateDTO struct {
	Type     models.AnalysisType
	SampleID uuid.UUID
	UserID   uuid.UUID
}

func AnalysisCreateInputToDTO(i AnalysisCreateInput,
	userID uuid.UUID) AnalysisCreateDTO {
	return AnalysisCreateDTO{
		Type:     i.Type,
		SampleID: i.SampleID,
		UserID:   userID,
	}
}

type AdminAnalysisCreateBatchInput struct {
	Type      models.AnalysisType `json:"type" binding:"required"`
	SampleIDs []uuid.UUID         `json:"sample_ids" binding:"required,min=1"`
	UserID    uuid.UUID           `json:"user_id" binding:"required"`
}

type AnalysisCreateBatchInput struct {
	Type      models.AnalysisType `json:"type" binding:"required"`
	SampleIDs []uuid.UUID         `json:"sample_ids" binding:"required,min=1"`
}

type AnalysisCreateBatchDTO struct {
	Type      models.AnalysisType
	SampleIDs []uuid.UUID
	UserID    uuid.UUID
}

func AnalysisCreateBatchInputToDTO(i AnalysisCreateBatchInput,
	userID uuid.UUID) AnalysisCreateBatchDTO {
	return AnalysisCreateBatchDTO{
		Type:      i.Type,
		SampleIDs: i.SampleIDs,
		UserID:    userID,
	}
}

type AdminAnalysisUpdateInput struct {
	Status         *models.AnalysisStatus `json:"status" binding:"omitempty"`
	Metrics        *json.RawMessage       `json:"metrics" binding:"omitempty"`
	FastQC1        *string                `json:"fastqc1" binding:"omitempty"`
	FastQC2        *string                `json:"fastqc2" binding:"omitempty"`
	ResultsZipPath *string                `json:"results_zip_path" binding:"omitempty"`
	ErrorMessage   *string                `json:"error_message" binding:"omitempty"`
}

type AnalysisTSVDownloadInput struct {
	IDs []uuid.UUID `json:"ids" binding:"required,min=1"`
}

type AnalysisFilter struct {
	OriginCode string              `form:"originCode"`
	Type       models.AnalysisType `form:"type"`
	Username   string              `form:"username"`
}
