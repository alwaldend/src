package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fixtureWorkspaces intentionally differ from repository membership.
var fixtureWorkspaces = []workspace{{name: "root", path: "."}, {name: "tools/example", path: "tools/example"}, {name: "tools/new_module", path: "tools/new_module"}}

func writeWorkspaceModules(t *testing.T, repoRoot string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repoRoot, ".bazelignore"), []byte("out\nnode_modules\ntools/example\ntools/new_module\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, candidate := range fixtureWorkspaces {
		modulePath := filepath.Join(repoRoot, candidate.path, "MODULE.bazel")
		if err := os.MkdirAll(filepath.Dir(modulePath), 0o755); err != nil {
			t.Fatalf("os.MkdirAll() error = %v", err)
		}
		if err := os.WriteFile(modulePath, []byte("module()\n"), 0o644); err != nil {
			t.Fatalf("os.WriteFile() error = %v", err)
		}
	}
}

func TestExecuteContinuesAndWritesRestrictedArtifacts(t *testing.T) {
	repoRoot := t.TempDir()
	writeWorkspaceModules(t, repoRoot)
	getenv := func(name string) string {
		if name == "BUILD_WORKSPACE_DIRECTORY" {
			return repoRoot
		}
		return ""
	}

	commands := 0
	queries := 0
	var processes []*exec.Cmd
	var checkProcesses []*exec.Cmd
	newCommand := func(name string, args ...string) *exec.Cmd {
		if name == "bazel" && len(args) == 3 && args[0] == "query" {
			queries++
			command := exec.Command(os.Args[0], "-test.run=TestHelperProcess", "--")
			command.Env = append(
				os.Environ(),
				"GO_WANT_HELPER_PROCESS=1",
				"HELPER_EXIT_CODE=0",
				"HELPER_OUTPUT=kind(\"//target\")\n",
			)
			processes = append(processes, command)
			return command
		}
		commands++
		wantArgs := []string{"build", "//..."}
		if commands%2 == 0 {
			wantArgs[0] = "test"
		}
		if name != "bazel" ||
			strings.Join(args, " ") != strings.Join(wantArgs, " ") {
			t.Fatalf("command = %q %q, want bazel %q", name, args, wantArgs)
		}
		exitCode := 0
		if commands == 1 {
			exitCode = 9
		}
		command := exec.Command(
			os.Args[0],
			"-test.run=TestHelperProcess",
			"--",
		)
		command.Env = append(
			os.Environ(),
			"GO_WANT_HELPER_PROCESS=1",
			fmt.Sprintf("HELPER_EXIT_CODE=%d", exitCode),
		)
		checkProcesses = append(checkProcesses, command)
		return command
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if got := execute(
		getenv,
		newCommand,
		[]string{"--json-report", filepath.Join(repoRoot, "out", "full.json")},
		&stdout,
		&stderr,
	); got != 1 {
		t.Fatalf("execute() = %d, want 1", got)
	}
	if commands != 6 {
		t.Errorf("commands executed = %d, want 6", commands)
	}
	if queries != len(fixtureWorkspaces) {
		t.Errorf("query count = %d, want %d", queries, len(fixtureWorkspaces))
	}
	if got := len(processes); got != len(fixtureWorkspaces) {
		t.Fatalf("query process count = %d, want %d", got, len(fixtureWorkspaces))
	}
	if got := len(checkProcesses); got != 6 {
		t.Fatalf("check process count = %d, want 6", got)
	}
	for index, process := range checkProcesses {
		candidate := fixtureWorkspaces[index/len(checkPhases)]
		wantDir := filepath.Join(repoRoot, candidate.path)
		if process.Dir != wantDir {
			t.Errorf(
				"process %d directory = %q, want %q",
				index,
				process.Dir,
				wantDir,
			)
		}
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}

	runDirectories, err := filepath.Glob(
		filepath.Join(repoRoot, "out", "full-repo-check", "run.*"),
	)
	if err != nil {
		t.Fatalf("filepath.Glob() error = %v", err)
	}
	if len(runDirectories) != 1 {
		t.Fatalf("run directories = %v, want one", runDirectories)
	}
	runDirectory := runDirectories[0]
	assertPermissions(t, runDirectory, 0o700)
	assertPermissions(t, filepath.Join(runDirectory, "logs"), 0o700)

	reportPath := filepath.Join(runDirectory, "report.md")
	assertPermissions(t, reportPath, 0o600)
	report, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("os.ReadFile(report) error = %v", err)
	}
	for _, want := range []string{
		"| root | build | `bazel build //...` | FAIL (exit 9)",
		"| tools/new_module | test |",
		"| tools/example | test |",
		"## Failed commands",
		"| root | build | 9 |",
	} {
		if !strings.Contains(string(report), want) {
			t.Errorf("report missing %q\n%s", want, report)
		}
	}

	logs, err := os.ReadDir(filepath.Join(runDirectory, "logs"))
	if err != nil {
		t.Fatalf("os.ReadDir(logs) error = %v", err)
	}
	if len(logs) != 6 {
		t.Fatalf("log count = %d, want 6", len(logs))
	}
	firstLog := filepath.Join(runDirectory, "logs", "root.build.log")
	assertPermissions(t, firstLog, 0o600)
	contents, err := os.ReadFile(firstLog)
	if err != nil {
		t.Fatalf("os.ReadFile(log) error = %v", err)
	}
	for _, want := range []string{"helper stdout", "helper stderr"} {
		if !strings.Contains(string(contents), want) {
			t.Errorf("combined log missing %q: %s", want, contents)
		}
	}
}

func TestExecuteRejectsMissingWorkspace(t *testing.T) {
	repoRoot := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(repoRoot, "MODULE.bazel"),
		[]byte("module()\n"),
		0o644,
	); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	getenv := func(name string) string {
		if name == "BUILD_WORKSPACE_DIRECTORY" {
			return repoRoot
		}
		return ""
	}
	newCommand := func(name string, args ...string) *exec.Cmd {
		t.Fatal("command started despite missing workspace")
		return nil
	}

	var stderr bytes.Buffer
	if got := execute(getenv, newCommand, nil, &bytes.Buffer{}, &stderr); got != 1 {
		t.Fatalf("execute() = %d, want 1", got)
	}
	if !strings.Contains(
		stderr.String(),
		".bazelignore",
	) {
		t.Errorf("stderr = %q, want missing workspace", stderr.String())
	}
}

func TestJSONReportEmission(t *testing.T) {
	repoRoot := t.TempDir()
	writeWorkspaceModules(t, repoRoot)
	getenv := func(name string) string {
		if name == "BUILD_WORKSPACE_DIRECTORY" {
			return repoRoot
		}
		return ""
	}
	commandCount := 0
	newCommand := func(name string, args ...string) *exec.Cmd {
		commandCount++
		command := exec.Command(os.Args[0], "-test.run=TestHelperProcess", "--")
		command.Env = append(
			os.Environ(),
			"GO_WANT_HELPER_PROCESS=1",
			"HELPER_EXIT_CODE=0",
		)
		if name == "bazel" &&
			len(args) == 3 &&
			args[0] == "query" {
			command.Env = append(command.Env, "HELPER_OUTPUT=kind(\"//target\")\n")
		}
		return command
	}
	reportPath := filepath.Join(repoRoot, "out", "report.json")
	var stderr bytes.Buffer
	if got := execute(
		getenv,
		newCommand,
		[]string{"--json-report", reportPath},
		&bytes.Buffer{},
		&stderr,
	); got != 0 {
		t.Fatalf("execute() = %d, stderr = %s", got, stderr.String())
	}
	content, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("os.ReadFile(report) error = %v", err)
	}
	var report checkReport
	if err := json.Unmarshal(content, &report); err != nil {
		t.Fatalf("json.Unmarshal() error = %v: %s", err, content)
	}
	if report.APIVersion != reportAPIVersion {
		t.Errorf("APIVersion = %q, want %q", report.APIVersion, reportAPIVersion)
	}
	if report.Kind != reportKind {
		t.Errorf("Kind = %q, want %q", report.Kind, reportKind)
	}
	if report.State != reportComplete {
		t.Errorf("State = %q, want %q", report.State, reportComplete)
	}
	if report.Inputs.Profile != "full" {
		t.Errorf("Profile = %q, want full", report.Inputs.Profile)
	}
	if got := len(report.Workspaces); got != len(fixtureWorkspaces) {
		t.Errorf("Workspaces = %d, want %d", got, len(fixtureWorkspaces))
	}
	if report.TargetUniverse <= 0 {
		t.Errorf("TargetUniverse = %d, want positive", report.TargetUniverse)
	}
	if got := len(report.Phases); got != len(fixtureWorkspaces)*len(checkPhases) {
		t.Errorf("Phases = %d, want %d", got, len(fixtureWorkspaces)*len(checkPhases))
	}
	completed := 0
	withResults := 0
	for _, phase := range report.Phases {
		if phase.Status == "pass" {
			completed++
		}
		if phase.Result != nil {
			withResults++
			if phase.Result.DurationMS < 0 {
				t.Errorf("phase %s/%s negative duration", phase.Workspace, phase.Phase)
			}
		}
	}
	if completed != len(report.Phases) {
		t.Errorf("pass phases = %d, want %d", completed, len(report.Phases))
	}
	if withResults != len(report.Phases) {
		t.Errorf("phases with results = %d, want %d", withResults, len(report.Phases))
	}
}

// TestInterruptedAudit runs the check entry point in a child that exits after its first phase.
func TestInterruptedAudit(t *testing.T) {
	if root := os.Getenv("AL_CHECK_INTERRUPT_WORKSPACE"); root != "" {
		factory := func(name string, args ...string) *exec.Cmd {
			if args[0] == "test" {
				os.Exit(78)
			}
			return successfulPhase(name, args...)
		}
		os.Exit(execute(func(string) string { return root }, factory, nil, os.Stdout, os.Stderr))
	}

	root := t.TempDir()
	writeWorkspaceModules(t, root)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("/out/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=Check Fixture", "-c", "user.email=check@example.com", "-c", "commit.gpgSign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("fixture git %s: %v: %s", args[0], err, out)
		}
	}
	git("init", "--quiet")
	git("add", ".")
	git("commit", "--quiet", "-m", "Create audit fixture")
	// A completed JSON export can use a new nonignored path. The rolling
	// checkpoint remains private until the audit finishes and Git stays clean.
	exportPath := filepath.Join(root, "reports", "audit.json")
	var diagnostic bytes.Buffer
	runExport := func(path string) int {
		diagnostic.Reset()
		return execute(func(string) string { return root }, successfulPhase, []string{"--json-report", path}, &diagnostic, &diagnostic)
	}
	if code := runExport(exportPath); code != 0 {
		t.Fatalf("export to new directory: %d: %s", code, &diagnostic)
	}
	exported, err := readCheckReport(exportPath)
	if err != nil || exported.State != reportComplete || exported.Inputs.SourceCommit == "" {
		t.Fatalf("completed nonignored export: %#v, %v", exported, err)
	}
	if err := os.Remove(exportPath); err != nil {
		t.Fatal(err)
	}
	trackedPath := filepath.Join(root, "MODULE.bazel")
	if code := runExport(trackedPath); code == 0 || !strings.Contains(diagnostic.String(), "tracked") {
		t.Fatalf("export to tracked file: %d: %s", code, &diagnostic)
	}
	if contents, err := os.ReadFile(trackedPath); err != nil || string(contents) != "module()\n" {
		t.Fatalf("export overwrote source: %q, %v", contents, err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestInterruptedAudit$")
	child.Env = append(os.Environ(), "AL_CHECK_INTERRUPT_WORKSPACE="+root)
	if out, err := child.CombinedOutput(); err == nil || child.ProcessState.ExitCode() != 78 {
		t.Fatalf("expected interruption after first build: %v: %s", err, out)
	}
	matches, err := filepath.Glob(filepath.Join(root, "out", "full-repo-check", "run.*", "checkpoint.json"))
	if err != nil || len(matches) != 2 {
		t.Fatalf("checkpoints after completed export and process exit: %v, %v", matches, err)
	}
	var checkpoint string
	for _, path := range matches {
		report, err := readCheckReport(path)
		if err != nil {
			t.Fatal(err)
		}
		if report.State == reportUnfinished {
			checkpoint = path
		}
	}
	assertPermissions(t, checkpoint, 0o600)
	prior, err := readCheckReport(checkpoint)
	if err != nil || prior.State != reportUnfinished || len(prior.Phases) != 6 || !isCompleted(prior.Phases[0]) || prior.Phases[1].Result != nil {
		t.Fatalf("unexpected interruption checkpoint: %#v, %v", prior, err)
	}

	resume := func(expectSuccess bool) {
		t.Helper()
		var executed []string
		newCommand := func(name string, args ...string) *exec.Cmd {
			if args[0] != "query" {
				executed = append(executed, args[0])
			}
			return successfulPhase(name, args...)
		}
		var diagnostic bytes.Buffer
		code := execute(func(string) string { return root }, newCommand, []string{"--resume", checkpoint}, &diagnostic, &diagnostic)
		if expectSuccess {
			if code != 0 || strings.Join(executed, ",") != "test,build,test,build,test" {
				t.Fatalf("resume: %d phases %v: %s", code, executed, &diagnostic)
			}
		} else if code == 0 || len(executed) != 0 {
			t.Fatalf("reused changed candidate: %d phases %v: %s", code, executed, &diagnostic)
		}
	}
	newSource := filepath.Join(root, "additional.txt")
	if err := os.WriteFile(newSource, []byte("new input"), 0o600); err != nil {
		t.Fatal(err)
	}
	resume(false)
	if err := os.Remove(newSource); err != nil {
		t.Fatal(err)
	}
	resume(true)
	matches, err = filepath.Glob(filepath.Join(root, "out", "full-repo-check", "run.*", "checkpoint.json"))
	if err != nil || len(matches) != 3 {
		t.Fatalf("checkpoints after resume: %v, %v", matches, err)
	}
	for _, path := range matches {
		if path == checkpoint {
			continue
		}
		finished, err := readCheckReport(path)
		if err == nil && finished.ResumeMarker == "" {
			continue
		}
		if err != nil || finished.State != reportComplete || finished.ResumeMarker != prior.ID ||
			len(finished.Phases) != len(prior.Phases) || !isCompleted(finished.Phases[0]) ||
			finished.Phases[0].Result.Log != prior.Phases[0].Result.Log {
			t.Fatalf("unexpected resumed result: %#v, %v", finished, err)
		}
		// Expose the actual before/after reports with the Bazel test outputs.
		if outputs := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); outputs != "" {
			for name, report := range map[string]*checkReport{"interrupted.json": prior, "resumed.json": finished} {
				if err := writeJSONReport(filepath.Join(outputs, name), *report); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if err := os.WriteFile(filepath.Join(root, "MODULE.bazel"), []byte("module(name='changed')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resume(false)
	git("commit", "-qam", "Change input without changing target count")
	resume(false)
}

// successfulPhase runs a fixture child for a successful Bazel query or phase.
func successfulPhase(name string, args ...string) *exec.Cmd {
	command := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$", "--")
	command.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1", "HELPER_EXIT_CODE=0")
	return command
}

func TestResumeWithDifferentInputsRefuses(t *testing.T) {
	report := checkReport{
		APIVersion: reportAPIVersion,
		Kind:       reportKind,
		ID:         "full-repo-check.test",
		Inputs: runInputs{
			Workspaces:      []string{"root"},
			Profile:         "full",
			TargetUniverses: map[string]int64{"root": 42},
		},
		TargetUniverse: 42,
		State:          reportUnfinished,
	}
	if err := validateResume(&report, runInputs{}); err == nil {
		t.Error("validateResume() accepted different inputs")
	} else if !strings.Contains(err.Error(), "inputs do not match") {
		t.Errorf("error = %v, want inputs do not match", err)
	}
}

func TestResumeRejectsTargetUniverseReduction(t *testing.T) {
	report := checkReport{
		APIVersion: reportAPIVersion,
		Kind:       reportKind,
		ID:         "full-repo-check.test",
		Inputs: runInputs{
			Workspaces:      []string{"root"},
			Profile:         "full",
			TargetUniverses: map[string]int64{"root": 100},
		},
		TargetUniverse: 100,
		State:          "unfinished",
	}
	err := validateUniverseGrowth(
		&report,
		runInputs{TargetUniverses: map[string]int64{"root": 80}},
		false,
	)
	if err == nil {
		t.Error("validateUniverseGrowth() accepted reduction")
	} else if !strings.Contains(err.Error(), "was reduced") {
		t.Errorf("error = %v, want reduction message", err)
	}
	// Growth is refused unless explicitly allowed.
	err = validateUniverseGrowth(
		&report,
		runInputs{TargetUniverses: map[string]int64{"root": 120}},
		false,
	)
	if err == nil {
		t.Error("validateUniverseGrowth() accepted growth without allow")
	}
	if err := validateUniverseGrowth(
		&report,
		runInputs{TargetUniverses: map[string]int64{"root": 120}},
		true,
	); err != nil {
		t.Errorf("validateUniverseGrowth() with allow error = %v", err)
	}
}

func assertPermissions(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat(%q) error = %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("permissions for %q = %o, want %o", path, got, want)
	}
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	if output := os.Getenv("HELPER_OUTPUT"); output != "" {
		fmt.Fprint(os.Stdout, output)
	}
	fmt.Fprintln(os.Stdout, "helper stdout")
	fmt.Fprintln(os.Stderr, "helper stderr")
	exitCode, err := strconv.Atoi(os.Getenv("HELPER_EXIT_CODE"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(exitCode)
}
