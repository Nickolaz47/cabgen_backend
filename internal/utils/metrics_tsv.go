package utils

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
)

var metricsBaseHeaders = []string{
	"origin_code", "coverage", "completeness", "contamination", "genome_size",
	"n50", "contigs", "primary_species", "secondary_species", "mlst",
	"poli_mutations", "other_mutations", "plasmid",
}

var amrClassOrder = []string{
	"beta_lactam",
	"aminoglycoside",
	"quinolone_phenicol",
	"mls",
	"folate_pathway",
	"fosfomycin",
	"tetracycline",
	"polymyxin",
	"glycopeptide",
	"oxazolidinone",
	"other",
}

var vfdbCategoryOrder = []string{
	"vfdb_adherence",
	"vfdb_antimicrobial_activity_competitive_advantage",
	"vfdb_biofilm",
	"vfdb_effector_delivery_system",
	"vfdb_exoenzyme",
	"vfdb_exotoxin",
	"vfdb_immune_modulation",
	"vfdb_invasion",
	"vfdb_motility",
	"vfdb_nutritional_metabolic_factor",
	"vfdb_post_translational_modification",
	"vfdb_regulation",
	"vfdb_stress_survival",
}

var knownVFDBColumns = func() map[string]struct{} {
	set := make(map[string]struct{}, len(vfdbCategoryOrder)+1)
	for _, col := range vfdbCategoryOrder {
		set[col] = struct{}{}
	}
	set["vfdb_other"] = struct{}{}
	return set
}()

var drugToClass = map[string]string{
	"beta-lactam":     "beta_lactam",
	"carbapenem":      "beta_lactam",
	"cephalosporin":   "beta_lactam",
	"penicillin":      "beta_lactam",
	"aztreonam":       "beta_lactam",
	"streptomycin":    "aminoglycoside",
	"gentamicin":      "aminoglycoside",
	"amikacin":        "aminoglycoside",
	"kanamycin":       "aminoglycoside",
	"tobramycin":      "aminoglycoside",
	"spectinomycin":   "aminoglycoside",
	"neomycin":        "aminoglycoside",
	"quinolone":       "quinolone_phenicol",
	"fluoroquinolone": "quinolone_phenicol",
	"ciprofloxacin":   "quinolone_phenicol",
	"phenicol":        "quinolone_phenicol",
	"chloramphenicol": "quinolone_phenicol",
	"florfenicol":     "quinolone_phenicol",
	"erythromycin":    "mls",
	"azithromycin":    "mls",
	"clindamycin":     "mls",
	"streptogramin b": "mls",
	"streptogramin a": "mls",
	"spiramycin":      "mls",
	"telithromycin":   "mls",
	"tylosin":         "mls",
	"lincomycin":      "mls",
	"sulfonamide":     "folate_pathway",
	"trimethoprim":    "folate_pathway",
	"fosfomycin":      "fosfomycin",
	"tetracycline":    "tetracycline",
	"doxycycline":     "tetracycline",
	"minocycline":     "tetracycline",
	"tigecycline":     "tetracycline",
	"colistin":        "polymyxin",
	"polymyxin":       "polymyxin",
	"vancomycin":      "glycopeptide",
	"teicoplanin":     "glycopeptide",
	"linezolid":       "oxazolidinone",
}

type genePrefixRule struct {
	pattern  *regexp.Regexp
	classKey string
}

var genePrefixToClass = []genePrefixRule{
	{regexp.MustCompile(`^(bla|ampc|mec[ac])`), "beta_lactam"},
	{regexp.MustCompile(`^(aac|aph|ant|aad|arm|rmt)`), "aminoglycoside"},
	{regexp.MustCompile(`^(qnr|oqx|qep|cat|cml|flo|fex)`), "quinolone_phenicol"},
	{regexp.MustCompile(`^(erm|mph|msr|mef|lnu|lsa|vga|vat|ere)`), "mls"},
	{regexp.MustCompile(`^(sul|dfr)`), "folate_pathway"},
	{regexp.MustCompile(`^fos`), "fosfomycin"},
	{regexp.MustCompile(`^tet`), "tetracycline"},
	{regexp.MustCompile(`^mcr`), "polymyxin"},
	{regexp.MustCompile(`^van`), "glycopeptide"},
	{regexp.MustCompile(`^(cfr|optr|poxt)`), "oxazolidinone"},
}

var (
	amrEntryRegex   = regexp.MustCompile(`(?i)^(\S+)(?:\s+\(resistance to ([^)]+)\))?\s*\(allele confidence:?\s+([\d.]+)%?\)`)
	plasmidRegex    = regexp.MustCompile(`(?i)^(.+?)\s+\(IDENTITY:\s*([\d.]+)\s*COVERAGE:\s*([\d.]+)\s*DATABASE:\s*([^)]+)\)`)
	vfdbNewRegex    = regexp.MustCompile(`^(.+?)\s+Locus:\s*(\S+)\s+(.+?)\s*\[([^\]]+)\]\s*\[([^\]]+)\]`)
	vfdbOldRegex    = regexp.MustCompile(`^([^:]+):\s*(.+?)\s*\[([^\]]+)\]\s*\[([^\]]+)\]`)
	vfdbDetailRegex = regexp.MustCompile(`^(.+?)\s*\((VF\d+)\)\s*-\s*(.+?)\s*\((VFC\d+)\)$`)
	nonAlnumRegex   = regexp.MustCompile(`[^a-z0-9]+`)
)

// GenerateMetricsTSV exports selected analyses in matrix TSV format with
// resistance genes grouped into fixed antibiotic class columns and virulence
// factors grouped into fixed official VFDB category columns (plus any extra
// categories present in the batch).
func GenerateMetricsTSV(analyses []models.Analysis) ([]byte, error) {
	if len(analyses) == 0 {
		return []byte{}, nil
	}

	parsed := make([]models.AnalysisResults, len(analyses))
	vfdbByAnalysis := make([]map[string][]string, len(analyses))
	extraVFColSet := make(map[string]struct{})

	for i, a := range analyses {
		if len(a.Metrics) > 0 {
			_ = json.Unmarshal(a.Metrics, &parsed[i])
		}
		groupedVF := groupVFDBForTSV(parsed[i].VFDB)
		vfdbByAnalysis[i] = groupedVF
		for col := range groupedVF {
			if _, ok := knownVFDBColumns[col]; ok {
				continue
			}
			extraVFColSet[col] = struct{}{}
		}
	}

	extraVFCols := make([]string, 0, len(extraVFColSet))
	for col := range extraVFColSet {
		extraVFCols = append(extraVFCols, col)
	}
	sort.Strings(extraVFCols)

	vfHeaders := make([]string, 0, len(vfdbCategoryOrder)+len(extraVFCols)+1)
	vfHeaders = append(vfHeaders, vfdbCategoryOrder...)
	vfHeaders = append(vfHeaders, extraVFCols...)
	vfHeaders = append(vfHeaders, "vfdb_other")

	headers := make([]string, 0, len(metricsBaseHeaders)+len(amrClassOrder)+len(vfHeaders))
	headers = append(headers, metricsBaseHeaders...)
	for _, classKey := range amrClassOrder {
		headers = append(headers, "amr_"+classKey)
	}
	headers = append(headers, vfHeaders...)

	buffer := &bytes.Buffer{}
	buffer.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(buffer)
	writer.Comma = '\t'

	if err := writer.Write(headers); err != nil {
		return nil, err
	}

	for i, a := range analyses {
		r := parsed[i]
		amrByClass := groupAMRForTSV(r.AcquiredResistance)
		plasmids := formatPlasmidsForTSV(r.PlasmidFinder)

		row := make([]string, 0, len(headers))
		row = append(row,
			a.Sample.OriginCode,
			formatTSVValue(r.Coverage),
			r.CheckM2Completeness,
			r.CheckM2Contamination,
			r.CheckM2GenomeSize,
			r.CheckM2N50,
			r.CheckM2Contigs,
			r.PrimarySpeciesName,
			r.SecondarySpeciesName,
			r.MLST,
			strings.Join(r.PoliMutations, "; "),
			strings.Join(r.OtherMutations, "; "),
			strings.Join(plasmids, "; "),
		)
		for _, classKey := range amrClassOrder {
			row = append(row, strings.Join(amrByClass[classKey], "; "))
		}
		for _, vfCol := range vfHeaders {
			row = append(row, strings.Join(vfdbByAnalysis[i][vfCol], "; "))
		}

		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	return buffer.Bytes(), writer.Error()
}

func inferClassFromGene(lowerGene string) string {
	for _, rule := range genePrefixToClass {
		if rule.pattern.MatchString(lowerGene) {
			return rule.classKey
		}
	}
	return ""
}

func groupAMRForTSV(entries []string) map[string][]string {
	grouped := make(map[string][]string)

	for _, rawEntry := range entries {
		raw := strings.TrimSpace(rawEntry)
		if raw == "" {
			continue
		}

		match := amrEntryRegex.FindStringSubmatch(raw)
		if match == nil {
			classKey := inferClassFromGene(strings.ToLower(raw))
			if classKey == "" {
				classKey = "other"
			}
			grouped[classKey] = append(grouped[classKey], raw)
			continue
		}

		fullGene, drugsStr, confStr := match[1], match[2], match[3]
		parts := strings.Split(fullGene, "_")
		gene := fullGene
		if len(parts) > 1 {
			gene = strings.Join(parts[:len(parts)-1], "_")
		}

		classKey := ""
		if drugsStr != "" {
			for _, d := range strings.Split(drugsStr, "/") {
				if mapped, ok := drugToClass[strings.ToLower(strings.TrimSpace(d))]; ok {
					classKey = mapped
					break
				}
			}
		}
		if classKey == "" {
			classKey = inferClassFromGene(strings.ToLower(gene))
		}
		if classKey == "" {
			classKey = "other"
		}

		formatted := gene
		if conf, err := strconv.ParseFloat(confStr, 64); err == nil {
			formatted = fmt.Sprintf("%s (%s%%)", gene,
				strconv.FormatFloat(conf, 'f', -1, 64))
		}
		grouped[classKey] = append(grouped[classKey], formatted)
	}

	return grouped
}

func formatPlasmidsForTSV(entries []string) []string {
	out := make([]string, 0, len(entries))
	for _, rawEntry := range entries {
		raw := strings.TrimSpace(rawEntry)
		if raw == "" {
			continue
		}

		match := plasmidRegex.FindStringSubmatch(raw)
		if match == nil {
			out = append(out, raw)
			continue
		}

		name := strings.TrimSpace(match[1])
		idVal, idErr := strconv.ParseFloat(match[2], 64)
		covVal, covErr := strconv.ParseFloat(match[3], 64)
		if idErr != nil || covErr != nil {
			out = append(out, name)
			continue
		}

		out = append(out, fmt.Sprintf("%s (%s%%/%s%%)", name,
			strconv.FormatFloat(idVal, 'f', -1, 64),
			strconv.FormatFloat(covVal, 'f', -1, 64)))
	}
	return out
}

func groupVFDBForTSV(entries []string) map[string][]string {
	groupedSet := make(map[string]map[string]struct{})

	for _, rawEntry := range entries {
		raw := strings.TrimSpace(rawEntry)
		if raw == "" {
			continue
		}

		gene, category := parseVFDBGeneAndCategory(raw)
		colName := vfdbCategoryColumn(category)

		if groupedSet[colName] == nil {
			groupedSet[colName] = make(map[string]struct{})
		}
		groupedSet[colName][gene] = struct{}{}
	}

	result := make(map[string][]string, len(groupedSet))
	for colName, genesSet := range groupedSet {
		genes := make([]string, 0, len(genesSet))
		for g := range genesSet {
			genes = append(genes, g)
		}
		sort.Slice(genes, func(i, j int) bool {
			li, lj := strings.ToLower(genes[i]), strings.ToLower(genes[j])
			if li != lj {
				return li < lj
			}
			return genes[i] < genes[j]
		})
		result[colName] = genes
	}
	return result
}

func parseVFDBGeneAndCategory(raw string) (string, string) {
	var gene, detailBlock string

	if m := vfdbNewRegex.FindStringSubmatch(raw); m != nil {
		gene = strings.TrimSpace(m[1])
		detailBlock = strings.TrimSpace(m[4])
	} else if m := vfdbOldRegex.FindStringSubmatch(raw); m != nil {
		desc := strings.TrimSpace(m[2])
		detailBlock = strings.TrimSpace(m[3])
		if spaceIdx := strings.Index(desc, " "); spaceIdx > 0 {
			gene = strings.TrimSpace(desc[:spaceIdx])
		} else {
			gene = desc
		}
	} else {
		return raw, ""
	}

	if dm := vfdbDetailRegex.FindStringSubmatch(detailBlock); dm != nil {
		if gene == "" {
			gene = strings.TrimSpace(dm[1])
		}
		return gene, strings.TrimSpace(dm[3])
	}

	return gene, ""
}

func vfdbCategoryColumn(category string) string {
	slug := nonAlnumRegex.ReplaceAllString(strings.ToLower(category), "_")
	slug = strings.Trim(slug, "_")
	if slug == "" || slug == "other" || slug == "others" {
		return "vfdb_other"
	}
	return "vfdb_" + slug
}

func formatTSVValue(v any) string {
	switch val := v.(type) {
	case float64:
		if val == 0 {
			return ""
		}
		return fmt.Sprintf("%g", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}
