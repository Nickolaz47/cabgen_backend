package models_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/stretchr/testify/assert"
)

func TestToToken(t *testing.T) {
	mockUser := testmodels.NewLoginUser()

	mockToken := mockUser.ToToken()
	expected := models.UserToken{
		ID:       mockUser.ID,
		Username: mockUser.Username,
		UserRole: mockUser.UserRole,
	}

	assert.Equal(t, expected, mockToken)
}

func TestUserRoleToTranslatedString(t *testing.T) {
	tests := []struct {
		name     string
		language string
		role     models.UserRole
		expected string
	}{
		{
			name:     "Admin to portuguese",
			language: "pt",
			role:     models.Admin,
			expected: "Administrador",
		},
		{
			name:     "Collaborator to english",
			language: "en",
			role:     models.Collaborator,
			expected: "Collaborator",
		},
		{
			name:     "Collaborator to spanish",
			language: "es",
			role:     models.Collaborator,
			expected: "Colaborador",
		},
		{
			name:     "Invalid language",
			language: "an",
			role:     models.Admin,
			expected: "Admin",
		},
		{
			name:     "Unknown role",
			language: "pt",
			role:     models.UserRole("Ghost"),
			expected: "Ghost",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.role.ToTranslatedString(tt.language)

			assert.Equal(t, tt.expected, result)
		})
	}
}
