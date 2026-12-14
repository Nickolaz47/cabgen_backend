package presenters

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
)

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

func ToSampleResponse(s *models.Sample, language string) SampleResponse {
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

func ToSampleResponses(items []models.Sample, language string) []SampleResponse {
	responses := make([]SampleResponse, len(items))
	for i := range items {
		responses[i] = ToSampleResponse(&items[i], language)
	}
	return responses
}
