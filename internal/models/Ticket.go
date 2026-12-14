package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	TicketStatusOpen       = "OPEN"
	TicketStatusInProgress = "IN_PROGRESS"
	TicketStatusResolved   = "RESOLVED"

	TicketMessageSenderCollaborator = "COLLABORATOR"
	TicketMessageSenderAdmin        = "ADMIN"
)

type Ticket struct {
	ID              uuid.UUID
	Name            string
	Email           string
	Institution     string
	Subject         string
	Message         string
	Status          string
	Language        string
	AccessTokenHash string
	CreatedAt       time.Time
	UpdatedAt       time.Time

	AdminID  *uuid.UUID
	Admin    *User
	Messages []TicketMessage
}

type TicketMessage struct {
	ID         uuid.UUID
	TicketID   uuid.UUID
	SenderType string
	AdminID    *uuid.UUID
	Admin      *User
	Message    string
	CreatedAt  time.Time
}
