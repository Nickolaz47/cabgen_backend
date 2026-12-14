package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToCitySelectOptions(t *testing.T) {
	opts := presenters.ToCitySelectOptions([]string{"Rio de Janeiro", "São Paulo"}, "pt")

	assert.Len(t, opts, 3)
	assert.Equal(t, presenters.SelectOption{Label: "Rio de Janeiro", Value: "Rio de Janeiro"}, opts[0])
	assert.Equal(t, presenters.SelectOption{Label: "São Paulo", Value: "São Paulo"}, opts[1])
	assert.Equal(t, presenters.SelectOption{Label: "Outra", Value: "Other"}, opts[2])
}

func TestToEnumSelectsResponse(t *testing.T) {
	translation.LoadTranslation()

	tests := []struct {
		language string
		expected presenters.EnumSelectsResponse
	}{
		{
			language: "pt",
			expected: presenters.EnumSelectsResponse{
				Roles: []presenters.SelectOption{
					{Label: "Administrador", Value: "Admin"},
					{Label: "Colaborador", Value: "Collaborator"},
				},
				Taxons: []presenters.SelectOption{
					{Label: "Bactéria", Value: "Bacteria"},
					{Label: "Fungos", Value: "Fungi"},
					{Label: "Protozoa", Value: "Protozoa"},
					{Label: "Vírus", Value: "Virus"},
				},
				Genders: []presenters.SelectOption{
					{Label: "Feminino", Value: "Female"},
					{Label: "Masculino", Value: "Male"},
					{Label: "Não especificado", Value: "Unspecified"},
				},
				HealthServiceTypes: []presenters.SelectOption{
					{Label: "Público", Value: "Public"},
					{Label: "Privado", Value: "Private"},
				},
				AnalysisTypes: []presenters.SelectOption{
					{Label: "Qualidade", Value: "FASTQC"},
					{Label: "Genômica", Value: "GENOME"},
					{Label: "Completa", Value: "COMPLETE"},
				},
				Languages: []presenters.SelectOption{
					{Label: "Português", Value: "pt"},
					{Label: "Inglês", Value: "en"},
					{Label: "Espanhol", Value: "es"},
				},
			},
		},
		{
			language: "en",
			expected: presenters.EnumSelectsResponse{
				Roles: []presenters.SelectOption{
					{Label: "Admin", Value: "Admin"},
					{Label: "Collaborator", Value: "Collaborator"},
				},
				Taxons: []presenters.SelectOption{
					{Label: "Bacteria", Value: "Bacteria"},
					{Label: "Fungi", Value: "Fungi"},
					{Label: "Protozoa", Value: "Protozoa"},
					{Label: "Virus", Value: "Virus"},
				},
				Genders: []presenters.SelectOption{
					{Label: "Female", Value: "Female"},
					{Label: "Male", Value: "Male"},
					{Label: "Unspecified", Value: "Unspecified"},
				},
				HealthServiceTypes: []presenters.SelectOption{
					{Label: "Public", Value: "Public"},
					{Label: "Private", Value: "Private"},
				},
				AnalysisTypes: []presenters.SelectOption{
					{Label: "Quality", Value: "FASTQC"},
					{Label: "Genomic", Value: "GENOME"},
					{Label: "Complete", Value: "COMPLETE"},
				},
				Languages: []presenters.SelectOption{
					{Label: "Portuguese", Value: "pt"},
					{Label: "English", Value: "en"},
					{Label: "Spanish", Value: "es"},
				},
			},
		},
		{
			language: "es",
			expected: presenters.EnumSelectsResponse{
				Roles: []presenters.SelectOption{
					{Label: "Administrador", Value: "Admin"},
					{Label: "Colaborador", Value: "Collaborator"},
				},
				Taxons: []presenters.SelectOption{
					{Label: "Bacteria", Value: "Bacteria"},
					{Label: "Hongos", Value: "Fungi"},
					{Label: "Protozoa", Value: "Protozoa"},
					{Label: "Virus", Value: "Virus"},
				},
				Genders: []presenters.SelectOption{
					{Label: "Femenino", Value: "Female"},
					{Label: "Masculino", Value: "Male"},
					{Label: "No especificado", Value: "Unspecified"},
				},
				HealthServiceTypes: []presenters.SelectOption{
					{Label: "Público", Value: "Public"},
					{Label: "Privado", Value: "Private"},
				},
				AnalysisTypes: []presenters.SelectOption{
					{Label: "Calidad", Value: "FASTQC"},
					{Label: "Genómica", Value: "GENOME"},
					{Label: "Completo", Value: "COMPLETE"},
				},
				Languages: []presenters.SelectOption{
					{Label: "Portugués", Value: "pt"},
					{Label: "Inglés", Value: "en"},
					{Label: "Español", Value: "es"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.language, func(t *testing.T) {
			result := presenters.ToEnumSelectsResponse(tt.language)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToFormSelectsResponse(t *testing.T) {
	labID := uuid.New()
	seqID := uuid.New()
	hsID := uuid.New()
	originID := uuid.New()
	microID := uuid.New()
	sourceID := uuid.New()

	data := &models.FormSelects{
		Laboratories: []models.Laboratory{{ID: labID, Name: "option.laboratory.other", IsActive: true}},
		Sequencers:   []models.Sequencer{{ID: seqID, Brand: "Illumina", IsActive: true}},
		HealthServices: []models.HealthService{
			{ID: hsID, Name: "Hospital A", IsActive: true},
		},
		Origins: []models.Origin{
			{ID: originID, Names: models.JSONMap{"en": "Human", "pt": "Humano"}, IsActive: true},
		},
		Microorganisms: []models.Microorganism{
			{ID: microID, Species: "Acinetobacter", Variety: models.JSONMap{"en": "baumannii"}, IsActive: true},
		},
		SampleSources: []models.SampleSource{
			{ID: sourceID, Names: models.JSONMap{"en": "Blood"}, IsActive: true},
		},
	}

	resp := presenters.ToFormSelectsResponse(data, "pt")
	assert.Equal(t, []presenters.SelectOption{{Label: "Outro", Value: labID.String()}}, resp.Laboratories)
	assert.Equal(t, []presenters.SelectOption{{Label: "Illumina", Value: seqID.String()}}, resp.Sequencers)
	assert.Equal(t, []presenters.SelectOption{{Label: "Hospital A", Value: hsID.String()}}, resp.HealthServices)
	assert.Equal(t, []presenters.SelectOption{{Label: "Humano", Value: originID.String()}}, resp.Origins)
	assert.Equal(t, []presenters.SelectOption{{Label: "Acinetobacter ", Value: microID.String()}}, resp.Microorganisms)
	assert.NotEmpty(t, resp.Genders)
}
