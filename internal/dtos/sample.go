package dtos

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type AdminSampleCreateInput struct {
	OriginCode     string         `json:"origin_code" binding:"required,min=3,max=255"`
	CollectionDate models.Date    `json:"collection_date" binding:"required"`
	RunNumber      string         `json:"run_number" binding:"required,max=50"`
	RunDate        models.Date    `json:"run_date" binding:"required"`
	City           string         `json:"city" binding:"required,min=3,max=255"`
	Gender         *models.Gender `json:"gender,omitempty" binding:"omitempty"`
	DateOfBirth    *models.Date   `json:"date_of_birth,omitempty" binding:"omitempty"`
	InNetwork      *bool          `json:"in_network" binding:"required"`
	// Foreign Keys
	CountryCode     string    `json:"country_code" binding:"required,len=3"`
	UserID          uuid.UUID `json:"user_id" binding:"required"`
	OriginID        uuid.UUID `json:"origin_id" binding:"required"`
	SampleSourceID  uuid.UUID `json:"sample_source_id" binding:"required"`
	MicroorganismID uuid.UUID `json:"microorganism_id" binding:"required"`
	SequencerID     uuid.UUID `json:"sequencer_id" binding:"required"`
	LaboratoryID    uuid.UUID `json:"laboratory_id" binding:"required"`
	HealthServiceID uuid.UUID `json:"health_service_id" binding:"required"`
}

type SampleCreateInput struct {
	OriginCode     string         `json:"origin_code" binding:"required,min=3,max=255"`
	CollectionDate models.Date    `json:"collection_date" binding:"required"`
	RunNumber      string         `json:"run_number" binding:"required,max=50"`
	RunDate        models.Date    `json:"run_date" binding:"required"`
	City           string         `json:"city" binding:"required,min=3,max=255"`
	Gender         *models.Gender `json:"gender,omitempty" binding:"omitempty"`
	DateOfBirth    *models.Date   `json:"date_of_birth,omitempty" binding:"omitempty"`
	InNetwork      *bool          `json:"in_network" binding:"required"`
	// Foreign Keys
	CountryCode     string    `json:"country_code" binding:"required,len=3"`
	OriginID        uuid.UUID `json:"origin_id" binding:"required"`
	SampleSourceID  uuid.UUID `json:"sample_source_id" binding:"required"`
	MicroorganismID uuid.UUID `json:"microorganism_id" binding:"required"`
	SequencerID     uuid.UUID `json:"sequencer_id" binding:"required"`
	LaboratoryID    uuid.UUID `json:"laboratory_id" binding:"required"`
	HealthServiceID uuid.UUID `json:"health_service_id" binding:"required"`
}

type SampleCreateDTO struct {
	OriginCode      string
	CollectionDate  models.Date
	RunNumber       string
	RunDate         models.Date
	City            string
	Gender          *models.Gender
	DateOfBirth     *models.Date
	InNetwork       *bool
	CountryCode     string
	UserID          uuid.UUID
	OriginID        uuid.UUID
	SampleSourceID  uuid.UUID
	MicroorganismID uuid.UUID
	SequencerID     uuid.UUID
	LaboratoryID    uuid.UUID
	HealthServiceID uuid.UUID
}

type AdminSampleUpdateInput struct {
	OriginCode     *string        `json:"origin_code,omitempty" binding:"omitempty,min=3,max=255"`
	CollectionDate *models.Date   `json:"collection_date" binding:"omitempty"`
	RunNumber      *string        `json:"run_number,omitempty" binding:"omitempty,max=50"`
	RunDate        *models.Date   `json:"run_date,omitempty" binding:"omitempty"`
	City           *string        `json:"city,omitempty" binding:"omitempty,min=3,max=255"`
	Gender         *models.Gender `json:"gender,omitempty" binding:"omitempty"`
	DateOfBirth    *models.Date   `json:"date_of_birth,omitempty" binding:"omitempty"`
	InNetwork      *bool          `json:"in_network,omitempty"`
	// Foreign Keys
	CountryCode     *string    `json:"country_code,omitempty" binding:"omitempty,len=3"`
	UserID          *uuid.UUID `json:"user_id,omitempty" binding:"omitempty"`
	OriginID        *uuid.UUID `json:"origin_id,omitempty" binding:"omitempty"`
	SampleSourceID  *uuid.UUID `json:"sample_source_id,omitempty" binding:"omitempty"`
	MicroorganismID *uuid.UUID `json:"microorganism_id,omitempty" binding:"omitempty"`
	SequencerID     *uuid.UUID `json:"sequencer_id,omitempty" binding:"omitempty"`
	LaboratoryID    *uuid.UUID `json:"laboratory_id,omitempty" binding:"omitempty"`
	HealthServiceID *uuid.UUID `json:"health_service_id,omitempty" binding:"omitempty"`
}

type SampleUpdateInput struct {
	OriginCode     *string        `json:"origin_code,omitempty" binding:"omitempty,min=3,max=255"`
	CollectionDate *models.Date   `json:"collection_date" binding:"omitempty"`
	RunNumber      *string        `json:"run_number,omitempty" binding:"omitempty,max=50"`
	RunDate        *models.Date   `json:"run_date,omitempty" binding:"omitempty"`
	City           *string        `json:"city,omitempty" binding:"omitempty,min=3,max=255"`
	Gender         *models.Gender `json:"gender,omitempty" binding:"omitempty"`
	DateOfBirth    *models.Date   `json:"date_of_birth,omitempty" binding:"omitempty"`
	InNetwork      *bool          `json:"in_network,omitempty"`
	// Foreign Keys
	CountryCode     *string    `json:"country_code,omitempty" binding:"omitempty,len=3"`
	OriginID        *uuid.UUID `json:"origin_id,omitempty" binding:"omitempty"`
	SampleSourceID  *uuid.UUID `json:"sample_source_id,omitempty" binding:"omitempty"`
	MicroorganismID *uuid.UUID `json:"microorganism_id,omitempty" binding:"omitempty"`
	SequencerID     *uuid.UUID `json:"sequencer_id,omitempty" binding:"omitempty"`
	LaboratoryID    *uuid.UUID `json:"laboratory_id,omitempty" binding:"omitempty"`
	HealthServiceID *uuid.UUID `json:"health_service_id,omitempty" binding:"omitempty"`
}

type SampleUpdateDTO struct {
	OriginCode      *string
	CollectionDate  *models.Date
	RunNumber       *string
	RunDate         *models.Date
	City            *string
	Gender          *models.Gender
	DateOfBirth     *models.Date
	InNetwork       *bool
	CountryCode     *string
	UserID          *uuid.UUID
	OriginID        *uuid.UUID
	SampleSourceID  *uuid.UUID
	MicroorganismID *uuid.UUID
	SequencerID     *uuid.UUID
	LaboratoryID    *uuid.UUID
	HealthServiceID *uuid.UUID
}

func SampleCreateInputToDTO(input SampleCreateInput, id uuid.UUID) SampleCreateDTO {
	return SampleCreateDTO{
		OriginCode:      input.OriginCode,
		CollectionDate:  input.CollectionDate,
		RunNumber:       input.RunNumber,
		RunDate:         input.RunDate,
		City:            input.City,
		Gender:          input.Gender,
		DateOfBirth:     input.DateOfBirth,
		InNetwork:       input.InNetwork,
		CountryCode:     input.CountryCode,
		UserID:          id,
		OriginID:        input.OriginID,
		SampleSourceID:  input.SampleSourceID,
		MicroorganismID: input.MicroorganismID,
		SequencerID:     input.SequencerID,
		LaboratoryID:    input.LaboratoryID,
		HealthServiceID: input.HealthServiceID,
	}
}

func SampleUpdateInputToDTO(input SampleUpdateInput, id uuid.UUID) SampleUpdateDTO {
	return SampleUpdateDTO{
		OriginCode:      input.OriginCode,
		CollectionDate:  input.CollectionDate,
		RunNumber:       input.RunNumber,
		RunDate:         input.RunDate,
		City:            input.City,
		Gender:          input.Gender,
		DateOfBirth:     input.DateOfBirth,
		InNetwork:       input.InNetwork,
		CountryCode:     input.CountryCode,
		UserID:          &id,
		OriginID:        input.OriginID,
		SampleSourceID:  input.SampleSourceID,
		MicroorganismID: input.MicroorganismID,
		SequencerID:     input.SequencerID,
		LaboratoryID:    input.LaboratoryID,
		HealthServiceID: input.HealthServiceID,
	}
}

type SampleAttachmentInput struct {
	Fastq1 *string `json:"fastq1" binding:"max=255"`
	Fastq2 *string `json:"fastq2" binding:"max=255"`
	Fasta  *string `json:"fasta" binding:"max=255"`
}
