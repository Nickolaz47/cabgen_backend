package models

import (
	"github.com/google/uuid"
)

type SampleSource struct {
	ID       uuid.UUID
	Names    JSONMap
	Groups   JSONMap
	IsActive bool `json:"is_active"`
}
