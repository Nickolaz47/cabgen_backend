package dtos

import "github.com/google/uuid"

type CreateTicketInput struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Email       string `json:"email" binding:"required,email"`
	Institution string `json:"institution" binding:"required,max=150"`
	Subject     string `json:"subject" binding:"required,min=5,max=150"`
	Message     string `json:"message" binding:"required,min=10,max=2000"`
}

type CreateTicketMessageInput struct {
	Message string `json:"message" binding:"required,min=2,max=5000"`
}

type TicketFilter struct {
	Status  string     `form:"status"`
	AdminID *uuid.UUID `form:"admin,parser=encoding.TextUnmarshaler"`
}
