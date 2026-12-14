package presenters

import "github.com/CABGenOrg/cabgen_backend/internal/models"

type PublicMetricsResponse struct {
	TotalSamples    int64 `json:"total_samples"`
	TotalCountries  int64 `json:"total_countries"`
	TotalSpecies    int64 `json:"total_species"`
	TotalResistance int64 `json:"total_resistance_genes"`
}

type AdminMetricsResponse struct {
	PublicMetricsResponse
	TotalUsers         int64                       `json:"total_users"`
	TotalAnalyses      int64                       `json:"total_analyses"`
	UsersByNetwork     models.NetworkMetric        `json:"users_by_network"`
	SamplesByNetwork   models.NetworkMetric        `json:"samples_by_network"`
	AnalysesByStatus   models.AnalysesByStatus     `json:"analyses_by_status"`
	AnalysesByType     []models.AnalysisTypeMetric `json:"analyses_by_type"`
	TopResistanceGenes []models.GeneMetric         `json:"top_resistance_genes"`
	SamplesByMonth     []models.MonthMetric        `json:"samples_by_month"`
	QueueWait          models.QueueWaitMetric      `json:"queue_wait"`
	TopCountries       []models.CountryMetric      `json:"top_countries"`
	SpeciesBreakdown   []models.SpeciesMetric      `json:"species_breakdown"`
}

type UserMetricsResponse struct {
	AnalysesByStatus   models.AnalysesByStatus     `json:"analyses_by_status"`
	AnalysesByType     []models.AnalysisTypeMetric `json:"analyses_by_type"`
	TopSpecies         []models.SpeciesMetric      `json:"top_species"`
	TopResistanceGenes []models.GeneMetric         `json:"top_resistance_genes"`
	SamplesByMonth     []models.MonthMetric        `json:"samples_by_month"`
}

func ToPublicMetricsResponse(m *models.AdminMetrics) PublicMetricsResponse {
	return PublicMetricsResponse{
		TotalSamples:    m.TotalSamples,
		TotalCountries:  m.TotalCountries,
		TotalSpecies:    m.TotalSpecies,
		TotalResistance: m.TotalResistance,
	}
}

func ToAdminMetricsResponse(m *models.AdminMetrics) AdminMetricsResponse {
	return AdminMetricsResponse{
		PublicMetricsResponse: ToPublicMetricsResponse(m),
		TotalUsers:            m.TotalUsers,
		TotalAnalyses:         m.TotalAnalyses,
		UsersByNetwork:        m.UsersByNetwork,
		SamplesByNetwork:      m.SamplesByNetwork,
		AnalysesByStatus:      m.AnalysesByStatus,
		AnalysesByType:        m.AnalysesByType,
		TopResistanceGenes:    m.TopResistanceGenes,
		SamplesByMonth:        m.SamplesByMonth,
		QueueWait:             m.QueueWait,
		TopCountries:          m.TopCountries,
		SpeciesBreakdown:      m.SpeciesBreakdown,
	}
}

func ToUserMetricsResponse(m *models.UserMetrics) UserMetricsResponse {
	return UserMetricsResponse{
		AnalysesByStatus:   m.AnalysesByStatus,
		AnalysesByType:     m.AnalysesByType,
		TopSpecies:         m.TopSpecies,
		TopResistanceGenes: m.TopResistanceGenes,
		SamplesByMonth:     m.SamplesByMonth,
	}
}
