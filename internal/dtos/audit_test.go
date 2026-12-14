package dtos_test

import (
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAuditFilterBinding(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected dtos.AuditFilter
		wantErr  bool
	}{
		{
			name: "Success - Full filter",
			query: "event=auth.login&source=10.0.0.1&status=404&date=2026-01-02&user=" +
				"123e4567-e89b-12d3-a456-426614174000",
			expected: dtos.AuditFilter{
				Event:  "auth.login",
				Source: "10.0.0.1",
				Status: 404,
				Date: func() *time.Time {
					d := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
					return &d
				}(),
				UserID: func() *uuid.UUID {
					id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
					return &id
				}(),
			},
		},
		{
			name:     "Success - Empty query",
			query:    "",
			expected: dtos.AuditFilter{},
		},
		{
			name:    "Error - Invalid date",
			query:   "date=02/01/2026",
			wantErr: true,
		},
		{
			name:    "Error - Invalid user ID",
			query:   "user=abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter, err := testutils.BindFilter[dtos.AuditFilter](tt.query)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, &tt.expected, filter)
			}
		})
	}
}
