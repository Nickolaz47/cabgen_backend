package models

type PublicMetrics struct {
	TotalSamples    int64
	TotalCountries  int64
	TotalSpecies    int64
	TotalResistance int64
}

type AdminMetrics struct {
	PublicMetrics
	TotalUsers         int64
	TotalAnalyses      int64
	UsersByNetwork     NetworkMetric
	SamplesByNetwork   NetworkMetric
	AnalysesByStatus   AnalysesByStatus
	AnalysesByType     []AnalysisTypeMetric
	TopResistanceGenes []GeneMetric
	SamplesByMonth     []MonthMetric
	QueueWait          QueueWaitMetric
	TopCountries       []CountryMetric
	SpeciesBreakdown   []SpeciesMetric
}

type AnalysesByStatus struct {
	Done    int64 `json:"done"`
	Running int64 `json:"running"`
	Pending int64 `json:"pending"`
	Failed  int64 `json:"failed"`
}

type NetworkMetric struct {
	InNetwork  int64 `json:"in_network"`
	OutNetwork int64 `json:"out_network"`
}

type GeneMetric struct {
	Gene  string `json:"gene"`
	Count int64  `json:"count"`
}

type MonthMetric struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type QueueWaitMetric struct {
	AvgSeconds float64 `json:"avg_seconds"`
	P95Seconds float64 `json:"p95_seconds"`
}

type AnalysisTypeMetric struct {
	Type               string  `json:"type"`
	Count              int64   `json:"count"`
	AvgDurationSeconds float64 `json:"avg_duration_seconds"`
	P95DurationSeconds float64 `json:"p95_duration_seconds"`
}

type CountryMetric struct {
	Country string `json:"country"`
	Count   int64  `json:"count"`
}

type SpeciesMetric struct {
	Species string `json:"species"`
	Count   int64  `json:"count"`
}

type UserMetrics struct {
	AnalysesByStatus   AnalysesByStatus
	AnalysesByType     []AnalysisTypeMetric
	TopSpecies         []SpeciesMetric
	TopResistanceGenes []GeneMetric
	SamplesByMonth     []MonthMetric
}
