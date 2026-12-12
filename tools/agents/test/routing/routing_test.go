package routing_test

import (
	"os"
	"regexp"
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

// routes extracts code spans from the skill column, ignoring trigger examples
// and links to procedures that live outside the skill catalog.
func routes(t *testing.T, name, column string) map[string]bool {
	t.Helper()
	names := make(map[string]bool)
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
			for _, match := range code.FindAllStringSubmatch(cell, -1) {
				names[match[1]] = true
			}
		}
	}
	if len(names) == 0 {
		t.Fatalf("%s: no skill routes found under %q", name, column)
	}
	return names
}

// TestSkillRouting requires every discovered skill to have a route and every
// route to select an installed skill. Only OpenSpec operations are delegated.
func TestSkillRouting(t *testing.T) {
	direct := routes(t, "AGENTS.md", "Load")
	operations := routes(t, "projects/al/skills/al-openspec/SKILL.md", "Upstream skill")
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
