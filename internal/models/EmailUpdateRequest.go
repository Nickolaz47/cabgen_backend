package models

import (
	"time"

	"github.com/google/uuid"
)

type EmailUpdateRequest struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	OldEmail  string
	NewEmail  string
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

func (r *EmailUpdateRequest) IsExpired() bool {
	return time.Now().After(r.ExpiresAt)
}
