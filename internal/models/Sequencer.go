package models

import "github.com/google/uuid"

type Sequencer struct {
	ID       uuid.UUID
	Model    string
	Brand    string
	IsActive bool `json:"is_active"`
}
