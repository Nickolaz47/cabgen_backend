package presenters_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToSampleResponse(t *testing.T) {
	mockUser := testmodels.NewLoginUser()
	mockCountry := mockUser.Country
	mockOrigin := testmodels.NewOrigin(uuid.New().String(),
		map[string]string{"pt": "Humano", "en": "Human", "es": "Humano"},
		true,
	)
	mockSampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Aspirado",
			"en": "Aspirated", "es": "Aspirado"},
		map[string]string{"pt": "Trato respiratório",
			"en": "Respiratory tract", "es": "Vías respiratorias"},
		true,
	)
	mockMicro := testmodels.NewMicroorganism(
		uuid.NewString(), models.Bacteria, "Neisseria meningitidis",
		map[string]string{
			"pt": "Sorogrupo B", "en": "Serogroup B", "es": "Serogrupo B"}, true,
	)
	mockSequencer := models.Sequencer{
		ID:       uuid.New(),
		Brand:    "Illumina",
		Model:    "MySeq",
		IsActive: true,
	}
	mockLab := models.Laboratory{
		ID:           uuid.New(),
		Name:         "Laboratorio Central do Rio de Janeiro",
		Abbreviation: "LACEN/RJ",
		IsActive:     true,
	}
	mockHealthService := models.HealthService{
		ID:           uuid.New(),
		Name:         "Laboratorio Central do Rio de Janeiro",
		Type:         "Public",
		CountryID:    mockCountry.ID,
		Country:      mockCountry,
		City:         nil,
		Contactant:   nil,
		ContactEmail: nil,
		ContactPhone: nil,
		IsActive:     true,
	}

	id := uuid.New()
	date := time.Date(2024, time.May, 11, 0, 0, 0, 0, time.UTC)

	mockSample := testmodels.NewSample(
		id.String(), date, "R1", date, "", "A01", models.Male, date,
		"sequences/read1.fastq", "sequences/read2.fastq",
		"sequences/read.fasta", mockCountry,
		mockUser, mockOrigin, mockSampleSource, mockMicro, mockSequencer,
		mockLab, mockHealthService,
	)
	language := "en"

	fastq1 := filepath.Base(*mockSample.Fastq1)
	fastq2 := filepath.Base(*mockSample.Fastq2)
	fasta := filepath.Base(*mockSample.Fasta)

	expected := presenters.SampleResponse{
		ID:             id,
		CollectionDate: date,
		RunNumber:      mockSample.RunNumber,
		RunDate:        mockSample.RunDate,
		City:           mockSample.City,
		OriginCode:     mockSample.OriginCode,
		Gender:         mockSample.Gender.ToTranslatedString(language),
		DateOfBirth:    &date,
		Fastq1:         &fastq1,
		Fastq2:         &fastq2,
		Fasta:          &fasta,
		CountryCode:    mockCountry.Code,
		User:           mockUser.Username,
		Origin:         mockOrigin.Names[language],
		SampleSource:   mockSampleSource.Names[language],
		Microorganism:  mockMicro.Species + " " + mockMicro.Variety[language],
		Sequencer:      mockSequencer.Brand,
		Laboratory:     mockLab.Name,
		HealthService:  mockHealthService.Name,
	}
	result := presenters.ToSampleResponse(&mockSample, "")

	assert.Equal(t, expected, result)
}
