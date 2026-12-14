package models_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestTicketFilterBinding(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected dtos.TicketFilter
		wantErr  bool
	}{
		{
			name:  "Success - Full filter",
			query: "status=OPEN&admin=123e4567-e89b-12d3-a456-426614174000",
			expected: dtos.TicketFilter{
				Status: "OPEN",
				AdminID: func() *uuid.UUID {
					id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
					return &id
				}(),
			},
		},
		{
			name:     "Success - Empty query",
			query:    "",
			expected: dtos.TicketFilter{},
		},
		{
			name:    "Error - Invalid admin ID",
			query:   "admin=abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter, err := testutils.BindFilter[dtos.TicketFilter](tt.query)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, &tt.expected, filter)
			}
		})
	}
}
