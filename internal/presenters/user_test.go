package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/stretchr/testify/assert"
)

func TestToUserResponse(t *testing.T) {
	mockUser := testmodels.NewLoginUser()
	lang := "en"

	mockResponse := presenters.ToUserResponse(&mockUser, lang)
	expected := presenters.UserResponse{
		Name:        mockUser.Name,
		Username:    mockUser.Username,
		Email:       mockUser.Email,
		CountryCode: mockUser.Country.Code,
		Country:     mockUser.Country.Names[lang],
		Language:    mockUser.Language,
		UserRole:    mockUser.UserRole,
		Interest:    mockUser.Interest,
		Role:        mockUser.Role,
		Institution: mockUser.Institution,
	}

	assert.Equal(t, expected, mockResponse)
}

func TestToAdminUserResponse(t *testing.T) {
	mockUser := testmodels.NewLoginUser()
	lang := "en"

	mockResponse := presenters.ToAdminUserResponse(&mockUser, lang)
	expected := presenters.AdminUserResponse{
		ID:          mockUser.ID,
		Name:        mockUser.Name,
		Username:    mockUser.Username,
		Email:       mockUser.Email,
		CountryCode: mockUser.Country.Code,
		Country:     mockUser.Country.Names[lang],
		Language:    mockUser.Language,
		UserRole:    mockUser.UserRole,
		IsActive:    mockUser.IsActive,
	}

	assert.Equal(t, expected, mockResponse)
}
