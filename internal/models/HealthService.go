package models

import (
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
)

type HealthServiceType string

const (
	Public  HealthServiceType = "Public"
	Private HealthServiceType = "Private"
)

func (h HealthServiceType) IsValid() bool {
	switch h {
	case Public, Private:
		return true
	default:
		return false
	}
}

var HealthServiceTypes = []HealthServiceType{Public, Private}

var healthServiceTypeTranslations = map[HealthServiceType]map[string]string{
	Public: {
		"en": "Public", "es": "Público", "pt": "Público",
	},
	Private: {
		"en": "Private", "es": "Privado", "pt": "Privado",
	},
}

func (h HealthServiceType) ToTranslatedString(language string) string {
	language = translation.ParseLanguage(language)

	translations, ok := healthServiceTypeTranslations[h]
	if !ok {
		return string(h)
	}

	return translations[language]
}

type HealthService struct {
	ID           uuid.UUID
	Name         string
	Type         HealthServiceType
	CountryID    uint
	Country      Country
	City         *string
	Contactant   *string
	ContactEmail *string
	ContactPhone *string
	IsActive     bool
}
