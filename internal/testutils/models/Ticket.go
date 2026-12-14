package models

import (
	"time"

	rModels "github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/security"
	"github.com/google/uuid"
)

type Ticket struct {
	ID          uuid.UUID `gorm:"primaryKey;default:(hex(randomblob(16)))"`
	Name        string    `gorm:"not null"`
	Email       string    `gorm:"not null"`
	Institution string    `gorm:"not null"`
	Subject     string    `gorm:"not null"`
	Message     string    `gorm:"not null"`
	Status      string    `gorm:"not null;default:'OPEN'"`
	Language    string    `gorm:"type:varchar(2);not null;default:'en'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	AdminID     *string       `gorm:"index"`
	Admin       *rModels.User `gorm:"foreignKey:AdminID;references:ID;constraint:OnDelete:SET NULL"`
}

func NewTicket(
	ID, name, email, institution, subject, message string,
	admin *rModels.User) rModels.Ticket {
	ticket := rModels.Ticket{
		ID:              uuid.MustParse(ID),
		Name:            name,
		Email:           email,
		Institution:     institution,
		Subject:         subject,
		Message:         message,
		Status:          rModels.TicketStatusOpen,
		AccessTokenHash: security.HashToken(ID),
	}

	if admin != nil {
		ticket.AdminID = &admin.ID
		ticket.Admin = admin
	}

	return ticket
}
