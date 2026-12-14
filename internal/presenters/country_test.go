package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/stretchr/testify/assert"
)

func TestToCountryAdminDetailResponse(t *testing.T) {
	mockCountry := testmodels.NewCountry("", nil)

	expected := presenters.CountryAdminDetailResponse{
		Code:  mockCountry.Code,
		Names: mockCountry.Names,
	}
	result := presenters.ToCountryAdminDetailResponse(&mockCountry)

	assert.Equal(t, expected, result)
}

func TestToCountrySelectOption(t *testing.T) {
	mockCountry := testmodels.NewCountry("", nil)
	lang := "en"

	expected := presenters.SelectOption{
		Value: mockCountry.Code,
		Label: mockCountry.Names[lang],
	}
	result := presenters.ToCountrySelectOption(&mockCountry, lang)

	assert.Equal(t, expected, result)
}
