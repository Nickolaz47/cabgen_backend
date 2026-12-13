package models

import "github.com/google/uuid"

type Laboratory struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Abbreviation string    `json:"abbreviation"`
	IsActive     bool      `json:"is_active"`
}

type LaboratoryAdminTableResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Abbreviation string    `json:"abbreviation"`
	IsActive     bool      `json:"is_active"`
}

type LaboratoryFormResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Abbreviation string    `json:"abbreviation"`
}

func (s *Laboratory) ToAdminTableResponse() LaboratoryAdminTableResponse {
	return LaboratoryAdminTableResponse{
		ID:           s.ID,
		Name:         s.Name,
		Abbreviation: s.Abbreviation,
		IsActive:     s.IsActive,
	}
}

func (s *Laboratory) ToFormResponse() LaboratoryFormResponse {
	return LaboratoryFormResponse{
		ID:           s.ID,
		Name:         s.Name,
		Abbreviation: s.Abbreviation,
	}
}
