package models

import (
	"github.com/google/uuid"
)

type Origin struct {
	ID       uuid.UUID
	Names    JSONMap
	IsActive bool `json:"is_active"`
}
