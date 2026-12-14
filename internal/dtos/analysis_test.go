package dtos_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/stretchr/testify/assert"
)

func TestAnalysisFilterBinding(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected dtos.AnalysisFilter
	}{
		{
			name:  "Success - Full filter",
			query: "originCode=A01&type=GENOME&username=john",
			expected: dtos.AnalysisFilter{
				OriginCode: "A01",
				Type:       models.AnalysisTypeGenome,
				Username:   "john",
			},
		},
		{
			name:     "Success - Empty query",
			query:    "",
			expected: dtos.AnalysisFilter{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter, err := testutils.BindFilter[dtos.AnalysisFilter](tt.query)

			assert.NoError(t, err)
			assert.Equal(t, &tt.expected, filter)
		})
	}
}
