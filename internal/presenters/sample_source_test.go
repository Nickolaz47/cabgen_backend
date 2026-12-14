package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToSampleSourceAdminDetailResponse(t *testing.T) {
	mockSampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Aspirado", "en": "Aspirated", "es": "Aspirado"},
		map[string]string{"pt": "Trato respiratório", "en": "Respiratory tract", "es": "Vías respiratorias"},
		true,
	)

	expected := presenters.SampleSourceAdminDetailResponse{
		ID:       mockSampleSource.ID,
		Names:    mockSampleSource.Names,
		Groups:   mockSampleSource.Groups,
		IsActive: mockSampleSource.IsActive,
	}
	result := presenters.ToSampleSourceAdminDetailResponse(&mockSampleSource)

	assert.Equal(t, expected, result)
}

func TestToSampleSourceAdminTableResponse(t *testing.T) {
	mockSampleSource := testmodels.NewSampleSource(
		uuid.NewString(),
		map[string]string{"pt": "Aspirado", "en": "Aspirated", "es": "Aspirado"},
		map[string]string{"pt": "Trato respiratório", "en": "Respiratory tract", "es": "Vías respiratorias"},
		true,
	)

	language := "en"
	expected := presenters.SampleSourceAdminTableResponse{
		ID:       mockSampleSource.ID,
		Name:     mockSampleSource.Names[language],
		Group:    mockSampleSource.Groups[language],
		IsActive: mockSampleSource.IsActive,
	}
	result := presenters.ToSampleSourceAdminTableResponse(&mockSampleSource, language)

	assert.Equal(t, expected, result)
}
