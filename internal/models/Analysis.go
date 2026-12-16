package models

import (
	"encoding/json"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/pipeline"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
)

const AnalysesByBatch = 50
const MaxAnalysesCreateBatch = 100

type AnalysisStatus string

const (
	AnalysisStatusPending AnalysisStatus = "PENDING"
	AnalysisStatusRunning AnalysisStatus = "RUNNING"
	AnalysisStatusDone    AnalysisStatus = "DONE"
	AnalysisStatusFailed  AnalysisStatus = "FAILED"
)

func (a AnalysisStatus) IsValid() bool {
	switch a {
	case AnalysisStatusPending, AnalysisStatusRunning, AnalysisStatusDone,
		AnalysisStatusFailed:
		return true
	default:
		return false
	}
}

func (a AnalysisStatus) CanTransitionTo(target AnalysisStatus) bool {
	switch a {
	case AnalysisStatusDone, AnalysisStatusFailed:
		return target == AnalysisStatusPending ||
			target == AnalysisStatusFailed
	case AnalysisStatusRunning:
		return target == AnalysisStatusFailed
	case AnalysisStatusPending:
		return target == AnalysisStatusFailed
	default:
		return false
	}
}

type AnalysisStep string

const (
	StepFastQC    AnalysisStep = "FastQC"
	StepUnicycler AnalysisStep = "Unicycler"
	StepBakta     AnalysisStep = "Bakta"
	StepCheckM2   AnalysisStep = "CheckM2"
	StepKraken2   AnalysisStep = "Kraken2"
	StepSpecies   AnalysisStep = "Species"
	StepAbricate  AnalysisStep = "Abricate"
	StepCoverage  AnalysisStep = "Coverage"
)

func (s AnalysisStep) IsValid() bool {
	switch s {
	case StepFastQC, StepUnicycler, StepBakta, StepCheckM2,
		StepKraken2, StepSpecies, StepAbricate, StepCoverage:
		return true
	default:
		return false
	}
}

type AnalysisType string

const (
	AnalysisTypeFastQC   AnalysisType = "FASTQC"
	AnalysisTypeGenome   AnalysisType = "GENOME"
	AnalysisTypeComplete AnalysisType = "COMPLETE"
)

func (a AnalysisType) IsValid() bool {
	switch a {
	case AnalysisTypeFastQC, AnalysisTypeGenome, AnalysisTypeComplete:
		return true
	default:
		return false
	}
}

var AnalysisTypes = []AnalysisType{AnalysisTypeFastQC, AnalysisTypeGenome,
	AnalysisTypeComplete}

var analysisTypeTranslations = map[AnalysisType]map[string]string{
	AnalysisTypeFastQC: {
		"en": "Quality", "es": "Calidad", "pt": "Qualidade",
	},
	AnalysisTypeGenome: {
		"en": "Genomic", "es": "Genómica", "pt": "Genômica",
	},
	AnalysisTypeComplete: {
		"en": "Complete", "es": "Completo", "pt": "Completa",
	},
}

func (a AnalysisType) ToTranslatedString(language string) string {
	language = translation.ParseLanguage(language)

	translations, ok := analysisTypeTranslations[a]
	if !ok {
		return string(a)
	}

	return translations[language]
}

type AnalysisResults struct {
	// --- Genomic Coverage ---
	Coverage float64 `json:"coverage,omitempty"`

	// --- Assembly Quality (CheckM2) ---
	CheckM2Completeness  string `json:"completeness,omitempty"`
	CheckM2Contamination string `json:"contamination,omitempty"`
	CheckM2GenomeSize    string `json:"genome_size,omitempty"`
	CheckM2Contigs       string `json:"contigs,omitempty"`
	CheckM2N50           string `json:"n50,omitempty"`

	// --- Taxonomy and Typing ---
	PrimarySpeciesName   string `json:"primary_species,omitempty"`
	SecondarySpeciesName string `json:"secondary_species,omitempty"`
	MLST                 string `json:"mlst,omitempty"`

	// --- Identified Mutations ---
	PoliMutations  []string `json:"poli_mutations,omitempty"`
	OtherMutations []string `json:"other_mutations,omitempty"`

	// --- Virulence (Abricate) ---
	AcquiredResistance []string `json:"acquired_resistance,omitempty"`
	VFDB               []string `json:"vfdb,omitempty"`
	PlasmidFinder      []string `json:"plasmid,omitempty"`

	// --- Versions ---
	Versions []pipeline.ToolVersion `json:"versions,omitempty"`
}

type Analysis struct {
	ID uuid.UUID

	// Pipeline Control
	Type   AnalysisType
	Status AnalysisStatus
	Step   AnalysisStep
	TaskID *string

	// Paths
	FastQC1 *string
	FastQC2 *string

	// Results
	Metrics        json.RawMessage
	ResultsZipPath *string

	// Run Metadata
	ErrorMessage *string
	StartedAt    *time.Time
	FinishedAt   *time.Time

	// Datetime
	CreatedAt time.Time
	UpdatedAt time.Time

	// Foreign Keys
	SampleID uuid.UUID
	Sample   Sample
	UserID   uuid.UUID
	User     User
}
