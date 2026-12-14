package validations

import (
	"errors"
	"strconv"
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	sanitize "github.com/mrz1836/go-sanitize"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type Model interface {
	dtos.UserRegisterInput | dtos.LoginInput |
		dtos.UserUpdateInput | dtos.AdminUserCreateInput |
		dtos.AdminUserUpdateInput | dtos.OriginCreateInput |
		dtos.OriginUpdateInput | dtos.SequencerCreateInput |
		dtos.SequencerUpdateInput | dtos.SampleSourceCreateInput |
		dtos.SampleSourceUpdateInput | dtos.LaboratoryCreateInput |
		dtos.LaboratoryUpdateInput | dtos.CountryCreateInput |
		dtos.CountryUpdateInput | dtos.MicroorganismCreateInput |
		dtos.MicroorganismUpdateInput | dtos.HealthServiceCreateInput |
		dtos.HealthServiceUpdateInput | dtos.AdminSampleCreateInput |
		dtos.AdminSampleUpdateInput | dtos.SampleCreateInput |
		dtos.SampleUpdateInput | dtos.SampleAttachmentInput |
		dtos.AnalysisCreateInput | dtos.AdminAnalysisCreateInput |
		dtos.AdminAnalysisUpdateInput | dtos.AnalysisTSVDownloadInput |
		dtos.AnalysisCreateBatchInput | dtos.AdminAnalysisCreateBatchInput |
		dtos.CreateTicketInput | dtos.CreateTicketMessageInput |
		dtos.ForgotPasswordInput | dtos.ResetPasswordInput |
		dtos.UpdatePasswordInput | dtos.RequestEmailUpdateInput |
		dtos.ConfirmEmailUpdateInput | dtos.AdminSendEmailInput |
		dtos.AdminDirectEmailInput
}

func Validate[T Model](
	c *gin.Context, localizer *i18n.Localizer, model *T) (string, bool) {
	if err := c.ShouldBindJSON(model); err != nil {
		return validationMsg(localizer, err), false
	}

	return ValidateStruct(localizer, model)
}

func ValidateStruct[T Model](localizer *i18n.Localizer,
	model *T) (string, bool) {
	if err := binding.Validator.ValidateStruct(model); err != nil {
		return validationMsg(localizer, err), false
	}

	SanitizeInput(model)

	return validateRequiredDates(model, localizer)
}

func validationMsg(localizer *i18n.Localizer, err error) string {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		validationErr := ve[0]
		tag := validationErr.Tag()
		field := validationErr.Field()
		data := map[string]any{"Param": validationErr.Param()}

		namespace := validationErr.StructNamespace()
		structName := strings.SplitN(namespace, ".", 2)[0]

		specificKey := "validation." + structName + "." + field + "." + tag
		if msg := getResponseOrEmpty(localizer, specificKey,
			data); msg != "" {
			return msg
		}

		genericKey := "validation." + field + "." + tag
		return responses.GetResponseWithData(localizer, genericKey, data)
	}

	return responses.GetResponse(localizer, responses.ValidationGeneric)
}

func validateRequiredDates[T Model](
	model *T, localizer *i18n.Localizer) (string, bool) {
	switch m := any(*model).(type) {
	case dtos.AdminSampleCreateInput:
		if m.CollectionDate.IsZero() {
			return responses.GetResponse(localizer,
				"validation.CollectionDate.required"), false
		}
		if m.RunDate.IsZero() {
			return responses.GetResponse(localizer,
				"validation.RunDate.required"), false
		}
	case dtos.SampleCreateInput:
		if m.CollectionDate.IsZero() {
			return responses.GetResponse(localizer,
				"validation.CollectionDate.required"), false
		}
		if m.RunDate.IsZero() {
			return responses.GetResponse(localizer,
				"validation.RunDate.required"), false
		}
	}
	return "", true
}

func getResponseOrEmpty(localizer *i18n.Localizer, key string,
	data map[string]any) string {
	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    key,
		TemplateData: data,
	})
	if err != nil || msg == "" {
		return ""
	}
	return msg
}

func SanitizeInput(model any) {
	switch m := model.(type) {
	case *dtos.UserRegisterInput:
		m.Name = strings.TrimSpace(sanitize.FormalName(m.Name))
		m.Username = strings.ToLower(strings.TrimSpace(m.Username))
		m.Email = sanitize.Email(m.Email, false)
		m.ConfirmEmail = sanitize.Email(m.ConfirmEmail, false)
		m.CountryCode = strings.TrimSpace(m.CountryCode)
		sanitizePtr(m.Interest)
		sanitizePtr(m.Role)
		sanitizePtr(m.Institution)
	case *dtos.UserUpdateInput:
		sanitizeFormalNamePtr(m.Name)
		sanitizeLowerPtr(m.Username)
		sanitizePtr(m.CountryCode)
		sanitizePtr(m.Interest)
		sanitizePtr(m.Role)
		sanitizePtr(m.Institution)
	case *dtos.AdminUserCreateInput:
		m.Name = strings.TrimSpace(sanitize.FormalName(m.Name))
		m.Username = strings.ToLower(strings.TrimSpace(m.Username))
		m.Email = sanitize.Email(m.Email, false)
		m.CountryCode = strings.TrimSpace(m.CountryCode)
		sanitizePtr(m.Interest)
		sanitizePtr(m.Role)
		sanitizePtr(m.Institution)
	case *dtos.AdminUserUpdateInput:
		sanitizeFormalNamePtr(m.Name)
		sanitizeLowerPtr(m.Username)
		sanitizeEmailPtr(m.Email)
		sanitizePtr(m.CountryCode)
		sanitizePtr(m.Interest)
		sanitizePtr(m.Role)
		sanitizePtr(m.Institution)
	case *dtos.LoginInput:
		m.Username = strings.ToLower(strings.TrimSpace(m.Username))
	case *dtos.CreateTicketInput:
		m.Name = strings.TrimSpace(sanitize.FormalName(m.Name))
		m.Email = sanitize.Email(m.Email, false)
		m.Institution = strings.TrimSpace(m.Institution)
		m.Subject = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(m.Subject)))
		m.Message = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(m.Message)))
	case *dtos.CreateTicketMessageInput:
		m.Message = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(m.Message)))
	case *dtos.AdminSendEmailInput:
		m.Subject = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(m.Subject)))
		m.Body = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(m.Body)))
	case *dtos.AdminDirectEmailInput:
		m.Email = sanitize.Email(m.Email, false)
		m.Subject = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(m.Subject)))
		m.Body = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(m.Body)))
	case *dtos.AdminSampleCreateInput:
		m.OriginCode = strings.TrimSpace(m.OriginCode)
		m.RunNumber = strings.TrimSpace(m.RunNumber)
		m.CountryCode = strings.TrimSpace(m.CountryCode)
		m.City = strings.TrimSpace(m.City)
	case *dtos.SampleCreateInput:
		m.OriginCode = strings.TrimSpace(m.OriginCode)
		m.RunNumber = strings.TrimSpace(m.RunNumber)
		m.CountryCode = strings.TrimSpace(m.CountryCode)
		m.City = strings.TrimSpace(m.City)
	case *dtos.AdminSampleUpdateInput:
		sanitizePtr(m.OriginCode)
		sanitizePtr(m.RunNumber)
		sanitizePtr(m.CountryCode)
		sanitizePtr(m.City)
	case *dtos.SampleUpdateInput:
		sanitizePtr(m.OriginCode)
		sanitizePtr(m.RunNumber)
		sanitizePtr(m.CountryCode)
		sanitizePtr(m.City)
	case *dtos.SampleAttachmentInput:
		sanitizePtr(m.Fastq1)
		sanitizePtr(m.Fastq2)
		sanitizePtr(m.Fasta)
	case *dtos.SequencerCreateInput:
		m.Model = strings.TrimSpace(m.Model)
		m.Brand = strings.TrimSpace(m.Brand)
	case *dtos.SequencerUpdateInput:
		sanitizePtr(m.Model)
		sanitizePtr(m.Brand)
	case *dtos.LaboratoryCreateInput:
		m.Name = strings.TrimSpace(m.Name)
		m.Abbreviation = strings.TrimSpace(m.Abbreviation)
	case *dtos.LaboratoryUpdateInput:
		sanitizePtr(m.Name)
		sanitizePtr(m.Abbreviation)
	case *dtos.MicroorganismCreateInput:
		m.Species = strings.TrimSpace(m.Species)
		sanitizeMapValues(m.Variety)
	case *dtos.MicroorganismUpdateInput:
		sanitizePtr(m.Species)
		sanitizeMapValues(m.Variety)
	case *dtos.HealthServiceCreateInput:
		m.Name = strings.TrimSpace(m.Name)
		m.Type = models.HealthServiceType(strings.TrimSpace(string(m.Type)))
		m.CountryCode = strings.TrimSpace(m.CountryCode)
		sanitizePtr(m.City)
		sanitizePtr(m.Contactant)
		sanitizeEmailPtr(m.ContactEmail)
		sanitizePhonePtr(m.ContactPhone)
	case *dtos.HealthServiceUpdateInput:
		sanitizePtr(m.Name)
		sanitizeTrimHealthServiceTypePtr(m.Type)
		sanitizePtr(m.CountryCode)
		sanitizePtr(m.City)
		sanitizePtr(m.Contactant)
		sanitizeEmailPtr(m.ContactEmail)
		sanitizePhonePtr(m.ContactPhone)
	case *dtos.CountryCreateInput:
		m.Code = strings.TrimSpace(m.Code)
		sanitizeMapValues(m.Names)
	case *dtos.CountryUpdateInput:
		sanitizePtr(m.Code)
		sanitizeMapValues(m.Names)
	case *dtos.OriginCreateInput:
		sanitizeMapValues(m.Names)
	case *dtos.OriginUpdateInput:
		sanitizeMapValues(m.Names)
	case *dtos.SampleSourceCreateInput:
		sanitizeMapValues(m.Names)
		sanitizeMapValues(m.Groups)
	case *dtos.SampleSourceUpdateInput:
		sanitizeMapValues(m.Names)
		sanitizeMapValues(m.Groups)
	case *dtos.ForgotPasswordInput:
		m.Email = sanitize.Email(m.Email, false)
	case *dtos.ResetPasswordInput:
		m.Token = strings.TrimSpace(m.Token)
	case *dtos.RequestEmailUpdateInput:
		m.NewEmail = sanitize.Email(m.NewEmail, false)
		m.ConfirmNewEmail = sanitize.Email(m.ConfirmNewEmail, false)
	case *dtos.ConfirmEmailUpdateInput:
		m.Token = strings.TrimSpace(m.Token)
	case *dtos.AdminAnalysisUpdateInput:
		sanitizePtr(m.FastQC1)
		sanitizePtr(m.FastQC2)
		sanitizePtr(m.ResultsZipPath)
		sanitizePtr(m.ErrorMessage)
	}
}

func sanitizePtr(s *string) {
	if s != nil {
		trimmed := strings.TrimSpace(*s)
		*s = trimmed
	}
}

func sanitizeLowerPtr(s *string) {
	if s != nil {
		*s = strings.ToLower(strings.TrimSpace(*s))
	}
}

func sanitizeFormalNamePtr(s *string) {
	if s != nil {
		*s = strings.TrimSpace(sanitize.FormalName(*s))
	}
}

func sanitizeEmailPtr(s *string) {
	if s != nil {
		*s = sanitize.Email(*s, false)
	}
}

func sanitizePhonePtr(s *string) {
	if s != nil {
		*s = sanitize.PhoneNumber(*s)
	}
}

func sanitizeTrimHealthServiceTypePtr(s *models.HealthServiceType) {
	if s != nil {
		trimmed := strings.TrimSpace(string(*s))
		*s = models.HealthServiceType(trimmed)
	}
}

func sanitizeMapValues(m map[string]string) {
	for k, v := range m {
		m[k] = sanitize.HTML(sanitize.Scripts(strings.TrimSpace(v)))
	}
}

const ListPageLimit = 100

func GetPage(c *gin.Context) (int, bool) {
	raw := c.Query("page")
	if raw == "" {
		return 1, true
	}

	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 || page > 1_000_000 {
		return 0, false
	}

	return page, true
}
