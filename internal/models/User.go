package models

import (
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
)

type UserRole string

const (
	Collaborator UserRole = "Collaborator"
	Admin        UserRole = "Admin"
)

func (r UserRole) IsValid() bool {
	switch r {
	case Collaborator, Admin:
		return true
	default:
		return false
	}
}

var UserRoles = []UserRole{Admin, Collaborator}

var roleTranslations = map[UserRole]map[string]string{
	Admin: {
		"en": "Admin", "es": "Administrador", "pt": "Administrador",
	},
	Collaborator: {
		"en": "Collaborator", "es": "Colaborador", "pt": "Colaborador",
	},
}

func (r UserRole) ToTranslatedString(language string) string {
	language = translation.ParseLanguage(language)

	translations, ok := roleTranslations[r]
	if !ok {
		return string(r)
	}

	return translations[language]
}

type User struct {
	ID              uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	Name            string    `gorm:"type:varchar(255);not null"`
	Username        string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	Email           string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	Password        string    `gorm:"type:varchar(255);not null"`
	CountryID       uint      `gorm:"not null"`
	Country         Country   `gorm:"foreignKey:CountryID;references:ID"`
	IsActive        bool      `gorm:"not null"`
	IsPartOfNetwork bool      `gorm:"not null;default:false"`
	UserRole        UserRole  `gorm:"type:varchar(20);not null"`
	Language        string    `gorm:"type:varchar(2);not null;default:'en'"`
	Interest        *string   `gorm:"type:varchar(255);default:null"`
	Role            *string   `gorm:"type:varchar(255);default:null"`
	Institution     *string   `gorm:"type:varchar(255);default:null"`
	CreatedBy       string    `gorm:"type:varchar(255);not null"`
	ActivatedBy     *string   `gorm:"type:varchar(255);default:null"`
	ActivatedOn     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type UserResponse struct {
	Name            string   `json:"name"`
	Username        string   `json:"username"`
	Email           string   `json:"email"`
	CountryCode     string   `json:"country_code"`
	Country         string   `json:"country"`
	Language        string   `json:"language"`
	UserRole        UserRole `json:"user_role"`
	IsPartOfNetwork bool     `json:"is_part_of_network"`
	Interest        *string  `json:"interest,omitempty"`
	Role            *string  `json:"role,omitempty"`
	Institution     *string  `json:"institution,omitempty"`
}

type AdminUserResponse struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Username        string     `json:"username"`
	Email           string     `json:"email"`
	CountryCode     string     `json:"country_code"`
	Country         string     `json:"country"`
	Language        string     `json:"language"`
	UserRole        UserRole   `json:"user_role"`
	IsActive        bool       `json:"is_active"`
	IsPartOfNetwork bool       `json:"is_part_of_network"`
	CreatedBy       string     `json:"created_by"`
	ActivatedBy     *string    `json:"activated_by"`
	ActivatedOn     *time.Time `json:"activated_on"`
	Interest        *string    `json:"interest,omitempty"`
	Role            *string    `json:"role,omitempty"`
	Institution     *string    `json:"institution,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u *User) ToResponse(language string) UserResponse {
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

func (u *User) ToAdminResponse(language string) AdminUserResponse {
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

func (u *User) ToToken() UserToken {
	return UserToken{
		ID:       u.ID,
		Username: u.Username,
		UserRole: u.UserRole,
	}
}
