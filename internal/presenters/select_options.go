package presenters

import (
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type SelectOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type EnumSelectsResponse struct {
	Roles              []SelectOption `json:"roles"`
	Taxons             []SelectOption `json:"taxons"`
	Genders            []SelectOption `json:"genders"`
	HealthServiceTypes []SelectOption `json:"health_service_types"`
	AnalysisTypes      []SelectOption `json:"analysis_types"`
	Languages          []SelectOption `json:"languages"`
}

type FormSelectsResponse struct {
	Laboratories   []SelectOption `json:"laboratories"`
	Sequencers     []SelectOption `json:"sequencers"`
	HealthServices []SelectOption `json:"health_services"`
	Origins        []SelectOption `json:"origins"`
	Microorganisms []SelectOption `json:"microorganisms"`
	SampleSources  []SelectOption `json:"sample_sources"`
	Genders        []SelectOption `json:"genders"`
}

type AuditSelectOptionsResponse struct {
	Events []SelectOption `json:"events"`
	Users  []SelectOption `json:"users"`
}

func ToCitySelectOptions(cities []string, language string) []SelectOption {
	opts := make([]SelectOption, 0, len(cities)+1)
	for _, city := range cities {
		opts = append(opts, SelectOption{
			Label: city,
			Value: city,
		})
	}

	other, _ := models.ToTranslatedOptionKey("option.city.other", language)
	return append(opts, SelectOption{
		Label: other,
		Value: "Other",
	})
}

func ToEnumSelectsResponse(language string) EnumSelectsResponse {
	resp := EnumSelectsResponse{}
	localizer := i18n.NewLocalizer(translation.Bundle, language)

	for _, role := range models.UserRoles {
		resp.Roles = append(resp.Roles, SelectOption{
			Label: role.ToTranslatedString(language),
			Value: string(role),
		})
	}

	for _, taxon := range models.Taxons {
		resp.Taxons = append(resp.Taxons, SelectOption{
			Label: taxon.ToTranslatedString(language),
			Value: string(taxon),
		})
	}

	for _, gender := range models.Genders {
		resp.Genders = append(resp.Genders, SelectOption{
			Label: *gender.ToTranslatedString(language),
			Value: string(gender),
		})
	}

	for _, hsType := range models.HealthServiceTypes {
		resp.HealthServiceTypes = append(resp.HealthServiceTypes, SelectOption{
			Label: hsType.ToTranslatedString(language),
			Value: string(hsType),
		})
	}

	for _, aType := range models.AnalysisTypes {
		resp.AnalysisTypes = append(resp.AnalysisTypes, SelectOption{
			Label: aType.ToTranslatedString(language),
			Value: string(aType),
		})
	}

	for _, lang := range translation.Languages {
		messageID := "option.language." + lang
		label, err := localizer.Localize(&i18n.LocalizeConfig{
			MessageID: messageID,
		})
		if err != nil {
			label = messageID
		}
		resp.Languages = append(resp.Languages, SelectOption{
			Label: label,
			Value: lang,
		})
	}

	return resp
}

func ToFormSelectsResponse(data *models.FormSelects, language string) FormSelectsResponse {
	language = translation.ParseLanguage(language)
	resp := FormSelectsResponse{}

	translateLabel := func(label string) string {
		if !strings.HasPrefix(label, "option.") {
			return label
		}
		if translated, ok := models.ToTranslatedOptionKey(label, language); ok {
			return translated
		}
		return label
	}

	if data != nil {
		resp.Laboratories = make([]SelectOption, len(data.Laboratories))
		for i, lab := range data.Laboratories {
			resp.Laboratories[i] = SelectOption{
				Label: translateLabel(lab.Name),
				Value: lab.ID.String(),
			}
		}

		resp.Sequencers = make([]SelectOption, len(data.Sequencers))
		for i, seq := range data.Sequencers {
			resp.Sequencers[i] = SelectOption{
				Label: translateLabel(seq.Brand),
				Value: seq.ID.String(),
			}
		}

		resp.HealthServices = make([]SelectOption, len(data.HealthServices))
		for i, hs := range data.HealthServices {
			resp.HealthServices[i] = SelectOption{
				Label: translateLabel(hs.Name),
				Value: hs.ID.String(),
			}
		}

		resp.Origins = make([]SelectOption, len(data.Origins))
		for i, origin := range data.Origins {
			resp.Origins[i] = SelectOption{
				Label: translateLabel(origin.Names[language]),
				Value: origin.ID.String(),
			}
		}

		resp.Microorganisms = make([]SelectOption, len(data.Microorganisms))
		for i, micro := range data.Microorganisms {
			resp.Microorganisms[i] = SelectOption{
				Label: translateLabel(micro.Species + " " + micro.Variety[language]),
				Value: micro.ID.String(),
			}
		}

		resp.SampleSources = make([]SelectOption, len(data.SampleSources))
		for i, source := range data.SampleSources {
			resp.SampleSources[i] = SelectOption{
				Label: translateLabel(source.Names[language]),
				Value: source.ID.String(),
			}
		}
	}

	for _, gender := range models.Genders {
		resp.Genders = append(resp.Genders, SelectOption{
			Label: *gender.ToTranslatedString(language),
			Value: string(gender),
		})
	}

	return resp
}

func AuditEventSelectOptions() []SelectOption {
	opts := make([]SelectOption, len(models.AuditEvents))
	for i, event := range models.AuditEvents {
		opts[i] = SelectOption{Label: event, Value: event}
	}
	return opts
}

func ToAuditSelectOptionsResponse(users []models.User) AuditSelectOptionsResponse {
	userOptions := make([]SelectOption, len(users))
	for i, user := range users {
		userOptions[i] = SelectOption{
			Label: user.Username,
			Value: user.ID.String(),
		}
	}

	return AuditSelectOptionsResponse{
		Events: AuditEventSelectOptions(),
		Users:  userOptions,
	}
}
