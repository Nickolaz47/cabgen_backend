package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/pipeline"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/google/uuid"
)

const AnalysesByBatch = 50
const MaxAnalysesCreateBatch = 100

var errorMessageTranslations = map[error]map[string]string{
	pipeline.ErrFileNotFound: {
		"en": "Input file not found. Please upload the sample files again and create a new analysis.",
		"pt": "Arquivo de entrada não encontrado. Envie novamente os arquivos da amostra e crie uma nova análise.",
		"es": "Archivo de entrada no encontrado. Vuelva a subir los archivos de la muestra y cree un nuevo análisis.",
	},
	pipeline.ErrCorruptedInput: {
		"en": "The input file is corrupted or truncated. Verify the file integrity and upload it again.",
		"pt": "O arquivo de entrada está corrompido ou truncado. Verifique a integridade do arquivo e faça o upload novamente.",
		"es": "El archivo de entrada está corrupto o truncado. Verifique la integridad del archivo y vuelva a subirlo.",
	},
	pipeline.ErrEmptyReads: {
		"en": "No reads found in the input file. Verify that the FASTQ files are not empty and upload them again.",
		"pt": "Nenhum read encontrado no arquivo de entrada. Verifique se os arquivos FASTQ não estão vazios e faça o upload novamente.",
		"es": "No se encontraron reads en el archivo de entrada. Verifique que los archivos FASTQ no estén vacíos y vuelva a subirlos.",
	},
	pipeline.ErrInvalidFormat: {
		"en": "Invalid file format. Verify that the file is in a valid FASTQ or FASTA format and upload it again.",
		"pt": "Formato de arquivo inválido. Verifique se o arquivo está em formato FASTQ ou FASTA válido e faça o upload novamente.",
		"es": "Formato de archivo inválido. Verifique que el archivo esté en un formato FASTQ o FASTA válido y vuelva a subirlo.",
	},
	pipeline.ErrMismatchedReadPairs: {
		"en": "The R1 and R2 read files are mismatched or incomplete. Verify that both paired-end files belong to the same sequencing run and upload them again.",
		"pt": "Os arquivos de reads R1 e R2 estão incompatíveis ou incompletos. Verifique se ambos pertencem ao mesmo pareamento e faça o upload novamente.",
		"es": "Los archivos de reads R1 y R2 son incompatibles o están incompletos. Verifique que ambos pertenezcan al mismo pareamiento y vuelva a subirlos.",
	},
	pipeline.ErrReadsTooShort: {
		"en": "The sequencing reads are too short for genome assembly. Check read quality (e.g., via FastQC) or upload an assembled genome (FASTA).",
		"pt": "Os reads enviados são curtos demais para a montagem do genoma. Verifique os reads (ex.: via FastQC) ou envie um genoma já montado (FASTA).",
		"es": "Los reads enviados son demasiado cortos para el ensamblaje del genoma. Verifique los reads (p. ej., mediante FastQC) o suba un genoma ya ensamblado (FASTA).",
	},
	pipeline.ErrEmptyAssembly: {
		"en": "Genome assembly produced no contigs. Check read quality and sequencing depth.",
		"pt": "A montagem do genoma não produziu contigs. Verifique a qualidade e a cobertura dos reads.",
		"es": "El ensamblaje del genoma no produjo contigs. Verifique la calidad y la cobertura de los reads.",
	},
	pipeline.ErrInvalidFasta: {
		"en": "The FASTA file is invalid, empty, or contains invalid sequences or duplicate headers. Fix the FASTA file and upload it again.",
		"pt": "O arquivo FASTA é inválido, está vazio ou contém sequências inválidas ou cabeçalhos duplicados. Corrija o arquivo FASTA e faça o upload novamente.",
		"es": "El archivo FASTA no es válido, está vacío o contiene secuencias inválidas o encabezados duplicados. Corrija el archivo FASTA y vuelva a subirlo.",
	},
	pipeline.ErrNoGenesFound: {
		"en": "No bacterial genes were identified in the genome. Verify that the uploaded file is a bacterial genome assembly.",
		"pt": "Nenhum gene bacteriano foi identificado no genoma. Verifique se o arquivo enviado corresponde a um genoma bacteriano.",
		"es": "No se identificaron genes bacterianos en el genoma. Verifique que el archivo subido corresponda a un genoma bacteriano.",
	},
	pipeline.ErrAnalysisTimeout: {
		"en": "The analysis exceeded the execution time limit. Please create a new analysis or contact support.",
		"pt": "A análise excedeu o tempo limite de execução. Crie uma nova análise ou entre em contato com o suporte.",
		"es": "El análisis excedió el límite de tiempo de ejecución. Cree un nuevo análisis o póngase en contacto con el soporte.",
	},
	pipeline.ErrFastQC: {
		"en": "The FastQC step failed. Create a new analysis.",
		"pt": "A etapa do FastQC falhou. Crie uma nova análise.",
		"es": "El paso de FastQC falló. Cree un nuevo análisis.",
	},
	pipeline.ErrUnicycler: {
		"en": "The Unicycler step failed. Create a new analysis.",
		"pt": "A etapa do Unicycler falhou. Crie uma nova análise.",
		"es": "El paso de Unicycler falló. Cree un nuevo análisis.",
	},
	pipeline.ErrBakta: {
		"en": "The Bakta step failed. Create a new analysis.",
		"pt": "A etapa do Bakta falhou. Crie uma nova análise.",
		"es": "El paso de Bakta falló. Cree un nuevo análisis.",
	},
	pipeline.ErrCheckM2: {
		"en": "The CheckM2 step failed. Create a new analysis.",
		"pt": "A etapa do CheckM2 falhou. Crie uma nova análise.",
		"es": "El paso de CheckM2 falló. Cree un nuevo análisis.",
	},
	pipeline.ErrKraken2: {
		"en": "The Kraken2 step failed. Create a new analysis.",
		"pt": "A etapa do Kraken2 falhou. Crie uma nova análise.",
		"es": "El paso de Kraken2 falló. Cree un nuevo análisis.",
	},
	pipeline.ErrSpecies: {
		"en": "The Species identification (mlst, fastani) step failed. Create a new analysis.",
		"pt": "A etapa de identificação de espécie (mlst, fastani) falhou. Crie uma nova análise.",
		"es": "El paso de identificación de especie (mlst, fastani) falló. Cree un nuevo análisis.",
	},
	pipeline.ErrAbricate: {
		"en": "The Abricate step failed. Create a new analysis.",
		"pt": "A etapa do Abricate falhou. Crie uma nova análise.",
		"es": "El paso de Abricate falló. Cree un nuevo análisis.",
	},
	pipeline.ErrPrepareFolders: {
		"en": "Folder preparation failed. Create a new analysis.",
		"pt": "Falha ao preparar os arquivos da análise. Crie uma nova análise.",
		"es": "Error al preparar los archivos del análisis. Cree un nuevo análisis.",
	},
	pipeline.ErrUnknownAnalysisType: {
		"en": "Unknown analysis type.",
		"pt": "Tipo de análise desconhecido.",
		"es": "Tipo de análisis desconocido.",
	},
}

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
	ID uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`

	// Pipeline Control
	Type   AnalysisType   `gorm:"type:varchar(20);not null"`
	Status AnalysisStatus `gorm:"type:varchar(20);not null;default:'PENDING'"`
	Step   AnalysisStep   `gorm:"type:varchar(20);default:''"`
	TaskID *string        `gorm:"type:varchar(255)"`

	// Paths
	FastQC1 *string `gorm:"type:varchar(255)"`
	FastQC2 *string `gorm:"type:varchar(255)"`

	// Results
	Metrics        json.RawMessage `gorm:"type:jsonb"`
	ResultsZipPath *string         `gorm:"type:varchar(255)"`

	// Run Metadata
	ErrorMessage *string `gorm:"type:text"`
	StartedAt    *time.Time
	FinishedAt   *time.Time

	// Datetime
	CreatedAt time.Time
	UpdatedAt time.Time

	// Foreign Keys
	SampleID uuid.UUID `gorm:"type:uuid;not null;index"`
	Sample   Sample    `gorm:"foreignKey:SampleID;references:ID;constraint:OnDelete:CASCADE"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index"`
	User     User      `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

type AnalysisResponse struct {
	ID             uuid.UUID       `json:"id"`
	Type           AnalysisType    `json:"type"`
	Status         AnalysisStatus  `json:"status"`
	Step           AnalysisStep    `json:"step"`
	ErrorMessage   *string         `json:"error_message"`
	Sample         string          `json:"sample"`
	SampleID       uuid.UUID       `json:"sample_id"`
	User           string          `json:"user"`
	UserID         uuid.UUID       `json:"user_id"`
	Metrics        json.RawMessage `json:"metrics"`
	ResultsZipPath *string         `json:"results_zip_path"`
	FastQC1        *string         `json:"fastqc1"`
	FastQC2        *string         `json:"fastqc2"`
	StartedAt      *time.Time      `json:"started_at"`
	FinishedAt     *time.Time      `json:"finished_at"`
}

func (a *Analysis) ToResponse(language string) AnalysisResponse {
	lang := translation.ParseLanguage(language)

	var errorMsg *string
	if a.ErrorMessage != nil {
		msg := *a.ErrorMessage
		for errVal, translations := range errorMessageTranslations {
			if errVal.Error() == msg {
				translated, ok := translations[lang]
				if !ok {
					translated = msg
				}
				// Prefix the failed step on generic user/timeout errors across
				// all pipeline stages.
				if a.Step != "" && pipeline.ExtractUserError(errVal) != nil {
					translated = fmt.Sprintf("%s: %s", a.Step, translated)
				}
				errorMsg = &translated
				break
			}
		}
		if errorMsg == nil {
			errorMsg = a.ErrorMessage
		}
	}

	return AnalysisResponse{
		ID:             a.ID,
		Type:           a.Type,
		Status:         a.Status,
		Step:           a.Step,
		ErrorMessage:   errorMsg,
		Sample:         a.Sample.OriginCode,
		SampleID:       a.SampleID,
		User:           a.User.Username,
		UserID:         a.UserID,
		Metrics:        a.Metrics,
		ResultsZipPath: a.ResultsZipPath,
		FastQC1:        a.FastQC1,
		FastQC2:        a.FastQC2,
		StartedAt:      a.StartedAt,
		FinishedAt:     a.FinishedAt,
	}
}

type AdminAnalysisCreateInput struct {
	Type     AnalysisType `json:"type" binding:"required"`
	SampleID uuid.UUID    `json:"sample_id" binding:"required"`
	UserID   uuid.UUID    `json:"user_id" binding:"required"`
}

type AnalysisCreateInput struct {
	Type     AnalysisType `json:"type" binding:"required"`
	SampleID uuid.UUID    `json:"sample_id" binding:"required"`
}

type AnalysisCreateDTO struct {
	Type     AnalysisType
	SampleID uuid.UUID
	UserID   uuid.UUID
}

func AnalysisCreateInputToDTO(i AnalysisCreateInput,
	userID uuid.UUID) AnalysisCreateDTO {
	return AnalysisCreateDTO{
		Type:     i.Type,
		SampleID: i.SampleID,
		UserID:   userID,
	}
}

type AdminAnalysisCreateBatchInput struct {
	Type      AnalysisType `json:"type" binding:"required"`
	SampleIDs []uuid.UUID  `json:"sample_ids" binding:"required,min=1"`
	UserID    uuid.UUID    `json:"user_id" binding:"required"`
}

type AnalysisCreateBatchInput struct {
	Type      AnalysisType `json:"type" binding:"required"`
	SampleIDs []uuid.UUID  `json:"sample_ids" binding:"required,min=1"`
}

type AnalysisCreateBatchDTO struct {
	Type      AnalysisType
	SampleIDs []uuid.UUID
	UserID    uuid.UUID
}

func AnalysisCreateBatchInputToDTO(i AnalysisCreateBatchInput,
	userID uuid.UUID) AnalysisCreateBatchDTO {
	return AnalysisCreateBatchDTO{
		Type:      i.Type,
		SampleIDs: i.SampleIDs,
		UserID:    userID,
	}
}

type AdminAnalysisUpdateInput struct {
	Status         *AnalysisStatus  `json:"status" binding:"omitempty"`
	Metrics        *json.RawMessage `json:"metrics" binding:"omitempty"`
	FastQC1        *string          `json:"fastqc1" binding:"omitempty"`
	FastQC2        *string          `json:"fastqc2" binding:"omitempty"`
	ResultsZipPath *string          `json:"results_zip_path" binding:"omitempty"`
	ErrorMessage   *string          `json:"error_message" binding:"omitempty"`
}

type AnalysisTSVDownloadInput struct {
	IDs []uuid.UUID `json:"ids" binding:"required,min=1"`
}

type AnalysisFilter struct {
	OriginCode string       `form:"originCode"`
	Type       AnalysisType `form:"type"`
	Username   string       `form:"username"`
}
