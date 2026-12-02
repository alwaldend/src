package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"git.alwaldend.com/alwaldend/src/projects/al/pkg/workspaces"
)

type workspace struct {
	name string
	path string
}

var checkPhases = []string{"build", "test"}

type checkResult struct {
	workspace       string
	phase           string
	command         []string
	exitCode        int
	status          string
	durationSeconds float64
	logPath         string
}

// isCompleted identifies an executable phase result eligible for reuse.
func isCompleted(phase jsonPhase) bool {
	return phase.Result != nil && phase.Status == phase.Result.Status &&
		(phase.Status == "pass" || phase.Status == "fail")
}

type jsonCheckResult struct {
	Workspace       string   `json:"workspace"`
	Phase           string   `json:"phase"`
	Command         []string `json:"command"`
	Status          string   `json:"status"`
	ExitCode        int      `json:"exitCode,omitempty"`
	DurationMS      int64    `json:"durationMs"`
	Log             string   `json:"log,omitempty"`
	TargetCount     int64    `json:"targetCount,omitempty"`
	UniverseReduced bool     `json:"universeReduced,omitempty"`
}

type jsonPhase struct {
	Workspace   string           `json:"workspace"`
	Phase       string           `json:"phase"`
	Status      string           `json:"status"`
	StartedAt   string           `json:"startedAt,omitempty"`
	CompletedAt string           `json:"completedAt,omitempty"`
	ElapsedMS   int64            `json:"elapsedMs,omitempty"`
	TargetCount int64            `json:"targetCount,omitempty"`
	Error       string           `json:"error,omitempty"`
	Result      *jsonCheckResult `json:"result,omitempty"`
}

type commandFactory func(name string, args ...string) *exec.Cmd

func repositoryRoot(getenv func(string) string) (string, error) {
	root := getenv("BUILD_WORKSPACE_DIRECTORY")
	if root == "" {
		return "", errors.New(
			"BUILD_WORKSPACE_DIRECTORY is unset; use the generated Bazel launcher",
		)
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("could not resolve repository root: %w", err)
	}
	return filepath.Clean(absolute), nil
}

func privateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700)
}

func createRunDirectory(repoRoot string) (string, error) {
	outputRoot := filepath.Join(repoRoot, "out", "full-repo-check")
	if err := privateDirectory(outputRoot); err != nil {
		return "", fmt.Errorf("could not create output directory: %w", err)
	}
	runDirectory, err := os.MkdirTemp(outputRoot, "run.")
	if err != nil {
		return "", fmt.Errorf("could not create run directory: %w", err)
	}
	logsDirectory := filepath.Join(runDirectory, "logs")
	if err := privateDirectory(logsDirectory); err != nil {
		return "", fmt.Errorf("could not create log directory: %w", err)
	}
	return runDirectory, nil
}

func displayCommand(result checkResult) string {
	return strings.Join(result.command, " ")
}

func runCheck(
	repoRoot string,
	runDirectory string,
	candidate workspace,
	phase string,
	newCommand commandFactory,
	progress io.Writer,
) checkResult {
	command := []string{"bazel", phase, "//..."}
	safeWorkspace := strings.ReplaceAll(candidate.name, "/", "__")
	logPath := filepath.Join(
		runDirectory,
		"logs",
		fmt.Sprintf("%s.%s.log", safeWorkspace, phase),
	)
	result := checkResult{
		workspace: candidate.name,
		phase:     phase,
		command:   command,
		exitCode:  127,
		status:    "pending",
		logPath:   logPath,
	}

	fmt.Fprintf(
		progress,
		"[START] %s %s: %s\n",
		candidate.name,
		phase,
		displayCommand(result),
	)
	started := time.Now()
	logFile, err := os.OpenFile(
		logPath,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0o600,
	)
	if err != nil {
		fmt.Fprintf(progress, "could not create log %s: %v\n", logPath, err)
		result.status = "unexecuted"
		result.durationSeconds = time.Since(started).Seconds()
		return result
	}
	process := newCommand(command[0], command[1:]...)
	process.Dir = filepath.Join(repoRoot, candidate.path)
	process.Stdout = logFile
	process.Stderr = logFile
	runErr := process.Run()
	if runErr == nil {
		result.exitCode = 0
	} else {
		var exitError *exec.ExitError
		if errors.As(runErr, &exitError) {
			result.exitCode = exitError.ExitCode()
		} else {
			fmt.Fprintf(logFile, "could not execute bazel: %v\n", runErr)
		}
	}
	if closeError := logFile.Close(); closeError != nil && runErr == nil {
		result.exitCode = 1
	}
	result.durationSeconds = time.Since(started).Seconds()
	if result.exitCode == 0 {
		result.status = "pass"
	} else {
		result.status = "fail"
	}

	fmt.Fprintf(
		progress,
		"[%s] %s %s: exit %d, %.1fs\n",
		strings.ToUpper(result.status),
		candidate.name,
		phase,
		result.exitCode,
		result.durationSeconds,
	)
	return result
}

func relativeLogPath(runDirectory string, result checkResult) (string, error) {
	relative, err := filepath.Rel(runDirectory, result.logPath)
	if err != nil {
		return "", fmt.Errorf("could not make log path relative: %w", err)
	}
	return filepath.ToSlash(relative), nil
}

func checkPlan(repositoryWorkspaces []workspace) []checkStep {
	plan := make([]checkStep, 0, len(repositoryWorkspaces)*len(checkPhases))
	for _, candidate := range repositoryWorkspaces {
		for _, phase := range checkPhases {
			plan = append(plan, checkStep{
				workspace: candidate.name,
				phase:     phase,
			})
		}
	}
	return plan
}

func digestInputs(inputs runInputs) (string, error) {
	canonical, err := json.Marshal(inputs)
	if err != nil {
		return "", fmt.Errorf("could not encode run inputs: %w", err)
	}
	sum := sha256.Sum256(canonical)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// cleanSourceCommit identifies a clean Git candidate, including staged and untracked changes.
// An unbound worktree can run every check, but cannot supply reusable results.
func cleanSourceCommit(repoRoot string) string {
	command := exec.CommandContext(
		context.Background(), "git", "--no-optional-locks", "-C", repoRoot, "status",
		"--porcelain=v2", "--branch", "--no-ahead-behind", "--untracked-files=normal",
		"--ignore-submodules=none", "-z",
	)
	output, err := command.Output()
	if err != nil {
		return ""
	}
	var commit string
	for _, record := range bytes.Split(output, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		if record[0] != '#' {
			return ""
		}
		if oid, ok := strings.CutPrefix(string(record), "# branch.oid "); ok && oid != "(initial)" {
			commit = oid
		}
	}
	return commit
}

// runChecks checkpoints the whole ordered plan and retains completed phases during a resume.
func runChecks(
	repositoryWorkspaces []workspace, repoRoot, runDirectory, checkpoint string,
	newCommand commandFactory, progress io.Writer, inputs runInputs, prior *checkReport, startedAt time.Time,
) ([]checkResult, *checkReport, error) {
	plan := checkPlan(repositoryWorkspaces)
	report := checkReport{
		APIVersion: reportAPIVersion,
		Kind:       reportKind,
		ID:         filepath.Base(runDirectory),
		StartedAt:  startedAt.UTC().Format(time.RFC3339Nano),
		Inputs:     inputs,
		Workspaces: inputs.Workspaces,
		State:      reportUnfinished,
		Phases:     make([]jsonPhase, len(plan)),
	}
	for _, count := range inputs.TargetUniverses {
		report.TargetUniverse += count
	}
	for index, step := range plan {
		report.Phases[index] = jsonPhase{
			Workspace:   step.workspace,
			Phase:       step.phase,
			Status:      "pending",
			TargetCount: inputs.TargetUniverses[step.workspace],
		}
		if prior != nil && isCompleted(prior.Phases[index]) && prior.Inputs.TargetUniverses[step.workspace] == inputs.TargetUniverses[step.workspace] {
			report.Phases[index] = prior.Phases[index]
		}
	}
	if prior != nil {
		report.ResumeMarker = prior.ID
	}
	if err := writeJSONReport(checkpoint, report); err != nil {
		return nil, nil, fmt.Errorf("initialize audit checkpoint: %w", err)
	}
	fmt.Fprintf(progress, "Checkpoint: %s\n", checkpoint)
	if inputs.SourceCommit == "" {
		fmt.Fprintln(progress, "Source has no verified clean Git commit. This run cannot be resumed.")
	}
	results := make([]checkResult, 0, len(plan))
	for index, step := range plan {
		phase := &report.Phases[index]
		if isCompleted(*phase) {
			stored := phase.Result
			results = append(results, checkResult{
				workspace:       step.workspace,
				phase:           step.phase,
				command:         stored.Command,
				exitCode:        stored.ExitCode,
				status:          stored.Status,
				durationSeconds: float64(stored.DurationMS) / 1000,
				logPath:         stored.Log,
			})
			fmt.Fprintf(progress, "[RESUME] %s %s: keeping %s result\n", step.workspace, step.phase, phase.Status)
			continue
		}
		phase.StartedAt = time.Now().UTC().Format(time.RFC3339Nano)
		result := runCheck(repoRoot, runDirectory, repositoryWorkspaces[index/len(checkPhases)], step.phase, newCommand, progress)
		if inputs.SourceCommit != "" && cleanSourceCommit(repoRoot) != inputs.SourceCommit {
			return nil, nil, errors.New("source changed during the audit; the last checkpoint contains only earlier phases")
		}
		phase.Status = result.status
		phase.ElapsedMS = int64(result.durationSeconds * 1000)
		if result.status != "unexecuted" {
			phase.CompletedAt = time.Now().UTC().Format(time.RFC3339Nano)
			phase.Result = &jsonCheckResult{
				Workspace:  step.workspace,
				Phase:      step.phase,
				Command:    result.command,
				Status:     result.status,
				ExitCode:   result.exitCode,
				DurationMS: phase.ElapsedMS,
				Log:        result.logPath,
			}
		}
		results = append(results, result)
		if err := writeJSONReport(checkpoint, report); err != nil {
			return nil, nil, fmt.Errorf("record %s %s phase: %w", step.workspace, step.phase, err)
		}
	}
	return results, &report, nil
}

const (
	reportAPIVersion = "agents.alwaldend.com/full-repo-check/v1alpha1"
	reportKind       = "FullRepoCheckReport"
	reportUnfinished = "unfinished"
	reportComplete   = "complete"
)

// checkExportPath protects Git source and metadata before the report export replaces a file.
// Search from the nearest existing directory so a missing parent need not be created.
func checkExportPath(path string) error {
	if path == "" {
		return nil
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve report destination: %w", err)
	}
	if info, err := os.Lstat(absolute); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("JSON report destination %q must be a regular file", path)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect JSON report destination: %w", err)
	}
	parent := filepath.Dir(absolute)
	for {
		if _, err := os.Stat(parent); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("inspect report directory: %w", err)
		}
		parent = filepath.Dir(parent)
	}
	suffix, err := filepath.Rel(parent, absolute)
	if err != nil {
		return fmt.Errorf("locate report under existing directory: %w", err)
	}
	physicalParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return fmt.Errorf("resolve report directory links: %w", err)
	}
	destination := filepath.Join(physicalParent, suffix)
	if slices.Contains(strings.Split(filepath.ToSlash(destination), "/"), ".git") {
		return errors.New("JSON report destination is inside Git metadata")
	}
	for directory := physicalParent; ; directory = filepath.Dir(directory) {
		_, err := os.Lstat(filepath.Join(directory, ".git"))
		if err == nil {
			relative, err := filepath.Rel(directory, destination)
			if err != nil {
				return fmt.Errorf("locate report in worktree: %w", err)
			}
			for _, operation := range [][]string{{"ls-files", "--cached"}, {"diff", "--cached", "--name-only", "--no-ext-diff"}} {
				args := append([]string{"--no-optional-locks", "--literal-pathspecs", "-C", directory}, operation...)
				args = append(args, "-z", "--", filepath.ToSlash(relative))
				command := exec.CommandContext(context.Background(), "git", args...)
				output, err := command.Output()
				if err != nil {
					return fmt.Errorf("inspect Git report destination: %w", err)
				}
				if len(output) != 0 {
					return fmt.Errorf("JSON report destination %q is tracked by Git", path)
				}
			}
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("inspect Git worktree for report destination: %w", err)
		}
		if filepath.Dir(directory) == directory {
			return nil
		}
	}
}

// writeJSONReport atomically replaces the private checkpoint so an interruption preserves the previous version.
func writeJSONReport(reportPath string, report checkReport) error {
	directory := filepath.Dir(reportPath)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create checkpoint directory: %w", err)
	}
	file, err := os.CreateTemp(directory, ".check-report-*")
	if err != nil {
		return fmt.Errorf("create temporary checkpoint: %w", err)
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encodeErr := encoder.Encode(report)
	closeErr := file.Close()
	if err := errors.Join(encodeErr, closeErr); err != nil {
		return fmt.Errorf("write checkpoint: %w", err)
	}
	if err := os.Rename(file.Name(), reportPath); err != nil {
		return fmt.Errorf("replace checkpoint %q: %w", reportPath, err)
	}
	return nil
}

func writeManifest(
	runDirectory string,
	reportPath string,
	inputs runInputs,
) (string, error) {
	digest, err := digestInputs(inputs)
	if err != nil {
		return "", err
	}
	manifest := struct {
		ReportPath string `json:"reportPath"`
		Inputs     runInputs
		Digest     string
	}{
		ReportPath: reportPath,
		Inputs:     inputs,
		Digest:     digest,
	}
	content, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", fmt.Errorf("could not encode manifest: %w", err)
	}
	manifestPath := filepath.Join(runDirectory, "manifest.json")
	manifestFile, err := os.OpenFile(
		manifestPath,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		0o600,
	)
	if err != nil {
		return "", fmt.Errorf("could not create manifest: %w", err)
	}
	if _, err := manifestFile.Write(append(content, '\n')); err != nil {
		manifestFile.Close()
		return "", fmt.Errorf("could not write manifest: %w", err)
	}
	if err := manifestFile.Close(); err != nil {
		return "", fmt.Errorf("could not close manifest: %w", err)
	}
	return manifestPath, nil
}

func readManifest(path string) (manifest, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return manifest{}, err
	}
	var result manifest
	if err := json.Unmarshal(content, &result); err != nil {
		return manifest{}, fmt.Errorf("could not decode manifest: %w", err)
	}
	return result, nil
}

type manifest struct {
	ReportPath string
	Inputs     runInputs
	Digest     string
}

func readCheckReport(path string) (*checkReport, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var report checkReport
	if err := json.Unmarshal(content, &report); err != nil {
		return nil, fmt.Errorf("could not decode check report: %w", err)
	}
	if report.APIVersion != reportAPIVersion || report.Kind != reportKind {
		return nil, fmt.Errorf(
			"unsupported report type %q %q",
			report.APIVersion,
			report.Kind,
		)
	}
	return &report, nil
}

func validateResume(report *checkReport, current runInputs) error {
	if report == nil {
		return nil
	}
	if report.State != reportUnfinished {
		return fmt.Errorf(
			"resume file %q is already complete; it cannot be resumed",
			report.ID,
		)
	}
	if current.SourceCommit == "" || current.SourceCommit != report.Inputs.SourceCommit ||
		current.Profile != report.Inputs.Profile || !slices.Equal(current.Workspaces, report.Inputs.Workspaces) {
		return errors.New("resume inputs do not match a verified clean Git candidate and workspace plan")
	}
	if len(report.Phases) != len(current.Workspaces)*len(checkPhases) {
		return errors.New("checkpoint phase count does not match the discovered workspaces")
	}
	for index, phase := range report.Phases {
		workspace := current.Workspaces[index/len(checkPhases)]
		if phase.Workspace != workspace || phase.Phase != checkPhases[index%len(checkPhases)] {
			return errors.New("checkpoint phase order does not match the current plan")
		}
	}
	return nil
}

type runOptions struct {
	jsonReportPath      string
	resumePath          string
	allowUniverseGrowth bool
}

func parseRunFlags(args []string) (runOptions, error) {
	flags := flag.NewFlagSet("run_full_repo_check", flag.ContinueOnError)
	var opts runOptions
	flags.StringVar(
		&opts.jsonReportPath,
		"json-report",
		"",
		"write the versioned JSON report to this path",
	)
	flags.StringVar(
		&opts.resumePath,
		"resume",
		"",
		"resume an unfinished report from this path",
	)
	flags.BoolVar(
		&opts.allowUniverseGrowth,
		"allow-universe-growth",
		false,
		"resume even when the target universe grew",
	)
	if err := flags.Parse(args); err != nil {
		return runOptions{}, err
	}
	if opts.resumePath == "" && opts.allowUniverseGrowth {
		return runOptions{}, fmt.Errorf(
			"--allow-universe-growth requires --resume",
		)
	}
	return opts, nil
}

// runInputs record the exact binding a check ran or will run against.
type runInputs struct {
	// SourceCommit binds phase reuse to clean, unchanged Git source.
	SourceCommit    string           `json:"sourceCommit,omitempty"`
	Workspaces      []string         `json:"workspaces"`
	Profile         string           `json:"profile,omitempty"`
	TargetUniverses map[string]int64 `json:"targetUniverses"`
}

type checkStep struct {
	workspace string
	phase     string
}

// checkReport is the versioned, resumable JSON report schema.
type checkReport struct {
	APIVersion     string      `json:"apiVersion"`
	Kind           string      `json:"kind"`
	ID             string      `json:"id"`
	StartedAt      string      `json:"startedAt,omitempty"`
	Inputs         runInputs   `json:"inputs"`
	Workspaces     []string    `json:"workspaces,omitempty"`
	Phases         []jsonPhase `json:"phases"`
	TargetUniverse int64       `json:"targetUniverse"`
	State          string      `json:"state"`
	ResumeMarker   string      `json:"resumeMarker,omitempty"`
}

func writeReport(
	runDirectory string,
	results []checkResult,
	generatedAt time.Time,
) (string, error) {
	var report strings.Builder
	fmt.Fprintln(&report, "# Full repository check")
	fmt.Fprintln(&report)
	fmt.Fprintf(
		&report,
		"Generated at: `%s`\n\n",
		generatedAt.UTC().Format(time.RFC3339),
	)
	fmt.Fprintln(
		&report,
		"Scope: normal `//...` expansion through `bazel`. This excludes `manual`",
	)
	fmt.Fprintln(
		&report,
		"targets, incompatible targets, and optional configuration matrices.",
	)
	fmt.Fprintln(&report)
	fmt.Fprintln(
		&report,
		"| Workspace | Phase | Command | Result | Duration | Log |",
	)
	fmt.Fprintln(&report, "|---|---|---|---|---:|---|")
	for _, result := range results {
		status := "PASS"
		if result.exitCode != 0 {
			status = "FAIL"
		}
		relativeLog, err := relativeLogPath(runDirectory, result)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(
			&report,
			"| %s | %s | `%s` | %s (exit %d) | %.1fs | [%s](%s) |\n",
			result.workspace,
			result.phase,
			displayCommand(result),
			status,
			result.exitCode,
			result.durationSeconds,
			relativeLog,
			relativeLog,
		)
	}

	fmt.Fprintln(&report)
	fmt.Fprintln(&report, "## Failed commands")
	fmt.Fprintln(&report)
	fmt.Fprintln(
		&report,
		"| Workspace | Phase | Exit code | Diagnostic log |",
	)
	fmt.Fprintln(&report, "|---|---|---:|---|")
	failures := 0
	for _, result := range results {
		if result.exitCode == 0 {
			continue
		}
		failures++
		relativeLog, err := relativeLogPath(runDirectory, result)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(
			&report,
			"| %s | %s | %d | [%s](%s) |\n",
			result.workspace,
			result.phase,
			result.exitCode,
			relativeLog,
			relativeLog,
		)
	}
	if failures == 0 {
		fmt.Fprintln(&report, "| None | None | 0 | None |")
	}

	reportPath := filepath.Join(runDirectory, "report.md")
	reportFile, err := os.OpenFile(
		reportPath,
		os.O_CREATE|os.O_TRUNC|os.O_WRONLY,
		0o600,
	)
	if err != nil {
		return "", fmt.Errorf("could not create report: %w", err)
	}
	if _, err := io.WriteString(reportFile, report.String()); err != nil {
		reportFile.Close()
		return "", fmt.Errorf("could not write report: %w", err)
	}
	if err := reportFile.Close(); err != nil {
		return "", fmt.Errorf("could not close report: %w", err)
	}
	return reportPath, nil
}

func countTargets(
	newCommand commandFactory,
	candidate workspace,
	repoRoot string,
) (int64, error) {
	process := newCommand(
		"bazel",
		"query",
		"//...",
		"--output=label_kind",
	)
	process.Dir = filepath.Join(repoRoot, candidate.path)
	var output strings.Builder
	process.Stdout = &output
	process.Stderr = io.Discard
	if err := process.Run(); err != nil {
		return 0, fmt.Errorf(
			"could not expand target universe for %s: %w",
			candidate.name,
			err,
		)
	}
	return int64(strings.Count(output.String(), "\n")), nil
}

func collectTargetUniverses(
	repositoryWorkspaces []workspace,
	newCommand commandFactory,
	repoRoot string,
	progress io.Writer,
) (map[string]int64, error) {
	fmt.Fprintf(progress, "Expanding target universes with bazel query ...\n")
	counts := make(map[string]int64, len(repositoryWorkspaces))
	for _, candidate := range repositoryWorkspaces {
		count, err := countTargets(newCommand, candidate, repoRoot)
		if err != nil {
			return nil, err
		}
		counts[candidate.name] = count
		fmt.Fprintf(progress, "%s: %d targets\n", candidate.name, count)
	}
	return counts, nil
}

func validateUniverseGrowth(
	report *checkReport,
	current runInputs,
	allow bool,
) error {
	if report == nil {
		return nil
	}
	for workspace, previous := range report.Inputs.TargetUniverses {
		count := current.TargetUniverses[workspace]
		if count < previous {
			return fmt.Errorf("target universe for %s was reduced from %d to %d; refusing to resume", workspace, previous, count)
		}
		if count > previous && !allow {
			return fmt.Errorf("target universe for %s grew from %d to %d; pass --allow-universe-growth to recheck that workspace", workspace, previous, count)
		}
	}
	return nil
}

func execute(
	getenv func(string) string,
	newCommand commandFactory,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	opts, err := parseRunFlags(args)
	if err != nil {
		fmt.Fprintln(stderr, "could not parse flags:", err)
		return 2
	}
	repoRoot, err := repositoryRoot(getenv)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if opts.jsonReportPath == os.DevNull {
		opts.jsonReportPath = ""
	}
	if err := checkExportPath(opts.jsonReportPath); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	paths, err := workspaces.Discover(repoRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	repositoryWorkspaces := make([]workspace, 0, len(paths))
	for _, path := range paths {
		name := path
		if path == "." {
			name = "root"
		}
		repositoryWorkspaces = append(repositoryWorkspaces, workspace{name: name, path: path})
	}
	startedAt := time.Now()

	var prior *checkReport
	if opts.resumePath != "" {
		prior, err = readCheckReport(opts.resumePath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}

	inputs := runInputs{
		Workspaces:   workspaceNames(repositoryWorkspaces),
		Profile:      "full",
		SourceCommit: cleanSourceCommit(repoRoot),
	}
	universes, err := collectTargetUniverses(
		repositoryWorkspaces,
		newCommand,
		repoRoot,
		stdout,
	)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	inputs.TargetUniverses = universes
	if err := validateUniverseGrowth(prior, inputs, opts.allowUniverseGrowth); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := validateResume(prior, inputs); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	runDirectory, err := createRunDirectory(repoRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	checkpoint := filepath.Join(runDirectory, "checkpoint.json")
	results, report, err := runChecks(
		repositoryWorkspaces,
		repoRoot,
		runDirectory,
		checkpoint,
		newCommand,
		stdout,
		inputs,
		prior,
		startedAt,
	)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	reportPath, err := writeReport(runDirectory, results, startedAt)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "Report: %s\n", reportPath)
	if _, err := writeManifest(runDirectory, reportPath, inputs); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if inputs.SourceCommit != "" && cleanSourceCommit(repoRoot) != inputs.SourceCommit {
		fmt.Fprintln(stderr, "source changed before the final report")
		return 1
	}
	report.State = reportComplete
	allPassed := true
	for _, result := range results {
		if result.status == "unexecuted" {
			report.State = reportUnfinished
		}
		if result.status != "pass" {
			allPassed = false
		}
	}
	if err := writeJSONReport(checkpoint, *report); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if opts.jsonReportPath != "" {
		if err := checkExportPath(opts.jsonReportPath); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := writeJSONReport(opts.jsonReportPath, *report); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if !allPassed {
		return 1
	}
	return 0
}

func workspaceNames(repositoryWorkspaces []workspace) []string {
	names := make([]string, 0, len(repositoryWorkspaces))
	for _, candidate := range repositoryWorkspaces {
		names = append(names, candidate.name)
	}
	return names
}

func main() {
	os.Exit(execute(os.Getenv, exec.Command, os.Args[1:], os.Stdout, os.Stderr))
}
