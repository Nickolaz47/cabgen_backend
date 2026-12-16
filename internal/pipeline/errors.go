package pipeline

import (
	"errors"
	"strings"
)

var (
	ErrFileNotFound        = errors.New("input file not found")
	ErrCorruptedInput      = errors.New("input file is corrupted or truncated")
	ErrEmptyReads          = errors.New("no reads found in input file")
	ErrInvalidFormat       = errors.New("invalid file format")
	ErrMismatchedReadPairs = errors.New("read pair files are mismatched or incomplete")
	ErrReadsTooShort       = errors.New("reads are too short for genome assembly")
	ErrEmptyAssembly       = errors.New("assembly produced no contigs")
	ErrInvalidFasta        = errors.New("invalid or empty FASTA file")
	ErrNoGenesFound        = errors.New("no bacterial genes or proteins found in genome")
	ErrAnalysisTimeout     = errors.New("analysis timed out")
)

var userErrors = []error{
	ErrAnalysisTimeout,
	ErrMismatchedReadPairs,
	ErrReadsTooShort,
	ErrEmptyAssembly,
	ErrInvalidFasta,
	ErrNoGenesFound,
	ErrFileNotFound,
	ErrCorruptedInput,
	ErrEmptyReads,
	ErrInvalidFormat,
}

// ExtractUserError unwraps a pipeline error to its user-facing sentinel,
// or returns nil when the failure is internal/infrastructure.
func ExtractUserError(err error) error {
	for _, target := range userErrors {
		if errors.Is(err, target) {
			return target
		}
	}
	return nil
}

func classifyToolError(stdout, stderr string) error {
	s := strings.ToLower(stdout + "\n" + stderr)
	switch {
	case containsAny(s, []string{
		"unequal number of reads",
		"different number of reads",
		"must supply both -1 and -2",
		"number of left and right reads",
		"reads are not paired",
	}) || (strings.Contains(s, "mismatched") && strings.Contains(s, "read")):
		return ErrMismatchedReadPairs
	case containsAny(s, []string{
		"reads are too short",
		"read length is too short",
	}) || (strings.Contains(s, "k-mer length") &&
		strings.Contains(s, "read length")) ||
		(strings.Contains(s, "read length") &&
			strings.Contains(s, "too short")):
		return ErrReadsTooShort
	case containsAny(s, []string{
		"spades failed to produce",
		"assembly is empty",
		"empty assembly",
		"no contigs",
		"0 contigs",
		"all contigs were removed",
		"could not assemble",
		"no valid contigs",
	}) || (strings.Contains(s, "failed to produce") &&
		strings.Contains(s, "assembl")):
		return ErrEmptyAssembly
	case containsAny(s, []string{
		"no proteins",
		"0 proteins",
		"no genes",
		"0 genes",
		"no cds",
		"no genomes",
	}) || (strings.Contains(s, "prodigal") && strings.Contains(s, "failed")):
		return ErrNoGenesFound
	case containsAny(s, []string{
		"not a valid fasta",
		"invalid fasta",
		"not a fasta",
		"no valid sequences",
		"non-nucleotide",
		"not valid dna",
		"invalid character",
		"unexpected character",
		"empty genome file",
		"provided genome file not valid",
	}) || (strings.Contains(s, "duplicate") &&
		containsAny(s, []string{"contig", "header", "sequence", "id"})):
		return ErrInvalidFasta
	case containsAny(s, []string{
		"no such file or directory",
		"could not find",
		"cannot find",
		"file not found",
		"does not exist",
		"didn't exist",
		"couldn't be read",
	}):
		return ErrFileNotFound
	case containsAny(s, []string{
		"corrupt",
		"truncated",
		"unexpected end of file",
		"unexpected end of zlib input stream",
		"compressed file ended before the end-of-stream marker was reached",
		"premature eof",
		"not in gzip format",
		"not a gzipped file",
		"badgzipfile",
		"crc check failed",
		"crc error",
		"invalid gzip",
		"eofexception",
		"eoferror",
		"ran out of data in the middle of a fastq entry",
	}):
		return ErrCorruptedInput
	case containsAny(s, []string{
		"contains no reads",
		"no reads",
		"0 reads",
		"no sequences",
		"0 sequences",
		"empty file",
		"file is empty",
	}):
		return ErrEmptyReads
	case containsAny(s, []string{
		"sequenceformatexception",
		"didn't start with '@'",
		"did not start with '@'",
		"didn't start with '+'",
		"different length",
		"couldn't guess quality encoding",
		"illegal quality",
		"not in fastq format",
		"invalid fastq",
		"bad fastq",
		"unrecognized file format",
		"unknown file format",
	}) || (strings.Contains(s, "invalid") &&
		containsAny(s, []string{"format", "file", "fastq", "fasta"})):
		return ErrInvalidFormat
	default:
		return nil
	}
}

// Pipeline step errors
var (
	ErrFastQC              = errors.New("The FastQC step failed. Create a new analysis.")
	ErrUnicycler           = errors.New("The Unicycler step failed. Create a new analysis.")
	ErrBakta               = errors.New("The Bakta step failed. Create a new analysis.")
	ErrCheckM2             = errors.New("The CheckM2 step failed. Create a new analysis.")
	ErrKraken2             = errors.New("The Kraken2 step failed. Create a new analysis.")
	ErrSpecies             = errors.New("The Species identification (mlst, fastani) step failed. Create a new analysis.")
	ErrAbricate            = errors.New("The Abricate step failed. Create a new analysis.")
	ErrPrepareFolders      = errors.New("Folder preparation failed. Create a new analysis.")
	ErrAnalysisRun         = errors.New("analysis failed")
	ErrUnknownAnalysisType = errors.New("unknown analysis type")
)
