package models

import (
	"strings"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
)

type Gender string

const (
	Male        Gender = "Male"
	Female      Gender = "Female"
	Unspecified Gender = "Unspecified"
)

var (
	genderTranslations = map[Gender]map[string]string{
		Male: {
			"en": "Male", "es": "Masculino", "pt": "Masculino",
		},
		Female: {
			"en": "Female", "es": "Femenino", "pt": "Feminino",
		},
		Unspecified: {
			"en": "Unspecified", "es": "No especificado", "pt": "Não especificado",
		},
	}
)

func ToGender(value string) Gender {
	value = strings.ToLower(value)

	switch value {
	case "masculino", "male":
		return Male
	case "feminino", "female", "femenino":
		return Female
	default:
		return Unspecified
	}
}

func (g Gender) IsValid() bool {
	switch g {
	case Male, Female, Unspecified:
		return true
	default:
		return false
	}
}

func (g *Gender) ToTranslatedString(language string) *string {
	if g == nil {
		return nil
	}

	language = translation.ParseLanguage(language)

	translations, ok := genderTranslations[*g]
	if !ok {
		val := genderTranslations[Unspecified][language]
		return &val
	}

	val := translations[language]
	return &val
}

var Genders = []Gender{Female, Male, Unspecified}

var inNetworkTranslations = map[bool]map[string]string{
	true:  {"en": "Yes", "es": "Sí", "pt": "Sim"},
	false: {"en": "No", "es": "No", "pt": "Não"},
}

func ToTranslatedInNetwork(value bool, language string) string {
	language = translation.ParseLanguage(language)
	return inNetworkTranslations[value][language]
}

var otherMasculine = map[string]string{
	"en": "Other", "es": "Otro", "pt": "Outro",
}

var otherFeminine = map[string]string{
	"en": "Other", "es": "Otra", "pt": "Outra",
}

var optionKeyTranslations = map[string]map[string]string{
	"option.city.other":          otherFeminine,
	"option.sequencer.other":     otherMasculine,
	"option.laboratory.other":    otherMasculine,
	"option.healthService.other": otherMasculine,
}

func ToTranslatedOptionKey(key, language string) (string, bool) {
	language = translation.ParseLanguage(language)
	translations, ok := optionKeyTranslations[key]
	if !ok {
		return "", false
	}

	return translations[language], true
}

type Sample struct {
	ID             uuid.UUID
	OriginCode     string
	CollectionDate time.Time
	RunNumber      string
	RunDate        time.Time
	City           string
	Gender         *Gender
	DateOfBirth    *time.Time
	InNetwork      bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Fastq1         *string
	Fastq2         *string
	Fasta          *string
	// Foreign Keys
	CountryID       uint
	Country         Country
	UserID          uuid.UUID
	User            User
	OriginID        uuid.UUID
	Origin          Origin
	SampleSourceID  uuid.UUID
	SampleSource    SampleSource
	MicroorganismID uuid.UUID
	Microorganism   Microorganism
	SequencerID     uuid.UUID
	Sequencer       Sequencer
	LaboratoryID    uuid.UUID
	Laboratory      Laboratory
	HealthServiceID uuid.UUID
	HealthService   HealthService
}
