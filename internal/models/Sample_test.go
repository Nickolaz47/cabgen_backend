package models_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToGender(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected models.Gender
	}{
		{
			name:     "String to Male",
			input:    "masculino",
			expected: models.Male,
		},
		{
			name:     "String to Female",
			input:    "femenino",
			expected: models.Female,
		},
		{
			name:     "String to Unspecified",
			input:    "any string",
			expected: models.Unspecified,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := models.ToGender(tt.input)

			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToTranslatedString(t *testing.T) {
	tests := []struct {
		name     string
		language string
		gender   models.Gender
		expected string
	}{
		{
			name:     "Male to portuguese",
			language: "pt",
			gender:   models.Male,
			expected: "Masculino",
		},
		{
			name:     "Female to spanish",
			language: "es",
			gender:   models.Female,
			expected: "Femenino",
		},
		{
			name:     "Unspecified to english",
			language: "en",
			gender:   models.Unspecified,
			expected: "Unspecified",
		},
		{
			name:     "Invalid language",
			language: "an",
			gender:   models.Male,
			expected: "Male",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.gender.ToTranslatedString(tt.language)
			assert.Equal(t, &tt.expected, result)
		})
	}

	t.Run("Gender is nil", func(t *testing.T) {
		var gender *models.Gender
		result := gender.ToTranslatedString("en")

		assert.Nil(t, result)
	})
}

func TestToTranslatedInNetwork(t *testing.T) {
	tests := []struct {
		name     string
		language string
		value    bool
		expected string
	}{
		{
			name:     "True to portuguese",
			language: "pt",
			value:    true,
			expected: "Sim",
		},
		{
			name:     "False to portuguese",
			language: "pt",
			value:    false,
			expected: "Não",
		},
		{
			name:     "True to english",
			language: "en",
			value:    true,
			expected: "Yes",
		},
		{
			name:     "False to spanish",
			language: "es",
			value:    false,
			expected: "No",
		},
		{
			name:     "Invalid language",
			language: "an",
			value:    true,
			expected: "Yes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := models.ToTranslatedInNetwork(tt.value, tt.language)

			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToTranslatedOptionKey(t *testing.T) {
	tests := []struct {
		name     string
		language string
		key      string
		expected string
	}{
		{
			name:     "City other to portuguese",
			language: "pt",
			key:      "option.city.other",
			expected: "Outra",
		},
		{
			name:     "City other to spanish",
			language: "es",
			key:      "option.city.other",
			expected: "Otra",
		},
		{
			name:     "Sequencer other to english",
			language: "en",
			key:      "option.sequencer.other",
			expected: "Other",
		},
		{
			name:     "Laboratory other to spanish",
			language: "es",
			key:      "option.laboratory.other",
			expected: "Otro",
		},
		{
			name:     "Health service other to portuguese",
			language: "pt",
			key:      "option.healthService.other",
			expected: "Outro",
		},
		{
			name:     "Invalid language",
			language: "an",
			key:      "option.city.other",
			expected: "Other",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, ok := models.ToTranslatedOptionKey(tt.key, tt.language)

			assert.True(t, ok)
			assert.Equal(t, tt.expected, result)
		})
	}

	t.Run("Unknown key", func(t *testing.T) {
		result, ok := models.ToTranslatedOptionKey("option.unknown.other", "pt")

		assert.False(t, ok)
		assert.Empty(t, result)
	})
}

func TestSampleToResponse(t *testing.T) {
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

	expected := models.SampleResponse{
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
	result := mockSample.ToResponse("")

	assert.Equal(t, expected, result)
}

func TestSampleCreateInputToDTO(t *testing.T) {
	mockSample := testmodels.CreateMockSample()

	input := testmodels.NewSampleCreateInput(mockSample)
	id := uuid.New()

	result := dtos.SampleCreateInputToDTO(input, id)

	assert.Equal(t, input.OriginCode, result.OriginCode)
	assert.Equal(t, input.CollectionDate, result.CollectionDate)
	assert.Equal(t, input.RunNumber, result.RunNumber)
	assert.Equal(t, input.RunDate, result.RunDate)
	assert.Equal(t, input.City, result.City)
	assert.Equal(t, input.Gender, result.Gender)
	assert.Equal(t, input.DateOfBirth, result.DateOfBirth)
	assert.Equal(t, *input.InNetwork, *result.InNetwork)
	assert.Equal(t, input.CountryCode, result.CountryCode)
	assert.Equal(t, id, result.UserID)
	assert.Equal(t, input.OriginID, result.OriginID)
	assert.Equal(t, input.SampleSourceID, result.SampleSourceID)
	assert.Equal(t, input.MicroorganismID, result.MicroorganismID)
	assert.Equal(t, input.SequencerID, result.SequencerID)
	assert.Equal(t, input.LaboratoryID, result.LaboratoryID)
	assert.Equal(t, input.HealthServiceID, result.HealthServiceID)
}

func TestAdminSampleCreateInputRawConversion(t *testing.T) {
	inNetwork := true

	input := dtos.AdminSampleCreateInput{
		OriginCode:      "A01",
		CollectionDate:  models.Date{Time: time.Date(2026, time.May, 20, 0, 0, 0, 0, time.UTC)},
		RunNumber:       "RUN-01",
		RunDate:         models.Date{Time: time.Date(2026, time.May, 25, 0, 0, 0, 0, time.UTC)},
		City:            "Maricá",
		InNetwork:       &inNetwork,
		CountryCode:     "BRA",
		UserID:          uuid.New(),
		OriginID:        uuid.New(),
		SampleSourceID:  uuid.New(),
		MicroorganismID: uuid.New(),
		SequencerID:     uuid.New(),
		LaboratoryID:    uuid.New(),
		HealthServiceID: uuid.New(),
	}

	result := dtos.SampleCreateDTO(input)

	assert.Equal(t, input.OriginCode, result.OriginCode)
	assert.Equal(t, input.CollectionDate, result.CollectionDate)
	assert.Equal(t, input.RunNumber, result.RunNumber)
	assert.Equal(t, input.RunDate, result.RunDate)
	assert.Equal(t, input.City, result.City)
	assert.Equal(t, input.Gender, result.Gender)
	assert.Equal(t, input.DateOfBirth, result.DateOfBirth)
	assert.Equal(t, input.InNetwork, result.InNetwork)
	assert.Equal(t, input.CountryCode, result.CountryCode)
	assert.Equal(t, input.UserID, result.UserID)
	assert.Equal(t, input.OriginID, result.OriginID)
	assert.Equal(t, input.SampleSourceID, result.SampleSourceID)
	assert.Equal(t, input.MicroorganismID, result.MicroorganismID)
	assert.Equal(t, input.SequencerID, result.SequencerID)
	assert.Equal(t, input.LaboratoryID, result.LaboratoryID)
	assert.Equal(t, input.HealthServiceID, result.HealthServiceID)
}
