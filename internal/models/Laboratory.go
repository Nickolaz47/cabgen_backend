package models

import "github.com/google/uuid"

type Laboratory struct {
	ID           uuid.UUID
	Name         string
	Abbreviation string
	IsActive     bool `json:"is_active"`
}
