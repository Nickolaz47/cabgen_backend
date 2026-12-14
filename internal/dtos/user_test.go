package dtos_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/stretchr/testify/assert"
)

func TestAdminUserFilterBinding(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected dtos.AdminUserFilter
		wantErr  bool
	}{
		{
			name:  "Success - Full filter",
			query: "input=jo&userRole=Admin&active=true",
			expected: dtos.AdminUserFilter{
				Input:    "jo",
				UserRole: models.Admin,
				Active: func() *bool {
					active := true
					return &active
				}(),
			},
		},
		{
			name:     "Success - Empty query",
			query:    "",
			expected: dtos.AdminUserFilter{},
		},
		{
			name:    "Error - Invalid active flag",
			query:   "active=yes",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter, err := testutils.BindFilter[dtos.AdminUserFilter](tt.query)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, &tt.expected, filter)
			}
		})
	}
}
