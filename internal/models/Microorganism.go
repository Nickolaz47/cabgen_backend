package models

import (
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
)

type Taxon string

const (
	Bacteria Taxon = "Bacteria"
	Virus    Taxon = "Virus"
	Protozoa Taxon = "Protozoa"
	Fungi    Taxon = "Fungi"
)

func (t Taxon) IsValid() bool {
	switch t {
	case Bacteria, Virus, Protozoa, Fungi:
		return true
	default:
		return false
	}
}

var Taxons = []Taxon{Bacteria, Fungi, Protozoa, Virus}

var taxonTranslations = map[Taxon]map[string]string{
	Bacteria: {
		"en": "Bacteria", "es": "Bacteria", "pt": "Bactéria",
	},
	Fungi: {
		"en": "Fungi", "es": "Hongos", "pt": "Fungos",
	},
	Protozoa: {
		"en": "Protozoa", "es": "Protozoa", "pt": "Protozoa",
	},
	Virus: {
		"en": "Virus", "es": "Virus", "pt": "Vírus",
	},
}

func (t Taxon) ToTranslatedString(language string) string {
	language = translation.ParseLanguage(language)

	translations, ok := taxonTranslations[t]
	if !ok {
		return string(t)
	}

	return translations[language]
}

type Microorganism struct {
	ID       uuid.UUID
	Taxon    Taxon
	Species  string
	Variety  JSONMap
	IsActive bool `json:"is_active"`
}
