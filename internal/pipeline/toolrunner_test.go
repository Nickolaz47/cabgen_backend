package pipeline

import (
	"context"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type mockCmd struct {
	runFunc func() error
	stdout  string
	stderr  string
}

func (m *mockCmd) Start() error { return nil }
func (m *mockCmd) Run() error   { return m.runFunc() }
func (m *mockCmd) Wait() error  { return nil }
func (m *mockCmd) SetStdout(w io.Writer) {
	if m.stdout != "" {
		_, _ = w.Write([]byte(m.stdout))
	}
}
func (m *mockCmd) SetStderr(w io.Writer) {
	if m.stderr != "" {
		_, _ = w.Write([]byte(m.stderr))
	}
}
func (m *mockCmd) SetStdin(r io.Reader) {}

type mockCommander struct {
	cmdFunc func(ctx context.Context, name string, args ...string) Cmd
}

func (m *mockCommander) Command(ctx context.Context, name string, args ...string) Cmd {
	return m.cmdFunc(ctx, name, args...)
}

func TestToolRunnerRun(t *testing.T) {
	ctx := context.Background()

	t.Run("Error - Empty Args", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{})

		result, err := runner.Run(ctx, []string{})

		assert.EqualError(t, err, "The args cannot be empty.")
		assert.Equal(t, "", result)
	})

	t.Run("Error - Nil Args", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{})

		result, err := runner.Run(ctx, nil)

		assert.EqualError(t, err, "The args cannot be empty.")
		assert.Equal(t, "", result)
	})

	t.Run("Success", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return nil
					},
				}
			},
		})

		result, err := runner.Run(ctx, []string{"echo", "hello"})

		assert.NoError(t, err)
		assert.Equal(t, "", result)
	})

	t.Run("Error - Command Failed", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("exit status 1")
					},
				}
			},
		})

		result, err := runner.Run(ctx, []string{"failing-cmd", "arg1", "arg2"})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Command 'failing-cmd arg1 arg2' failed")
		assert.Contains(t, err.Error(), "exit status 1")
		assert.Equal(t, "", result)
	})

	t.Run("Captures Name and Args", func(t *testing.T) {
		var capturedName string
		var capturedArgs []string

		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				capturedName = name
				capturedArgs = args
				return &mockCmd{
					runFunc: func() error {
						return nil
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{"tool", "--verbose", "--output=file.txt"})

		assert.NoError(t, err)
		assert.Equal(t, "tool", capturedName)
		assert.Equal(t, []string{"--verbose", "--output=file.txt"}, capturedArgs)
	})

	t.Run("Called Exactly Once", func(t *testing.T) {
		callCount := 0
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				callCount++
				return &mockCmd{
					runFunc: func() error {
						return nil
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{"any-command"})

		assert.NoError(t, err)
		assert.Equal(t, 1, callCount)
	})

	t.Run("Returns Non-nil", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{})

		assert.NotNil(t, runner)
	})

	t.Run("Error - Full Command in Message", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("permission denied")
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{"restricted-cmd", "--flag"})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "restricted-cmd --flag")
		assert.Contains(t, err.Error(), "permission denied")
	})

	t.Run("Success - No Arguments", func(t *testing.T) {
		var capturedName string
		var capturedArgs []string
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				capturedName = name
				capturedArgs = args
				return &mockCmd{
					runFunc: func() error {
						return nil
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{"standalone"})

		assert.NoError(t, err)
		assert.Equal(t, "standalone", capturedName)
		assert.Empty(t, capturedArgs)
	})

	t.Run("Error - Empty String Args", func(t *testing.T) {
		callCount := 0
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				callCount++
				return &mockCmd{
					runFunc: func() error {
						return nil
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{""})

		assert.Error(t, err)
		assert.Equal(t, 0, callCount)
	})

	t.Run("Error - Wraps Underlying", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("signal: killed")
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{"long-running-cmd"})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "signal: killed")
	})

	t.Run("Error - Classifies File Not Found", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("exit status 1")
					},
					stderr: "No such file or directory: reads.fq",
				}
			},
		})

		_, err := runner.Run(ctx, []string{"tool", "reads.fq"})

		assert.ErrorIs(t, err, ErrFileNotFound)
		assert.Contains(t, err.Error(), "No such file or directory")
	})

	t.Run("Error - Classifies Invalid Format", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("exit status 1")
					},
					stderr: "Invalid FASTQ format",
				}
			},
		})

		_, err := runner.Run(ctx, []string{"tool", "reads.fq"})

		assert.ErrorIs(t, err, ErrInvalidFormat)
		assert.Contains(t, err.Error(), "Invalid FASTQ format")
	})

	t.Run("Error - Classifies Corrupted Input", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("exit status 1")
					},
					stderr: "gzip: corrupted input data",
				}
			},
		})

		_, err := runner.Run(ctx, []string{"tool", "reads.fq.gz"})

		assert.ErrorIs(t, err, ErrCorruptedInput)
		assert.Contains(t, err.Error(), "corrupted input data")
	})

	t.Run("Error - Multiple Args", func(t *testing.T) {
		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(ctx context.Context, name string, args ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("failed")
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{"cmd", "a", "b", "c"})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cmd a b c")
	})
}

func TestBuildBlastXCmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildBlastXCmd("nr", "contigs.fa", "blastx_out.txt")

		assert.Equal(t, []string{
			"blastx", "-db", "nr", "-query", "contigs.fa",
			"-evalue", "0.001", "-out", "blastx_out.txt",
		}, result)
	})

	t.Run("Empty blastDB", func(t *testing.T) {
		assert.Nil(t, runner.BuildBlastXCmd("", "contigs.fa", "blastx_out.txt"))
	})

	t.Run("Empty inputFile", func(t *testing.T) {
		assert.Nil(t, runner.BuildBlastXCmd("nr", "", "blastx_out.txt"))
	})

	t.Run("Empty outputFile", func(t *testing.T) {
		assert.Nil(t, runner.BuildBlastXCmd("nr", "contigs.fa", ""))
	})
}

func TestBuildFastQCCmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildFastQCCmd("fastqc", "read1.fq", "read2.fq", "/out")

		assert.Equal(t, []string{"fastqc", "--quiet", "read1.fq", "read2.fq", "--outdir", "/out"}, result)
	})

	t.Run("Empty fastqcCmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildFastQCCmd("", "read1.fq", "read2.fq", "/out"))
	})

	t.Run("Empty read1", func(t *testing.T) {
		assert.Nil(t, runner.BuildFastQCCmd("fastqc", "", "read2.fq", "/out"))
	})

	t.Run("Empty read2", func(t *testing.T) {
		assert.Nil(t, runner.BuildFastQCCmd("fastqc", "read1.fq", "", "/out"))
	})

	t.Run("Empty outputDir", func(t *testing.T) {
		assert.Nil(t, runner.BuildFastQCCmd("fastqc", "read1.fq", "read2.fq", ""))
	})
}

func TestBuildUnicyclerCmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildUnicyclerCmd("unicycler", "r1.fq", "r2.fq", "/out", "4", "/spades")

		assert.Equal(t, []string{
			"unicycler", "-1", "r1.fq", "-2", "r2.fq", "-o", "/out",
			"--min_fasta_length", "500", "--mode", "conservative",
			"-t", "4", "--spades_path", "/spades",
		}, result)
	})

	t.Run("Empty unicyclerCmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildUnicyclerCmd("", "r1.fq", "r2.fq", "/out", "4", "/spades"))
	})

	t.Run("Empty read1", func(t *testing.T) {
		assert.Nil(t, runner.BuildUnicyclerCmd("unicycler", "", "r2.fq", "/out", "4", "/spades"))
	})

	t.Run("Empty threads", func(t *testing.T) {
		assert.Nil(t, runner.BuildUnicyclerCmd("unicycler", "r1.fq", "r2.fq", "/out", "", "/spades"))
	})
}

func TestBuildBaktaCmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildBaktaCmd("bakta", "/out", "genome",
			"/db/bakta", "contigs.fa", "8")

		assert.Equal(t, []string{
			"bakta", "--db", "/db/bakta", "--output", "/out", "--prefix",
			"genome", "--threads", "8", "--force", "contigs.fa",
		}, result)
	})

	t.Run("Empty baktaCmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildBaktaCmd("", "/out", "sample", "/db/bakta",
			"contigs.fa", "8"))
	})

	t.Run("Empty outputDir", func(t *testing.T) {
		assert.Nil(t, runner.BuildBaktaCmd("bakta", "", "sample", "/db/bakta",
			"contigs.fa", "8"))
	})

	t.Run("Empty prefix", func(t *testing.T) {
		assert.Nil(t, runner.BuildBaktaCmd("bakta", "/out", "", "/db/bakta",
			"contigs.fa", "8"))
	})

	t.Run("Empty dbPath", func(t *testing.T) {
		assert.Nil(t, runner.BuildBaktaCmd("bakta", "/out", "sample", "",
			"contigs.fa", "8"))
	})
}

func TestBuildCheckM2Cmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildCheckM2Cmd("checkm2", "/in", "/out",
			"/db/checkm2/database.dmnd", "4")

		assert.Equal(t, []string{
			"checkm2", "predict", "-i", "/in", "-x", "fasta",
			"-o", "/out", "--database_path", "/db/checkm2/database.dmnd",
			"--threads", "4", "--force",
		}, result)
	})

	t.Run("Empty checkm2Cmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildCheckM2Cmd("", "/in", "/out",
			"/db/database.dmnd", "4"))
	})

	t.Run("Empty inputDir", func(t *testing.T) {
		assert.Nil(t, runner.BuildCheckM2Cmd("checkm2", "", "/out",
			"/db/database.dmnd", "4"))
	})

	t.Run("Empty dbPath", func(t *testing.T) {
		assert.Nil(t, runner.BuildCheckM2Cmd("checkm2", "/in", "/out",
			"", "4"))
	})
}

func TestBuildKraken2Cmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildKraken2Cmd("kraken2", "/db", "/out", "4", "contigs.fa")

		assert.Equal(t, []string{
			"kraken2", "--db", "/db", "--use-names",
			"--output", "/out/out_kraken",
			"--report", "/out/report_kraken",
			"--threads", "4", "contigs.fa",
		}, result)
	})

	t.Run("Empty krakenCmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildKraken2Cmd("", "/db", "/out", "4", "contigs.fa"))
	})

	t.Run("Empty dbPath", func(t *testing.T) {
		assert.Nil(t, runner.BuildKraken2Cmd("kraken2", "", "/out", "4", "contigs.fa"))
	})
}

func TestBuildFastANICmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildFastANICmd("fastani", "query.fna", "ref.txt", "/out", "4")

		assert.Equal(t, []string{
			"fastani", "-q", "query.fna", "--rl", "ref.txt",
			"-o", "/out", "--threads", "4",
		}, result)
	})

	t.Run("Empty fastaniCmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildFastANICmd("", "query.fna", "ref.txt", "/out", "4"))
	})

	t.Run("Empty query", func(t *testing.T) {
		assert.Nil(t, runner.BuildFastANICmd("fastani", "", "ref.txt", "/out", "4"))
	})
}

func TestBuildAbricateCmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildAbricateCmd("abricate", "resfinder", "input.fna", "out.txt", "4")

		assert.Equal(t, []string{
			"sh", "-c",
			"abricate --db resfinder input.fna > out.txt --threads 4",
		}, result)
	})

	t.Run("Empty abricateCmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildAbricateCmd("", "resfinder", "input.fna", "out.txt", "4"))
	})

	t.Run("Empty db", func(t *testing.T) {
		assert.Nil(t, runner.BuildAbricateCmd("abricate", "", "input.fna", "out.txt", "4"))
	})
}

func TestBuildMLSTCmd(t *testing.T) {
	runner := &toolRunner{}

	t.Run("Success", func(t *testing.T) {
		result := runner.BuildMLSTCmd("mlst", "4", "contigs.fa", "out.txt")

		assert.Equal(t, []string{
			"sh", "-c",
			"mlst --threads 4 --exclude abaumannii --csv contigs.fa > out.txt",
		}, result)
	})

	t.Run("Empty mlstCmd", func(t *testing.T) {
		assert.Nil(t, runner.BuildMLSTCmd("", "4", "contigs.fa", "out.txt"))
	})

	t.Run("Empty threads", func(t *testing.T) {
		assert.Nil(t, runner.BuildMLSTCmd("mlst", "", "contigs.fa", "out.txt"))
	})
}

func TestClassifyToolErrorAndExtractUserError(t *testing.T) {
	tests := []struct {
		name   string
		tool   string
		runErr error
		stdout string
		stderr string
		want   error
	}{
		{
			name:   "Unicycler missing read file (exact prod log)",
			tool:   "/opt/conda/bin/unicycler",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "Error: could not find /app/uploads/users/u1/samples/s1/r2.fastq.gz\n",
			want:   ErrFileNotFound,
		},
		{
			name:   "Unicycler/SPAdes mismatched read pairs in stdout",
			tool:   "unicycler",
			runErr: fmt.Errorf("exit status 1"),
			stdout: "== Error == unequal number of reads in left and right files",
			want:   ErrMismatchedReadPairs,
		},
		{
			name:   "SPAdes reads too short for k-mer",
			tool:   "unicycler",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "Error: k-mer length 127 is larger than read length 100",
			want:   ErrReadsTooShort,
		},
		{
			name:   "Unicycler empty assembly",
			tool:   "unicycler",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "Error: SPAdes failed to produce any contigs",
			want:   ErrEmptyAssembly,
		},
		{
			name:   "Unicycler Python truncated gzip",
			tool:   "unicycler",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "gzip.BadGzipFile: Compressed file ended before the end-of-stream marker was reached",
			want:   ErrCorruptedInput,
		},
		{
			name:   "FastQC silent failure on exit 0 - bad header",
			tool:   "fastqc",
			runErr: nil,
			stderr: "Failed to process file r1.fq\nuk.ac.babraham.FastQC.Sequence.SequenceFormatException: ID line didn't start with '@'",
			want:   ErrInvalidFormat,
		},
		{
			name:   "FastQC silent failure on exit 0 - corrupted ZLIB",
			tool:   "fastqc",
			runErr: nil,
			stderr: "Failed to process file r1.fq.gz\njava.io.EOFException: Unexpected end of ZLIB input stream",
			want:   ErrCorruptedInput,
		},
		{
			name:   "FastQC silent failure on exit 0 - unrecognized",
			tool:   "fastqc",
			runErr: nil,
			stderr: "Failed to process file r1.fq due to unknown Java error",
			want:   nil,
		},
		{
			name:   "FastQC invalid quality encoding",
			tool:   "fastqc",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "Couldn't guess quality encoding for r1.fq",
			want:   ErrInvalidFormat,
		},
		{
			name:   "FastQC truncated fastq entry",
			tool:   "fastqc",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "Ran out of data in the middle of a fastq entry",
			want:   ErrCorruptedInput,
		},
		{
			name:   "Bakta duplicate contig header in stdout",
			tool:   "bakta",
			runErr: fmt.Errorf("exit status 1"),
			stdout: "ERROR: Duplicate sequence ID 'contig_1' found in FASTA",
			want:   ErrInvalidFasta,
		},
		{
			name:   "Bakta empty genome file",
			tool:   "bakta",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "20:47:42.241 - ERROR - CONFIG - empty genome file! path=/tmp/assembly.fasta",
			want:   ErrInvalidFasta,
		},
		{
			name:   "Bakta provided genome file not valid",
			tool:   "bakta",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "20:47:42.241 - ERROR - CONFIG - provided genome file not valid! path=/tmp/assembly.fasta",
			want:   ErrInvalidFasta,
		},
		{
			name:   "Bakta invalid nucleotide character",
			tool:   "bakta",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "Invalid character found in sequence",
			want:   ErrInvalidFasta,
		},
		{
			name:   "CheckM2 no bacterial proteins",
			tool:   "checkm2",
			runErr: fmt.Errorf("exit status 1"),
			stdout: "ERROR: No proteins predicted for genome; Prodigal failed",
			want:   ErrNoGenesFound,
		},
		{
			name:   "Kraken2 empty input sequences",
			tool:   "kraken2",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "kraken2: input file contains 0 sequences",
			want:   ErrEmptyReads,
		},
		{
			name:   "Kraken2 unrecognized file format",
			tool:   "kraken2",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "kraken2: unrecognized file format",
			want:   ErrInvalidFormat,
		},
		{
			name:   "ABRicate invalid FASTA via sh",
			tool:   "sh",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "ERROR: Input is not a valid FASTA file",
			want:   ErrInvalidFasta,
		},
		{
			name:   "Command deadline exceeded error",
			tool:   "bakta",
			runErr: context.DeadlineExceeded,
			want:   ErrAnalysisTimeout,
		},
		{
			name:   "Infra error OOM not classified",
			tool:   "spades",
			runErr: fmt.Errorf("signal: killed"),
			stderr: "MemoryError: Cannot allocate memory (std::bad_alloc)",
			want:   nil,
		},
		{
			name:   "Infra error disk full not classified",
			tool:   "bakta",
			runErr: fmt.Errorf("exit status 1"),
			stderr: "OSError: [Errno 28] No space left on device",
			want:   nil,
		},
		{
			name:   "Internal crash not classified",
			tool:   "bakta",
			runErr: fmt.Errorf("exit status 139"),
			stderr: "Segmentation fault (core dumped)",
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := NewToolRunner(&mockCommander{
				cmdFunc: func(context.Context, string, ...string) Cmd {
					return &mockCmd{
						stdout: tt.stdout,
						stderr: tt.stderr,
						runFunc: func() error {
							return tt.runErr
						},
					}
				},
			})

			_, err := runner.Run(context.Background(), []string{tt.tool, "arg1"})
			assert.Error(t, err)
			if tt.want == nil {
				assert.Nil(t, ExtractUserError(err))
			} else {
				assert.ErrorIs(t, err, tt.want)
				assert.Equal(t, tt.want, ExtractUserError(err))
			}
		})
	}

	t.Run("Timeout from expired context deadline", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(),
			time.Now().Add(-time.Second))
		defer cancel()

		runner := NewToolRunner(&mockCommander{
			cmdFunc: func(context.Context, string, ...string) Cmd {
				return &mockCmd{
					runFunc: func() error {
						return fmt.Errorf("signal: killed")
					},
				}
			},
		})

		_, err := runner.Run(ctx, []string{"unicycler", "-1", "r1.fq"})
		assert.ErrorIs(t, err, ErrAnalysisTimeout)
		assert.Equal(t, ErrAnalysisTimeout, ExtractUserError(err))
	})

	t.Run("ExtractUserError returns nil for nil and untyped errors", func(t *testing.T) {
		assert.Nil(t, ExtractUserError(nil))
		assert.Nil(t, ExtractUserError(fmt.Errorf("unexpected error")))
		assert.Equal(t, ErrReadsTooShort, ExtractUserError(ErrReadsTooShort))
	})
}
