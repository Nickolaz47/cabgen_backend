package country

import (
	"context"
	"net/http"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/handlererrors"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/responses"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/gin-gonic/gin"
)

type CountryService interface {
	FindAll(ctx context.Context, language string) ([]models.SelectOption, error)
	FindByCode(ctx context.Context, code string) (
		*models.CountryAdminDetailResponse, error)
	FindByName(ctx context.Context, name, language string) (
		[]models.SelectOption, error)
	Create(ctx context.Context, input dtos.CountryCreateInput) (
		*models.CountryAdminDetailResponse, error)
	Update(ctx context.Context, code string, input dtos.CountryUpdateInput) (
		*models.CountryAdminDetailResponse, error)
	Delete(ctx context.Context, code string) error
}

type AdminCountryHandler struct {
	Service CountryService
}

func NewAdminCountryHandler(svc CountryService) *AdminCountryHandler {
	return &AdminCountryHandler{
		Service: svc,
	}
}

func (h *AdminCountryHandler) GetCountries(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminCountriesGet, nil)
	language := translation.GetLanguageFromContext(c)

	countries, err := h.Service.FindAll(c.Request.Context(), language)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminCountriesGetFailed,
			nil)
		code, errMsg := handlererrors.HandleCountryError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{Data: countries})
}

func (h *AdminCountryHandler) GetCountriesByName(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminCountriesSearch, nil)
	language := translation.GetLanguageFromContext(c)
	name := utils.SanitizeQuery(c.Query("name"))

	var (
		countries []models.SelectOption
		err       error
	)

	if name == "" {
		countries, err = h.Service.FindAll(c.Request.Context(), language)
	} else {
		countries, err = h.Service.FindByName(c.Request.Context(), name,
			language)
	}

	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminCountriesSearchFailed, nil)
		code, errMsg := handlererrors.HandleCountryError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{Data: countries})
}

func (h *AdminCountryHandler) GetCountryByCode(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminCountriesGetByID, nil)
	code := c.Param("code")

	country, err := h.Service.FindByCode(c.Request.Context(), code)
	if err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminCountriesGetByIDFailed, nil)
		code, errMsg := handlererrors.HandleCountryError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	c.JSON(http.StatusOK, responses.APIResponse{Data: country})
}

func (h *AdminCountryHandler) CreateCountry(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminCountriesCreate, nil)
	var newCountry dtos.CountryCreateInput

	if errMsg, valid := validations.Validate(c, localizer, &newCountry); !valid {
		validations.SetAuditEvent(c,
			models.AuditEventAdminCountriesCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{Error: errMsg})
		return
	}

	errMsg, ok := validations.ValidateTranslationMap(c, "country",
		newCountry.Names)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminCountriesCreateFailed, nil)
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	country, err := h.Service.Create(c.Request.Context(), newCountry)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminCountriesCreateFailed, nil)
		code, errMsg := handlererrors.HandleCountryError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminCountriesCreate, map[string]string{"country_code": country.Code})
	c.JSON(http.StatusCreated, responses.APIResponse{
		Data: country,
		Message: responses.GetResponse(localizer,
			responses.CountryCreateSuccess),
	})
}

func (h *AdminCountryHandler) UpdateCountry(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminCountriesUpdate, nil)
	code := c.Param("code")

	var countryUpdateInput dtos.CountryUpdateInput
	errMsg, ok := validations.Validate(c, localizer, &countryUpdateInput)
	if !ok {
		validations.SetAuditEvent(c,
			models.AuditEventAdminCountriesUpdateFailed,
			map[string]string{"country_code": code})
		c.JSON(http.StatusBadRequest,
			responses.APIResponse{
				Error: errMsg,
			},
		)
		return
	}

	errMsg, ok = validations.ValidateTranslationMap(c, "country",
		countryUpdateInput.Names)
	if !ok {
		validations.SetAuditEvent(c, models.AuditEventAdminCountriesUpdateFailed, map[string]string{"country_code": code})
		c.JSON(http.StatusBadRequest, responses.APIResponse{
			Error: errMsg,
		})
		return
	}

	countryUpdated, err := h.Service.Update(c.Request.Context(), code,
		countryUpdateInput)
	if err != nil {
		validations.SetAuditEvent(c, models.AuditEventAdminCountriesUpdateFailed, map[string]string{"country_code": code})
		code, errMsg := handlererrors.HandleCountryError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminCountriesUpdate, map[string]string{"country_code": code})

	c.JSON(http.StatusOK, responses.APIResponse{
		Data: countryUpdated,
	})
}

func (h *AdminCountryHandler) DeleteCountry(c *gin.Context) {
	localizer := translation.GetLocalizerFromContext(c)
	validations.SetAuditEvent(c, models.AuditEventAdminCountriesDelete, nil)
	code := c.Param("code")

	if err := h.Service.Delete(c.Request.Context(), code); err != nil {
		validations.SetAuditEvent(c,
			models.AuditEventAdminCountriesDeleteFailed,
			map[string]string{"country_code": code})
		code, errMsg := handlererrors.HandleCountryError(err)
		c.JSON(
			code,
			responses.APIResponse{
				Error: responses.GetResponse(localizer, errMsg),
			})
		return
	}

	validations.SetAuditEvent(c, models.AuditEventAdminCountriesDelete, map[string]string{"country_code": code})

	c.JSON(http.StatusOK, responses.APIResponse{
		Message: responses.GetResponse(localizer, responses.CountryDeleted),
	})
}
