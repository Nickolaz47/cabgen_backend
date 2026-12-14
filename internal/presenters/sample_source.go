package presenters

import (
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type SampleSourceAdminDetailResponse struct {
	ID       uuid.UUID         `json:"id"`
	Names    map[string]string `json:"names"`
	Groups   map[string]string `json:"groups"`
	IsActive bool              `json:"is_active"`
}

type SampleSourceAdminTableResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Group    string    `json:"group"`
	IsActive bool      `json:"is_active"`
}

func ToSampleSourceAdminDetailResponse(s *models.SampleSource) SampleSourceAdminDetailResponse {
	return SampleSourceAdminDetailResponse{
		ID:       s.ID,
		Names:    s.Names,
		Groups:   s.Groups,
		IsActive: s.IsActive,
	}
}

func ToSampleSourceAdminTableResponse(s *models.SampleSource, language string) SampleSourceAdminTableResponse {
	if language == "" {
		language = "en"
	}

	return SampleSourceAdminTableResponse{
		ID:       s.ID,
		Name:     s.Names[language],
		Group:    s.Groups[language],
		IsActive: s.IsActive,
	}
}

func ToSampleSourceAdminTableResponses(items []models.SampleSource, language string) []SampleSourceAdminTableResponse {
	responses := make([]SampleSourceAdminTableResponse, len(items))
	for i := range items {
		responses[i] = ToSampleSourceAdminTableResponse(&items[i], language)
	}
	return responses
}
