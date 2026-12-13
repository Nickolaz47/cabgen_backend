package dtos

import "github.com/CABGenOrg/cabgen_backend/internal/models"

type MicroorganismCreateInput struct {
	Taxon    models.Taxon      `json:"taxon" binding:"required"`
	Species  string            `json:"species" binding:"required,min=3,max=255"`
	Variety  map[string]string `json:"variety" binding:"omitempty,min=3"`
	IsActive bool              `json:"is_active"`
}

type MicroorganismUpdateInput struct {
	Taxon    *models.Taxon     `json:"taxon,omitempty" binding:"omitempty"`
	Species  *string           `json:"species,omitempty" binding:"omitempty,min=3,max=255"`
	Variety  map[string]string `json:"variety,omitempty" binding:"omitempty,min=3"`
	IsActive *bool             `json:"is_active,omitempty" binding:"omitempty"`
}
