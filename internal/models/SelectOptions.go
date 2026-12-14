package models

type FormSelects struct {
	Laboratories   []Laboratory
	Sequencers     []Sequencer
	HealthServices []HealthService
	Origins        []Origin
	Microorganisms []Microorganism
	SampleSources  []SampleSource
}
