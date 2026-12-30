package routing_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// readInput reads a declared file from the main repository.
func readInput(t *testing.T, name string) string {
	t.Helper()
	path, err := runfiles.Rlocation(os.Getenv("TEST_WORKSPACE") + "/" + name)
	if err != nil {
		t.Fatalf("locate %s: %v", name, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

// routes retains the trigger for each row that selects one or more skills.
func routes(t *testing.T, name, column string) map[string][]string {
	t.Helper()
	rows := make(map[string][]string)
	code := regexp.MustCompile("`([^`]+)`")
	inTable := false
	for line := range strings.SplitSeq(readInput(t, name), "\n") {
		cells := strings.Split(strings.TrimSpace(line), "|")
		if len(cells) != 4 {
			inTable = false
			continue
		}
		cell := strings.TrimSpace(cells[2])
		if cell == column {
			inTable = true
			continue
		}
		if inTable {
			trigger := strings.TrimSpace(cells[1])
			for _, match := range code.FindAllStringSubmatch(cell, -1) {
				rows[trigger] = append(rows[trigger], match[1])
			}
		}
	}
	if len(rows) == 0 {
		t.Fatalf("%s: no skill routes found under %q", name, column)
	}
	return rows
}

// TestSharedTaskRoutes checks decisions where swapping two installed skills
// would preserve the catalog while sending an agent to the wrong procedure.
func TestSharedTaskRoutes(t *testing.T) {
	rows := routes(t, "AGENTS.md", "Load")
	for fragment, want := range map[string][]string{
		"infra/**":                    {"repo-infra"},
		"Kustomize":                   {"repo-kustomize"},
		"ExternalSecrets":             {"repo-kustomize"},
		"existing Helm":               {"repo-helm"},
		"Vault policy":                {"repo-secrets"},
		"directory layout":            {"project-layout"},
		"existing Bazel target":       {"al-bazel"},
		"build graph":                 {"al-bazel", "repo-bazel"},
		"updating a repository skill": {"bazel-rules-skill"},
	} {
		var got []string
		for trigger, skills := range rows {
			if strings.Contains(trigger, fragment) {
				got = append(got, skills...)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("AGENTS.md: trigger containing %q selects %v, want %v", fragment, got, want)
		}
	}
}

// routedNames collects the distinct skills selected by any trigger.
func routedNames(rows map[string][]string) map[string]bool {
	names := make(map[string]bool)
	for _, skills := range rows {
		for _, skill := range skills {
			names[skill] = true
		}
	}
	return names
}

// TestSkillRouting requires every discovered skill to have a route and every
// route to select an installed skill. Only OpenSpec operations are delegated.
func TestSkillRouting(t *testing.T) {
	direct := routedNames(routes(t, "AGENTS.md", "Load"))
	operations := routedNames(routes(t, "projects/al/skills/al-openspec/SKILL.md", "Upstream skill"))
	for _, name := range strings.Fields(readInput(t, "tools/agents/test/routing/catalog.txt")) {
		table := direct
		owner := "AGENTS.md"
		if strings.HasPrefix(name, "openspec-") {
			table = operations
			owner = "al-openspec"
		}
		if !table[name] {
			t.Errorf("%s: missing route for %q", owner, name)
		}
		delete(table, name)
	}
	for name := range direct {
		t.Errorf("AGENTS.md: unknown or delegated skill %q", name)
	}
	for name := range operations {
		t.Errorf("al-openspec: unknown or non-operation skill %q", name)
	}
}
