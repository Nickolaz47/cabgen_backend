package presenters

import "github.com/CABGenOrg/cabgen_backend/internal/models"

type CountryAdminDetailResponse struct {
	Code  string         `json:"code"`
	Names models.JSONMap `json:"names"`
}

func ToCountryAdminDetailResponse(c *models.Country) CountryAdminDetailResponse {
	return CountryAdminDetailResponse{
		Code:  c.Code,
		Names: c.Names,
	}
}

func ToCountrySelectOption(c *models.Country, language string) SelectOption {
	if language == "" {
		language = "en"
	}

	return SelectOption{
		Value: c.Code,
		Label: c.Names[language],
	}
}

func ToCountrySelectOptions(countries []models.Country, language string) []SelectOption {
	opts := make([]SelectOption, len(countries))
	for i := range countries {
		opts[i] = ToCountrySelectOption(&countries[i], language)
	}
	return opts
}
