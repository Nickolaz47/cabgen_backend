package models_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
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
