package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	TicketStatusOpen       = "OPEN"
	TicketStatusInProgress = "IN_PROGRESS"
	TicketStatusResolved   = "RESOLVED"
)

type Ticket struct {
	ID          uuid.UUID
	Name        string
	Email       string
	Institution string
	Subject     string
	Message     string
	Status      string
	Language    string
	CreatedAt   time.Time
	UpdatedAt   time.Time

	AdminID *uuid.UUID
	Admin   *User
}
