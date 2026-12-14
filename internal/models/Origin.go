package models

import (
	"github.com/google/uuid"
)

type Origin struct {
	ID       uuid.UUID `json:"id"`
	Names    JSONMap   `json:"names"`
	IsActive bool      `json:"is_active"`
}
