package presenters

import (
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type UserResponse struct {
	Name            string          `json:"name"`
	Username        string          `json:"username"`
	Email           string          `json:"email"`
	CountryCode     string          `json:"country_code"`
	Country         string          `json:"country"`
	Language        string          `json:"language"`
	UserRole        models.UserRole `json:"user_role"`
	IsPartOfNetwork bool            `json:"is_part_of_network"`
	Interest        *string         `json:"interest,omitempty"`
	Role            *string         `json:"role,omitempty"`
	Institution     *string         `json:"institution,omitempty"`
}

type AdminUserResponse struct {
	ID              uuid.UUID       `json:"id"`
	Name            string          `json:"name"`
	Username        string          `json:"username"`
	Email           string          `json:"email"`
	CountryCode     string          `json:"country_code"`
	Country         string          `json:"country"`
	Language        string          `json:"language"`
	UserRole        models.UserRole `json:"user_role"`
	IsActive        bool            `json:"is_active"`
	IsPartOfNetwork bool            `json:"is_part_of_network"`
	CreatedBy       string          `json:"created_by"`
	ActivatedBy     *string         `json:"activated_by"`
	ActivatedOn     *time.Time      `json:"activated_on"`
	Interest        *string         `json:"interest,omitempty"`
	Role            *string         `json:"role,omitempty"`
	Institution     *string         `json:"institution,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func ToUserResponse(u *models.User, language string) UserResponse {
	if language == "" {
		language = "en"
	}

	countryName := u.Country.Names[language]
	return UserResponse{
		Name:            u.Name,
		Username:        u.Username,
		Email:           u.Email,
		CountryCode:     u.Country.Code,
		Country:         countryName,
		Language:        u.Language,
		UserRole:        u.UserRole,
		IsPartOfNetwork: u.IsPartOfNetwork,
		Interest:        u.Interest,
		Role:            u.Role,
		Institution:     u.Institution,
	}
}

func ToAdminUserResponse(u *models.User, language string) AdminUserResponse {
	if language == "" {
		language = "en"
	}

	countryName := u.Country.Names[language]
	return AdminUserResponse{
		ID:              u.ID,
		Name:            u.Name,
		Username:        u.Username,
		Email:           u.Email,
		CountryCode:     u.Country.Code,
		Country:         countryName,
		Language:        u.Language,
		UserRole:        u.UserRole,
		IsActive:        u.IsActive,
		IsPartOfNetwork: u.IsPartOfNetwork,
		CreatedBy:       u.CreatedBy,
		ActivatedBy:     u.ActivatedBy,
		ActivatedOn:     u.ActivatedOn,
		Interest:        u.Interest,
		Role:            u.Role,
		Institution:     u.Institution,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}

func ToAdminUserResponses(items []models.User, language string) []AdminUserResponse {
	responses := make([]AdminUserResponse, len(items))
	for i := range items {
		responses[i] = ToAdminUserResponse(&items[i], language)
	}
	return responses
}
