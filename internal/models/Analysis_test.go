package models_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/dtos"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/pipeline"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/stretchr/testify/assert"
)

func TestAnalysisToResponse(t *testing.T) {
	mockAnalysis := testmodels.CreateMockAnalysis()
	mockAnalysis.Step = models.StepCheckM2

	expected := models.AnalysisResponse{
		ID:             mockAnalysis.ID,
		Type:           mockAnalysis.Type,
		Status:         mockAnalysis.Status,
		Step:           mockAnalysis.Step,
		ErrorMessage:   mockAnalysis.ErrorMessage,
		Sample:         mockAnalysis.Sample.OriginCode,
		SampleID:       mockAnalysis.Sample.ID,
		User:           mockAnalysis.User.Username,
		UserID:         mockAnalysis.UserID,
		Metrics:        mockAnalysis.Metrics,
		ResultsZipPath: mockAnalysis.ResultsZipPath,
		FastQC1:        mockAnalysis.FastQC1,
		FastQC2:        mockAnalysis.FastQC2,
		StartedAt:      mockAnalysis.StartedAt,
		FinishedAt:     mockAnalysis.FinishedAt,
	}
	result := mockAnalysis.ToResponse("en")

	assert.Equal(t, expected, result)
}

func TestAnalysisToResponseTranslation(t *testing.T) {
	t.Run("Translates known error to PT", func(t *testing.T) {
		msg := pipeline.ErrFastQC.Error()
		mock := testmodels.CreateMockAnalysis()
		mock.ErrorMessage = &msg

		result := mock.ToResponse("pt")
		assert.NotNil(t, result.ErrorMessage)
		assert.Equal(t, "A etapa do FastQC falhou. Crie uma nova análise.",
			*result.ErrorMessage)
	})

	t.Run("Translates known error to ES", func(t *testing.T) {
		msg := pipeline.ErrCorruptedInput.Error()
		mock := testmodels.CreateMockAnalysis()
		mock.ErrorMessage = &msg

		result := mock.ToResponse("es")
		assert.NotNil(t, result.ErrorMessage)
		assert.Equal(t,
			"El archivo de entrada está corrupto o truncado. Verifique la integridad del archivo y vuelva a subirlo.",
			*result.ErrorMessage)
	})

	t.Run("Translates all new user input and timeout errors", func(t *testing.T) {
		cases := []struct {
			err  error
			lang string
			want string
		}{
			{pipeline.ErrFileNotFound, "en",
				"Input file not found. Please upload the sample files again and create a new analysis."},
			{pipeline.ErrInvalidFormat, "pt",
				"Formato de arquivo inválido. Verifique se o arquivo está em formato FASTQ ou FASTA válido e faça o upload novamente."},
			{pipeline.ErrInvalidFormat, "es",
				"Formato de archivo inválido. Verifique que el archivo esté en un formato FASTQ o FASTA válido y vuelva a subirlo."},
			{pipeline.ErrMismatchedReadPairs, "pt",
				"Os arquivos de reads R1 e R2 estão incompatíveis ou incompletos. Verifique se ambos pertencem ao mesmo pareamento e faça o upload novamente."},
			{pipeline.ErrMismatchedReadPairs, "es",
				"Los archivos de reads R1 y R2 son incompatibles o están incompletos. Verifique que ambos pertenezcan al mismo pareamiento y vuelva a subirlos."},
			{pipeline.ErrReadsTooShort, "en",
				"The sequencing reads are too short for genome assembly. Check read quality (e.g., via FastQC) or upload an assembled genome (FASTA)."},
			{pipeline.ErrReadsTooShort, "pt",
				"Os reads enviados são curtos demais para a montagem do genoma. Verifique os reads (ex.: via FastQC) ou envie um genoma já montado (FASTA)."},
			{pipeline.ErrEmptyAssembly, "es",
				"El ensamblaje del genoma no produjo contigs. Verifique la calidad y la cobertura de los reads."},
			{pipeline.ErrInvalidFasta, "pt",
				"O arquivo FASTA é inválido, está vazio ou contém sequências inválidas ou cabeçalhos duplicados. Corrija o arquivo FASTA e faça o upload novamente."},
			{pipeline.ErrNoGenesFound, "es",
				"No se identificaron genes bacterianos en el genoma. Verifique que el archivo subido corresponda a un genoma bacteriano."},
			{pipeline.ErrAnalysisTimeout, "en",
				"The analysis exceeded the execution time limit. Please create a new analysis or contact support."},
			{pipeline.ErrAnalysisTimeout, "pt",
				"A análise excedeu o tempo limite de execução. Crie uma nova análise ou entre em contato com o suporte."},
			{pipeline.ErrAnalysisTimeout, "es",
				"El análisis excedió el límite de tiempo de ejecución. Cree un nuevo análisis o póngase en contacto con el soporte."},
			{pipeline.ErrUnknownAnalysisType, "en", "Unknown analysis type."},
			{pipeline.ErrUnknownAnalysisType, "pt", "Tipo de análise desconhecido."},
			{pipeline.ErrUnknownAnalysisType, "es", "Tipo de análisis desconocido."},
		}
		for _, tc := range cases {
			msg := tc.err.Error()
			mock := testmodels.CreateMockAnalysis()
			mock.ErrorMessage = &msg

			result := mock.ToResponse(tc.lang)
			assert.NotNil(t, result.ErrorMessage)
			assert.Equal(t, tc.want, *result.ErrorMessage)
		}
	})

	t.Run("Unknown error stays as-is", func(t *testing.T) {
		msg := "some unexpected error"
		mock := testmodels.CreateMockAnalysis()
		mock.ErrorMessage = &msg

		result := mock.ToResponse("pt")
		assert.NotNil(t, result.ErrorMessage)
		assert.Equal(t, "some unexpected error", *result.ErrorMessage)
	})

	t.Run("Nil ErrorMessage stays nil", func(t *testing.T) {
		mock := testmodels.CreateMockAnalysis()
		mock.ErrorMessage = nil

		result := mock.ToResponse("en")
		assert.Nil(t, result.ErrorMessage)
	})

	t.Run("Prefixes failed step on generic user and timeout errors across steps", func(t *testing.T) {
		cases := []struct {
			step models.AnalysisStep
			err  error
			lang string
			want string
		}{
			{models.StepFastQC, pipeline.ErrFileNotFound, "pt",
				"FastQC: Arquivo de entrada não encontrado. Envie novamente os arquivos da amostra e crie uma nova análise."},
			{models.StepUnicycler, pipeline.ErrFileNotFound, "pt",
				"Unicycler: Arquivo de entrada não encontrado. Envie novamente os arquivos da amostra e crie uma nova análise."},
			{models.StepBakta, pipeline.ErrInvalidFasta, "en",
				"Bakta: The FASTA file is invalid, empty, or contains invalid sequences or duplicate headers. Fix the FASTA file and upload it again."},
			{models.StepCheckM2, pipeline.ErrNoGenesFound, "es",
				"CheckM2: No se identificaron genes bacterianos en el genoma. Verifique que el archivo subido corresponda a un genoma bacteriano."},
			{models.StepKraken2, pipeline.ErrEmptyReads, "pt",
				"Kraken2: Nenhum read encontrado no arquivo de entrada. Verifique se os arquivos FASTQ não estão vazios e faça o upload novamente."},
			{models.StepAbricate, pipeline.ErrCorruptedInput, "en",
				"Abricate: The input file is corrupted or truncated. Verify the file integrity and upload it again."},
			{models.StepCoverage, pipeline.ErrAnalysisTimeout, "pt",
				"Coverage: A análise excedeu o tempo limite de execução. Crie uma nova análise ou entre em contato com o suporte."},
		}
		for _, tc := range cases {
			msg := tc.err.Error()
			mock := testmodels.CreateMockAnalysis()
			mock.Step = tc.step
			mock.ErrorMessage = &msg

			result := mock.ToResponse(tc.lang)
			assert.NotNil(t, result.ErrorMessage)
			assert.Equal(t, tc.want, *result.ErrorMessage)
			assert.Equal(t, tc.step, result.Step)
		}
	})

	t.Run("Does not double-prefix step-specific errors", func(t *testing.T) {
		cases := []struct {
			step models.AnalysisStep
			err  error
			lang string
			want string
		}{
			{models.StepFastQC, pipeline.ErrFastQC, "pt",
				"A etapa do FastQC falhou. Crie uma nova análise."},
			{models.StepUnicycler, pipeline.ErrUnicycler, "en",
				"The Unicycler step failed. Create a new analysis."},
			{models.StepBakta, pipeline.ErrBakta, "es",
				"El paso de Bakta falló. Cree un nuevo análisis."},
		}
		for _, tc := range cases {
			msg := tc.err.Error()
			mock := testmodels.CreateMockAnalysis()
			mock.Step = tc.step
			mock.ErrorMessage = &msg

			result := mock.ToResponse(tc.lang)
			assert.NotNil(t, result.ErrorMessage)
			assert.Equal(t, tc.want, *result.ErrorMessage)
			assert.Equal(t, tc.step, result.Step)
		}
	})
}

func TestAnalysisStatusCanTransitionTo(t *testing.T) {
	tests := []struct {
		name   string
		from   models.AnalysisStatus
		to     models.AnalysisStatus
		expect bool
	}{
		{"DONE to PENDING", models.AnalysisStatusDone,
			models.AnalysisStatusPending, true},
		{"DONE to FAILED", models.AnalysisStatusDone,
			models.AnalysisStatusFailed, true},
		{"DONE to RUNNING", models.AnalysisStatusDone,
			models.AnalysisStatusRunning, false},
		{"DONE to DONE", models.AnalysisStatusDone,
			models.AnalysisStatusDone, false},

		{"FAILED to PENDING", models.AnalysisStatusFailed,
			models.AnalysisStatusPending, true},
		{"FAILED to FAILED", models.AnalysisStatusFailed,
			models.AnalysisStatusFailed, true},
		{"FAILED to RUNNING", models.AnalysisStatusFailed,
			models.AnalysisStatusRunning, false},

		{"RUNNING to FAILED", models.AnalysisStatusRunning,
			models.AnalysisStatusFailed, true},
		{"RUNNING to PENDING", models.AnalysisStatusRunning,
			models.AnalysisStatusPending, false},
		{"RUNNING to DONE", models.AnalysisStatusRunning,
			models.AnalysisStatusDone, false},

		{"PENDING to FAILED", models.AnalysisStatusPending,
			models.AnalysisStatusFailed, true},
		{"PENDING to PENDING", models.AnalysisStatusPending,
			models.AnalysisStatusPending, false},
		{"PENDING to RUNNING", models.AnalysisStatusPending,
			models.AnalysisStatusRunning, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expect, tt.from.CanTransitionTo(tt.to))
		})
	}
}

func TestAnalysisTaskID(t *testing.T) {
	t.Run("Default is nil", func(t *testing.T) {
		analysis := models.Analysis{}
		assert.Nil(t, analysis.TaskID)
	})

	t.Run("Can be set", func(t *testing.T) {
		taskID := "asynq:task-123"
		analysis := models.Analysis{TaskID: &taskID}
		assert.NotNil(t, analysis.TaskID)
		assert.Equal(t, "asynq:task-123", *analysis.TaskID)
	})
}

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

func TestAnalysisTypeToTranslatedString(t *testing.T) {
	tests := []struct {
		name         string
		language     string
		analysisType models.AnalysisType
		expected     string
	}{
		{
			name:         "FastQC to portuguese",
			language:     "pt",
			analysisType: models.AnalysisTypeFastQC,
			expected:     "Qualidade",
		},
		{
			name:         "Genome to english",
			language:     "en",
			analysisType: models.AnalysisTypeGenome,
			expected:     "Genomic",
		},
		{
			name:         "Complete to spanish",
			language:     "es",
			analysisType: models.AnalysisTypeComplete,
			expected:     "Completo",
		},
		{
			name:         "Complete to portuguese",
			language:     "pt",
			analysisType: models.AnalysisTypeComplete,
			expected:     "Completa",
		},
		{
			name:         "Invalid language",
			language:     "an",
			analysisType: models.AnalysisTypeFastQC,
			expected:     "Quality",
		},
		{
			name:         "Unknown analysis type",
			language:     "pt",
			analysisType: models.AnalysisType("Ghost"),
			expected:     "Ghost",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.analysisType.ToTranslatedString(tt.language)

			assert.Equal(t, tt.expected, result)
		})
	}
}
