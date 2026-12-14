package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/stretchr/testify/assert"
)

func TestMetricsPresenters(t *testing.T) {
	admin := &models.AdminMetrics{
		PublicMetrics: models.PublicMetrics{
			TotalSamples:    10,
			TotalCountries:  3,
			TotalSpecies:    4,
			TotalResistance: 5,
		},
		TotalUsers:       2,
		TotalAnalyses:    7,
		UsersByNetwork:   models.NetworkMetric{InNetwork: 1, OutNetwork: 1},
		SamplesByNetwork: models.NetworkMetric{InNetwork: 6, OutNetwork: 4},
		AnalysesByStatus: models.AnalysesByStatus{Done: 5, Running: 1, Pending: 1, Failed: 0},
	}

	pub := presenters.ToPublicMetricsResponse(admin)
	assert.Equal(t, presenters.PublicMetricsResponse{
		TotalSamples:    10,
		TotalCountries:  3,
		TotalSpecies:    4,
		TotalResistance: 5,
	}, pub)

	admResp := presenters.ToAdminMetricsResponse(admin)
	assert.Equal(t, pub, admResp.PublicMetricsResponse)
	assert.Equal(t, int64(2), admResp.TotalUsers)
	assert.Equal(t, int64(7), admResp.TotalAnalyses)

	user := &models.UserMetrics{
		AnalysesByStatus: models.AnalysesByStatus{Done: 3},
	}
	userResp := presenters.ToUserMetricsResponse(user)
	assert.Equal(t, int64(3), userResp.AnalysesByStatus.Done)
}
