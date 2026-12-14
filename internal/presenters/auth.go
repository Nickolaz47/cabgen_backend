package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type MeResponse struct {
	ID       uuid.UUID       `json:"id"`
	Username string          `json:"username"`
	UserRole models.UserRole `json:"user_role"`
}

func ToMeResponse(token *models.UserToken) MeResponse {
	return MeResponse{
		ID:       token.ID,
		Username: token.Username,
		UserRole: token.UserRole,
	}
}
