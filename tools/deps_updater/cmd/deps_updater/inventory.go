package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bazelbuild/buildtools/build"
)

// otherLockFamilies identifies tracked lockfiles delegated to future adapters.
var otherLockFamilies = map[string]string{
	"uv.lock":            "uv",
	"pnpm-lock.yaml":     "pnpm",
	"MODULE.bazel.lock":  "bazel",
	"maven_install.json": "maven",
	"maven_lock.json":    "maven",
	"hugo_lock.json":     "hugo",
	"ansible_lock.json":  "ansible",
	"go.sum":             "go",
	"Cargo.lock":         "cargo",
}

// repositoryInventory identifies tracked dependency owners and their consumers.
type repositoryInventory struct {
	// config sets the directory scope for each dependency manager.
	config *updaterConfig
	// tracked contains all paths in the Git index, including non-owner inputs.
	tracked map[string]bool
	// binaryFiles lists registered inputs and conventional binary configuration files.
	binaryFiles []string
	// registrations maps each lock's toolchain names to the apparent repositories used by its consumers.
	registrations map[string]map[string]string
	// otherLocks identifies tracked locks owned by other dependency managers.
	otherLocks map[string]string
	// moduleFiles lists the module inputs reachable from the root MODULE.bazel.
	moduleFiles []string
}

// binaryExtension collects tags and imports for one Bazel extension instance across module fragments.
type binaryExtension struct {
	// generated maps each selected toolchain to its extension-generated repository.
	generated map[string]map[string]string
	// imports maps generated names to the apparent names supplied by use_repo.
	imports map[string]string
}

// inventory discovers the current worktree inputs, following only its root module's includes.
func inventory(ctx context.Context, root, gitExecutable string, config *updaterConfig) (_ *repositoryInventory, resultErr error) {
	output, err := runInCheckout(ctx, root, gitExecutable, "ls-files", "--cached", "-z")
	if err != nil {
		return nil, fmt.Errorf("list tracked inputs in %q: %w", root, err)
	}
	result := &repositoryInventory{
		config:        config,
		tracked:       make(map[string]bool),
		registrations: make(map[string]map[string]string),
		otherLocks:    make(map[string]string),
	}
	binaryFiles := make(map[string]bool)
	for filename := range bytes.SplitSeq(output, []byte{0}) {
		if len(filename) == 0 {
			continue
		}
		file := string(filename)
		result.tracked[file] = true
		if path.Base(file) == "binary_toolchain.json" && config.includes(binaryManager, file) {
			binaryFiles[file] = true
		} else if family := otherLockFamilies[path.Base(file)]; family != "" && config.includes(family, file) {
			result.otherLocks[file] = family
		}
	}

	if len(config.Managers[binaryManager]) == 0 {
		return result, nil
	}
	workspace, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open module workspace %q: %w", root, err)
	}
	defer func() {
		if err := workspace.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close module workspace %q: %w", root, err))
		}
	}()
	seen := make(map[string]bool)
	extensions := make(map[string]*binaryExtension)
	pending := []string{"MODULE.bazel"}
	for len(pending) > 0 {
		file := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[file] {
			continue
		}
		seen[file] = true
		if !result.tracked[file] {
			return nil, fmt.Errorf("module input %q is not tracked", file)
		}
		includes, err := result.readModule(workspace, file, extensions)
		if err != nil {
			return nil, fmt.Errorf("read module registrations in %q: %w", file, err)
		}
		pending = append(pending, includes...)
	}
	for _, extension := range extensions {
		for file, generated := range extension.generated {
			binaryFiles[file] = true
			if result.registrations[file] == nil {
				result.registrations[file] = make(map[string]string)
			}
			for id, name := range generated {
				apparent := extension.imports[name]
				if apparent == "" {
					apparent = name
				}
				if previous := result.registrations[file][id]; previous == "" || apparent < previous {
					result.registrations[file][id] = apparent
				}
			}
		}
	}
	result.binaryFiles = slices.Sorted(maps.Keys(binaryFiles))
	result.moduleFiles = slices.Sorted(maps.Keys(seen))
	return result, nil
}

// readModule collects locally bound extension tags and includes from one module fragment.
func (inv *repositoryInventory) readModule(root *os.Root, file string, extensions map[string]*binaryExtension) ([]string, error) {
	data, err := root.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", file, err)
	}
	module, err := build.ParseModule(file, data)
	if err != nil {
		return nil, fmt.Errorf("parse %q: %w", file, err)
	}
	bindings := make(map[string]*binaryExtension)
	var includes []string
	for _, stmt := range module.Stmt {
		if assignment, ok := stmt.(*build.AssignExpr); ok {
			name, named := assignment.LHS.(*build.Ident)
			if !named {
				continue
			}
			call, ok := assignment.RHS.(*build.CallExpr)
			if !ok || !isBinaryExtension(call) {
				delete(bindings, name.Name)
				continue
			}
			// Bazel shares a nonisolated extension instance across include() files.
			scope := ""
			if isolate, _ := build.NewRule(call).Attr("isolate").(*build.Ident); isolate != nil && isolate.Name == "True" {
				scope = file + ":" + name.Name
			}
			if extensions[scope] == nil {
				extensions[scope] = &binaryExtension{generated: make(map[string]map[string]string), imports: make(map[string]string)}
			}
			bindings[name.Name] = extensions[scope]
			continue
		}
		call, ok := stmt.(*build.CallExpr)
		if !ok {
			continue
		}
		rule := build.NewRule(call)
		kind := rule.Kind()
		if kind == "include" {
			if len(call.List) != 1 {
				return nil, errors.New("include requires a single module label")
			}
			include, err := modulePath(literalString(call.List[0]))
			if err != nil {
				return nil, fmt.Errorf("resolve include: %w", err)
			}
			includes = append(includes, include)
		} else if kind == "use_repo" && len(call.List) > 0 {
			if name, ok := call.List[0].(*build.Ident); ok && bindings[name.Name] != nil {
				if err := bindings[name.Name].useRepo(call.List[1:]); err != nil {
					return nil, fmt.Errorf("resolve use_repo for %q: %w", name.Name, err)
				}
			}
		} else if receiver, ok := strings.CutSuffix(kind, ".toolchains"); ok && bindings[receiver] != nil {
			if err := bindings[receiver].registerBinary(rule, inv); err != nil {
				return nil, fmt.Errorf("resolve %s: %w", kind, err)
			}
		}
	}
	return includes, nil
}

// isBinaryExtension recognizes bindings to the repository's binary-toolchain extension.
func isBinaryExtension(call *build.CallExpr) bool {
	if build.NewRule(call).Kind() != "use_extension" || len(call.List) < 2 {
		return false
	}
	return literalString(call.List[0]) == "//tools/rules_binary_toolchain/rules:binary_toolchain_extension.bzl" &&
		literalString(call.List[1]) == "binary_toolchain_extension"
}

// literalString extracts a static Bazel string without evaluating a module.
func literalString(expr build.Expr) string {
	if literal, ok := expr.(*build.StringExpr); ok {
		return literal.Value
	}
	return ""
}

// modulePath resolves an absolute main-repository source label to its Git path.
func modulePath(label string) (string, error) {
	value, ok := strings.CutPrefix(label, "//")
	if !ok {
		return "", fmt.Errorf("expected a literal //package:file label, got %q", label)
	}
	pkg, name, explicit := strings.Cut(value, ":")
	if !explicit {
		name = path.Base(pkg)
	}
	file := name
	if pkg != "" {
		file = pkg + "/" + name
	}
	if !fs.ValidPath(file) || file == "." || strings.ContainsAny(file, "\\:\x00") {
		return "", fmt.Errorf("invalid source label %q", label)
	}
	return file, nil
}

// useRepo records positional imports and keyword aliases for the public repository mapping.
func (extension *binaryExtension) useRepo(args []build.Expr) error {
	for _, arg := range args {
		generated := literalString(arg)
		apparent := generated
		if assignment, ok := arg.(*build.AssignExpr); ok {
			local, ok := assignment.LHS.(*build.Ident)
			if !ok {
				return errors.New("use_repo alias must be an identifier")
			}
			apparent, generated = local.Name, literalString(assignment.RHS)
		}
		if generated == "" || apparent == "" {
			return errors.New("use_repo requires literal repository names")
		}
		if previous := extension.imports[generated]; previous == "" || apparent < previous {
			extension.imports[generated] = apparent
		}
	}
	return nil
}

// registerBinary mirrors the extension's union of toolchains and toolchains_map.
func (extension *binaryExtension) registerBinary(rule *build.Rule, inv *repositoryInventory) error {
	label := rule.AttrString("lock")
	if strings.HasPrefix(label, "@") {
		return nil // An external source has no tracked owner in this checkout.
	}
	file, err := modulePath(label)
	if err != nil {
		return fmt.Errorf("resolve binary lock: %w", err)
	}
	if !inv.config.includes(binaryManager, file) {
		return nil
	}
	if !inv.tracked[file] {
		return fmt.Errorf("registered binary configuration %q is not tracked", file)
	}
	names := rule.AttrStrings("toolchains")
	if names == nil && rule.Attr("toolchains") != nil {
		return errors.New("toolchains must be a literal string list")
	}
	selected := make(map[string]string)
	for _, name := range names {
		selected[name] = name
	}
	if mapping := rule.Attr("toolchains_map"); mapping != nil {
		dict, ok := mapping.(*build.DictExpr)
		if !ok {
			return errors.New("toolchains_map must be a literal string dictionary")
		}
		for _, pair := range dict.List {
			name, alias := literalString(pair.Key), literalString(pair.Value)
			if name == "" || alias == "" {
				return errors.New("toolchains_map requires literal, nonempty names")
			}
			selected[name] = alias
		}
	}
	if extension.generated[file] == nil {
		extension.generated[file] = selected
	} else {
		maps.Copy(extension.generated[file], selected)
	}
	return nil
}

// bazelInputs follows the tracked workspace imports used by the root Bazel invocation.
func (inv *repositoryInventory) bazelInputs(root string) ([]string, error) {
	seen := make(map[string]bool)
	pending := []string{".bazelrc"}
	for len(pending) > 0 {
		file := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[file] || !inv.tracked[file] {
			continue
		}
		seen[file] = true
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			return nil, fmt.Errorf("read Bazel configuration %q: %w", file, err)
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			line, _, _ = strings.Cut(line, "#")
			line = strings.TrimSpace(line)
			separator := strings.IndexAny(line, " \t")
			if separator < 0 {
				continue
			}
			directive := line[:separator]
			if directive != "import" && directive != "try-import" {
				continue
			}
			filename := strings.Trim(strings.TrimSpace(line[separator:]), "\"'")
			filename = strings.TrimPrefix(filename, "%workspace%/")
			if filepath.IsAbs(filename) {
				filename, err = filepath.Rel(root, filename)
				if err != nil {
					return nil, fmt.Errorf("resolve Bazel import %q: %w", filename, err)
				}
			}
			pending = append(pending, filepath.Clean(filename))
		}
	}
	return slices.Sorted(maps.Keys(seen)), nil
}
