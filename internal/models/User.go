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
	ID              uuid.UUID
	Name            string
	Username        string
	Email           string
	Password        string
	CountryID       uint
	Country         Country
	IsActive        bool
	IsPartOfNetwork bool
	UserRole        UserRole
	Language        string
	Interest        *string
	Role            *string
	Institution     *string
	CreatedBy       string
	ActivatedBy     *string
	ActivatedOn     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (u *User) ToToken() UserToken {
	return UserToken{
		ID:       u.ID,
		Username: u.Username,
		UserRole: u.UserRole,
	}
}
