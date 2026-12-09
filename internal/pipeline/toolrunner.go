package pipeline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
)

type ToolRunner interface {
	BuildBlastXCmd(blastDB, inputFile, outputFile string) []string
	BuildFastQCCmd(fastqcCmd, read1, read2, outputDir string) []string
	BuildUnicyclerCmd(unicyclerCmd, read1, read2, outputDir, threads,
		spadesPath string) []string
	BuildBaktaCmd(baktaCmd, outputDir, prefix, dbPath,
		assemblyPath, threads string) []string
	BuildCheckM2Cmd(checkm2Cmd, inputDir, outputDir, dbPath,
		threads string) []string
	BuildKraken2Cmd(krakenCmd, dbPath, outputDir, threads,
		assemblyPath string) []string
	BuildFastANICmd(fastaniCmd, query, refList, output, threads string) []string
	BuildAbricateCmd(abricateCmd, db, inputFile, outputFile,
		threads string) []string
	BuildMLSTCmd(mlstCmd, threads, assemblyPath, outputFile string) []string
	Run(ctx context.Context, args []string) (string, error)
}

type toolRunner struct {
	commander Commander
}

func NewToolRunner(commander Commander) ToolRunner {
	return &toolRunner{
		commander: commander,
	}
}

func (r *toolRunner) BuildBlastXCmd(blastDB, inputFile,
	outputFile string) []string {
	if blastDB == "" || inputFile == "" || outputFile == "" {
		return nil
	}

	return []string{
		"blastx", "-db", blastDB, "-query", inputFile, "-evalue", "0.001",
		"-out", outputFile,
	}
}

func (r *toolRunner) BuildFastQCCmd(fastqcCmd, read1, read2,
	outputDir string) []string {
	if fastqcCmd == "" || read1 == "" || read2 == "" || outputDir == "" {
		return nil
	}

	return []string{fastqcCmd, "--quiet", read1, read2, "--outdir", outputDir}
}

func (r *toolRunner) BuildUnicyclerCmd(unicyclerCmd, read1, read2, outputDir,
	threads, spadesPath string) []string {
	if unicyclerCmd == "" || read1 == "" || read2 == "" || outputDir == "" ||
		threads == "" {
		return nil
	}

	if spadesPath != "" {
		return []string{
			unicyclerCmd, "-1", read1, "-2", read2, "-o", outputDir,
			"--min_fasta_length", "500", "--mode", "conservative",
			"-t", threads, "--spades_path", spadesPath,
		}
	}

	return []string{
		unicyclerCmd, "-1", read1, "-2", read2, "-o", outputDir,
		"--min_fasta_length", "500", "--mode", "conservative",
		"-t", threads,
	}
}

func (r *toolRunner) BuildBaktaCmd(baktaCmd, outputDir, prefix, dbPath,
	assemblyPath, threads string) []string {
	if baktaCmd == "" || outputDir == "" || prefix == "" ||
		dbPath == "" || assemblyPath == "" || threads == "" {
		return nil
	}

	return []string{baktaCmd, "--db", dbPath, "--output", outputDir,
		"--prefix", prefix, "--threads", threads, "--force", assemblyPath,
	}
}

func (r *toolRunner) BuildCheckM2Cmd(checkm2Cmd, inputDir, outputDir,
	dbPath, threads string) []string {
	if checkm2Cmd == "" || inputDir == "" || outputDir == "" ||
		dbPath == "" || threads == "" {
		return nil
	}

	return []string{
		checkm2Cmd, "predict", "-i", inputDir, "-x", "fasta",
		"-o", outputDir, "--database_path", dbPath,
		"--threads", threads, "--force",
	}
}

func (r *toolRunner) BuildKraken2Cmd(krakenCmd, dbPath, outputDir,
	threads, assemblyPath string) []string {
	if krakenCmd == "" || dbPath == "" || outputDir == "" ||
		threads == "" || assemblyPath == "" {
		return nil
	}

	return []string{
		krakenCmd, "--db", dbPath, "--use-names",
		"--output", outputDir + "/out_kraken",
		"--report", outputDir + "/report_kraken",
		"--threads", threads, assemblyPath,
	}
}

func (r *toolRunner) BuildFastANICmd(fastaniCmd, query, refList,
	output, threads string) []string {
	if fastaniCmd == "" || query == "" || refList == "" || output == "" ||
		threads == "" {
		return nil
	}

	return []string{
		fastaniCmd, "-q", query, "--rl", refList,
		"-o", output, "--threads", threads,
	}
}

func (r *toolRunner) BuildAbricateCmd(abricateCmd, db, inputFile,
	outputFile, threads string) []string {
	if abricateCmd == "" || db == "" || inputFile == "" || outputFile == "" ||
		threads == "" {
		return nil
	}

	return []string{
		"sh", "-c",
		fmt.Sprintf("%s --db %s %s > %s --threads %s",
			abricateCmd, db, inputFile, outputFile, threads),
	}
}

func (r *toolRunner) BuildMLSTCmd(mlstCmd, threads, assemblyPath,
	outputFile string) []string {
	if mlstCmd == "" || threads == "" || assemblyPath == "" ||
		outputFile == "" {
		return nil
	}

	return []string{
		"sh", "-c",
		fmt.Sprintf("%s --threads %s --exclude abaumannii --csv %s > %s",
			mlstCmd, threads, assemblyPath, outputFile),
	}
}

func (r *toolRunner) Run(ctx context.Context, args []string) (string, error) {
	if len(args) == 0 || args[0] == "" {
		return "", fmt.Errorf("The args cannot be empty.")
	}

	name := args[0]
	cmdArgs := args[1:]

	cmd := r.commander.Command(ctx, name, cmdArgs...)

	var stdout, stderr bytes.Buffer
	cmd.SetStdout(&stdout)
	cmd.SetStderr(&stderr)

	err := cmd.Run()
	stdoutStr := stdout.String()
	stderrStr := stderr.String()

	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) ||
			errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf(
				"%w: command '%s' timed out. Output: %s. Error: %s",
				ErrAnalysisTimeout, strings.Join(args, " "), stdoutStr, stderrStr)
		}
		if userErr := classifyToolError(stdoutStr, stderrStr); userErr != nil {
			return "", fmt.Errorf(
				"%w: command '%s' failed. Output: %s. Error: %s",
				userErr, strings.Join(args, " "), stdoutStr, stderrStr)
		}
		return "", fmt.Errorf(
			"Command '%s' failed with return code %w. Output: %s. Error: %s",
			strings.Join(args, " "), err, stdoutStr, stderrStr)
	}

	// FastQC can print "Failed to process file ..." to stderr and exit 0.
	if strings.Contains(strings.ToLower(stderrStr), "failed to process file") {
		if userErr := classifyToolError(stdoutStr, stderrStr); userErr != nil {
			return "", fmt.Errorf(
				"%w: command '%s' failed. Output: %s. Error: %s",
				userErr, strings.Join(args, " "), stdoutStr, stderrStr)
		}
		return "", fmt.Errorf(
			"Command '%s' failed silently. Output: %s. Error: %s",
			strings.Join(args, " "), stdoutStr, stderrStr)
	}

	return stdoutStr, nil
}
