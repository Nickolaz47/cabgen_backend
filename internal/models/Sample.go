package models

import (
	"fmt"
	"path/filepath"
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
	ID             uuid.UUID  `gorm:"type:uuid;default:uuidv7();primaryKey"`
	OriginCode     string     `gorm:"type:varchar(255);not null"`
	CollectionDate time.Time  `gorm:"type:date;not null"`
	RunNumber      string     `gorm:"type:varchar(255);not null"`
	RunDate        time.Time  `gorm:"type:date;not null"`
	City           string     `gorm:"type:varchar(255);not null"`
	Gender         *Gender    `gorm:"type:varchar(15);default:null"`
	DateOfBirth    *time.Time `gorm:"type:date;default:null"`
	InNetwork      bool       `gorm:"not null;default:false"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Fastq1         *string `gorm:"type:varchar(255);default:null"`
	Fastq2         *string `gorm:"type:varchar(255);default:null"`
	Fasta          *string `gorm:"type:varchar(255);default:null"`
	// Foreign Keys
	CountryID       uint          `gorm:"not null"`
	Country         Country       `gorm:"foreignKey:CountryID;references:ID"`
	UserID          uuid.UUID     `gorm:"not null"`
	User            User          `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	OriginID        uuid.UUID     `gorm:"type:uuid;not null"`
	Origin          Origin        `gorm:"foreignKey:OriginID;references:ID"`
	SampleSourceID  uuid.UUID     `gorm:"not null"`
	SampleSource    SampleSource  `gorm:"foreignKey:SampleSourceID;references:ID"`
	MicroorganismID uuid.UUID     `gorm:"not null"`
	Microorganism   Microorganism `gorm:"foreignKey:MicroorganismID;references:ID"`
	SequencerID     uuid.UUID     `gorm:"not null"`
	Sequencer       Sequencer     `gorm:"foreignKey:SequencerID;references:ID"`
	LaboratoryID    uuid.UUID     `gorm:"type:uuid;not null"`
	Laboratory      Laboratory    `gorm:"foreignKey:LaboratoryID;references:ID"`
	HealthServiceID uuid.UUID     `gorm:"not null"`
	HealthService   HealthService `gorm:"foreignKey:HealthServiceID;references:ID"`
}

type SampleResponse struct {
	ID             uuid.UUID  `json:"id"`
	CollectionDate time.Time  `json:"collection_date"`
	RunNumber      string     `json:"run_number"`
	RunDate        time.Time  `json:"run_date"`
	City           string     `json:"city"`
	OriginCode     string     `json:"origin_code"`
	Gender         *string    `json:"gender"`
	DateOfBirth    *time.Time `json:"date_of_birth"`
	InNetwork      bool       `json:"in_network"`
	Fastq1         *string    `json:"fastq1"`
	Fastq2         *string    `json:"fastq2"`
	Fasta          *string    `json:"fasta"`
	// Foreign Keys
	CountryCode   string `json:"country_code"`
	User          string `json:"user"`
	Origin        string `json:"origin"`
	SampleSource  string `json:"sample_source"`
	Microorganism string `json:"microorganism"`
	Sequencer     string `json:"sequencer"`
	Laboratory    string `json:"laboratory"`
	HealthService string `json:"health_service"`
}

func (s *Sample) ToResponse(language string) SampleResponse {
	language = translation.ParseLanguage(language)

	sequencer := s.Sequencer.Brand
	species := fmt.Sprintf("%s %s", s.Microorganism.Species,
		s.Microorganism.Variety[language])
	gender := s.Gender.ToTranslatedString(language)

	var fastq1Path, fastq2Path, fastaPath *string

	if s.Fastq1 != nil {
		path := filepath.Base(*s.Fastq1)
		fastq1Path = &path
	}
	if s.Fastq2 != nil {
		path := filepath.Base(*s.Fastq2)
		fastq2Path = &path
	}
	if s.Fasta != nil {
		path := filepath.Base(*s.Fasta)
		fastaPath = &path
	}

	return SampleResponse{
		ID:             s.ID,
		CollectionDate: s.CollectionDate,
		RunNumber:      s.RunNumber,
		RunDate:        s.RunDate,
		City:           s.City,
		OriginCode:     s.OriginCode,
		Gender:         gender,
		DateOfBirth:    s.DateOfBirth,
		InNetwork:      s.InNetwork,
		Fastq1:         fastq1Path,
		Fastq2:         fastq2Path,
		Fasta:          fastaPath,
		CountryCode:    s.Country.Code,
		User:           s.User.Username,
		Origin:         s.Origin.Names[language],
		SampleSource:   s.SampleSource.Names[language],
		Microorganism:  species,
		Sequencer:      sequencer,
		Laboratory:     s.Laboratory.Name,
		HealthService:  s.HealthService.Name,
	}
}
