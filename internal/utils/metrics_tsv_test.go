package utils_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestGenerateMetricsTSV(t *testing.T) {
	expectedFixedHeader := "origin_code\tcoverage\tcompleteness\tcontamination\tgenome_size\tn50\tcontigs\tprimary_species\tsecondary_species\tmlst\tpoli_mutations\tother_mutations\tplasmid\tamr_beta_lactam\tamr_aminoglycoside\tamr_quinolone_phenicol\tamr_mls\tamr_folate_pathway\tamr_fosfomycin\tamr_tetracycline\tamr_polymyxin\tamr_glycopeptide\tamr_oxazolidinone\tamr_other\tvfdb_adherence\tvfdb_antimicrobial_activity_competitive_advantage\tvfdb_biofilm\tvfdb_effector_delivery_system\tvfdb_exoenzyme\tvfdb_exotoxin\tvfdb_immune_modulation\tvfdb_invasion\tvfdb_motility\tvfdb_nutritional_metabolic_factor\tvfdb_post_translational_modification\tvfdb_regulation\tvfdb_stress_survival\tvfdb_other"

	t.Run("Success - Empty slice", func(t *testing.T) {
		result, err := utils.GenerateMetricsTSV([]models.Analysis{})

		assert.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("Success - Single item with all fields and classified entries", func(t *testing.T) {
		metrics := json.RawMessage(`{
			"coverage": 30.5,
			"completeness": "95.89",
			"contamination": "1.23",
			"genome_size": "4500000",
			"n50": "12000",
			"contigs": "745",
			"primary_species": "Acinetobacter baumannii",
			"secondary_species": "Klebsiella pneumoniae",
			"mlst": "ST502",
			"poli_mutations": ["pmrB:T235I", "pmrA:M12I"],
			"other_mutations": ["gyrA_S83L"],
			"acquired_resistance": [
				"blaOXA-23_1 (resistance to carbapenem/beta-lactam) (allele confidence 100.00)",
				"armA (allele confidence 99.50)"
			],
			"vfdb": [
				"ompA Locus: fig|1 (ompA) Outer membrane protein A [OmpA (VF0464) - Adherence (VFC0001)] [Acinetobacter baumannii]"
			],
			"plasmid": ["IncHI2 (IDENTITY: 99.50 COVERAGE: 100.0 DATABASE: plasmidfinder)"]
		}`)
		analyses := []models.Analysis{{
			Sample:  models.Sample{OriginCode: "S001"},
			Metrics: metrics,
		}}

		result, err := utils.GenerateMetricsTSV(analyses)

		assert.NoError(t, err)
		body := string(result)
		assert.True(t, strings.HasPrefix(body, "\ufeff"))

		lines := splitLines(strings.TrimPrefix(body, "\ufeff"))
		if assert.Len(t, lines, 2) {
			headers := splitTabs(lines[0])
			cells := splitTabs(lines[1])
			assert.Equal(t, splitTabs(expectedFixedHeader), headers)
			assert.Len(t, cells, 38)
			assert.Equal(t, "S001", cells[0])
			assert.Equal(t, "30.5", cells[1])
			assert.Equal(t, "pmrB:T235I; pmrA:M12I", cells[10])
			assert.Equal(t, "gyrA_S83L", cells[11])
			assert.Equal(t, "IncHI2 (99.5%/100%)", cells[12])
			assert.Equal(t, "blaOXA-23 (100%)", cells[13])
			assert.Equal(t, "armA (99.5%)", cells[14])
			assert.Equal(t, "ompA", cells[24])
		}
	})

	t.Run("Success - Single item with empty metrics has all 38 fixed columns", func(t *testing.T) {
		analyses := []models.Analysis{{Metrics: nil}}

		result, err := utils.GenerateMetricsTSV(analyses)

		assert.NoError(t, err)
		body := strings.TrimPrefix(string(result), "\ufeff")
		lines := splitLines(body)
		if assert.Len(t, lines, 2) {
			assert.Equal(t, expectedFixedHeader, lines[0])
			assert.Len(t, splitTabs(lines[1]), 38)
		}
	})

	t.Run("Success - All AMR classes, drug mapping, prefix fallback, and other", func(t *testing.T) {
		metrics := json.RawMessage(`{
			"acquired_resistance": [
				"blaKPC-2_1 (resistance to carbapenem) (allele confidence 100.00)",
				"aac(6')-Ib-cr_1 (resistance to amikacin/ciprofloxacin) (allele confidence 98.4)",
				"qnrB1 (allele confidence 97.1)",
				"ermB (resistance to erythromycin) (allele confidence 100)",
				"sul1 (resistance to sulfonamide) (allele confidence 99)",
				"fosA (allele confidence 100)",
				"tet(A) (resistance to tetracycline) (allele confidence 95.5)",
				"mcr-1.1 (resistance to colistin) (allele confidence 100)",
				"vanA (resistance to vancomycin) (allele confidence 99.9)",
				"cfr (resistance to linezolid) (allele confidence 96)",
				"unknownGene_2 (resistance to unknown_drug) (allele confidence 88.2)",
				"unparsedGene"
			]
		}`)
		analyses := []models.Analysis{{Metrics: metrics}}

		result, err := utils.GenerateMetricsTSV(analyses)

		assert.NoError(t, err)
		lines := splitLines(strings.TrimPrefix(string(result), "\ufeff"))
		if assert.Len(t, lines, 2) {
			cells := splitTabs(lines[1])
			assert.Equal(t, "blaKPC-2 (100%)", cells[13])
			assert.Equal(t, "aac(6')-Ib-cr (98.4%)", cells[14])
			assert.Equal(t, "qnrB1 (97.1%)", cells[15])
			assert.Equal(t, "ermB (100%)", cells[16])
			assert.Equal(t, "sul1 (99%)", cells[17])
			assert.Equal(t, "fosA (100%)", cells[18])
			assert.Equal(t, "tet(A) (95.5%)", cells[19])
			assert.Equal(t, "mcr-1.1 (100%)", cells[20])
			assert.Equal(t, "vanA (99.9%)", cells[21])
			assert.Equal(t, "cfr (96%)", cells[22])
			assert.Equal(t, "unknownGene (88.2%); unparsedGene", cells[23])
		}
	})

	t.Run("Success - Fixed and extra VFDB matrix columns across batch and formats", func(t *testing.T) {
		m1 := json.RawMessage(`{
			"primary_species": "Species A",
			"vfdb": [
				"bap Locus: L1 ((bap) Biofilm protein [Bap (VF0100) - Biofilm (VFC0271)] [Acinetobacter baumannii]",
				"ompA: ompA outer membrane [OmpA (VF0464) - Adherence (VFC0001)] [Acinetobacter baumannii]",
				"ompA Locus: L2 outer membrane [OmpA (VF0464) - Adherence (VFC0001)] [Acinetobacter baumannii]",
				"bauA Locus: L3 siderophore [BauA (VF0470) - Nutritional/Metabolic factor (VFC0272)] [Acinetobacter baumannii]",
				"pgtA Locus: L4 sugar [PgtA (VF0480) - Post-translational modification (VFC0315)] [Acinetobacter baumannii]",
				"colB Locus: L5 colicin [ColB (VF0490) - Antimicrobial activity/Competitive advantage (VFC0325)] [Acinetobacter baumannii]"
			],
			"plasmid": ["rawPlasmid"]
		}`)
		m2 := json.RawMessage(`{
			"primary_species": "Species B",
			"vfdb": [
				"adeG: adeG efflux pump [AdeFGH (VF0500) - Effector delivery system (VFC0086)] [Acinetobacter baumannii]",
				"xcpQ Locus: L6 other protein [XcpQ (VF0600) - Others (VFC0346)] [Pseudomonas aeruginosa]",
				"novA Locus: L7 future category [NovA (VF0700) - Novel mechanism (VFC9999)] [Klebsiella pneumoniae]",
				"unparsed_vf"
			]
		}`)
		analyses := []models.Analysis{
			{Sample: models.Sample{OriginCode: "A1"}, Metrics: m1},
			{Sample: models.Sample{OriginCode: "A2"}, Metrics: m2},
		}

		result, err := utils.GenerateMetricsTSV(analyses)

		assert.NoError(t, err)
		lines := splitLines(strings.TrimPrefix(string(result), "\ufeff"))
		if assert.Len(t, lines, 3) {
			headers := splitTabs(lines[0])
			row1 := splitTabs(lines[1])
			row2 := splitTabs(lines[2])

			expectedWithExtra := "origin_code\tcoverage\tcompleteness\tcontamination\tgenome_size\tn50\tcontigs\tprimary_species\tsecondary_species\tmlst\tpoli_mutations\tother_mutations\tplasmid\tamr_beta_lactam\tamr_aminoglycoside\tamr_quinolone_phenicol\tamr_mls\tamr_folate_pathway\tamr_fosfomycin\tamr_tetracycline\tamr_polymyxin\tamr_glycopeptide\tamr_oxazolidinone\tamr_other\tvfdb_adherence\tvfdb_antimicrobial_activity_competitive_advantage\tvfdb_biofilm\tvfdb_effector_delivery_system\tvfdb_exoenzyme\tvfdb_exotoxin\tvfdb_immune_modulation\tvfdb_invasion\tvfdb_motility\tvfdb_nutritional_metabolic_factor\tvfdb_post_translational_modification\tvfdb_regulation\tvfdb_stress_survival\tvfdb_novel_mechanism\tvfdb_other"
			assert.Equal(t, splitTabs(expectedWithExtra), headers)
			assert.Equal(t, "rawPlasmid", row1[12])
			assert.Equal(t, "ompA", row1[24])
			assert.Equal(t, "colB", row1[25])
			assert.Equal(t, "bap", row1[26])
			assert.Equal(t, "", row1[27])
			assert.Equal(t, "bauA", row1[33])
			assert.Equal(t, "pgtA", row1[34])
			assert.Equal(t, "", row1[37])
			assert.Equal(t, "", row1[38])

			assert.Equal(t, "", row2[24])
			assert.Equal(t, "", row2[26])
			assert.Equal(t, "adeG", row2[27])
			assert.Equal(t, "novA", row2[37])
			assert.Equal(t, "unparsed_vf; xcpQ", row2[38])
		}
	})

	t.Run("Success - Coverage zero renders empty", func(t *testing.T) {
		metrics := json.RawMessage(`{"coverage": 0, "primary_species": "Sp"}`)
		analyses := []models.Analysis{{Metrics: metrics}}

		result, err := utils.GenerateMetricsTSV(analyses)

		assert.NoError(t, err)
		body := string(result)
		lines := splitLines(body)
		assert.Len(t, lines, 2)
		cells := splitTabs(lines[1])
		assert.Equal(t, "", cells[1])
		assert.Equal(t, "Sp", cells[7])
	})
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func splitTabs(s string) []string {
	var cells []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\t' {
			cells = append(cells, s[start:i])
			start = i + 1
		}
	}
	cells = append(cells, s[start:])
	return cells
}
