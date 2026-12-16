//go:build ignore

package main

import (
	"android/soong/finder"
	"android/soong/finder/fs"
	"android/soong/ui/build"
	"android/soong/ui/logger"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/blueprint"
	"github.com/google/blueprint/bootstrap"
)

// config uses the upstream bootstrap defaults with no product invocations.
type config struct {
	// BlueprintConfig supplies the release's bootstrap settings.
	build.BlueprintConfig
	// out is the launcher's private output directory.
	out string
}

// OutDir keeps Ninja state outside the source tree.
func (c config) OutDir() string { return c.out }

// SoongOutDir holds the bootstrap graph and Go intermediates.
func (c config) SoongOutDir() string { return filepath.Join(c.out, "soong") }

// HostToolDir matches the Linux host tool location in Soong.
func (c config) HostToolDir() string { return filepath.Join(c.out, "host/linux-x86/bin") }

// moduleList finds Android.bp files using Android's directory exclusions.
func moduleList(out string) (string, error) {
	root, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("locate Android root: %w", err)
	}
	files, err := finder.New(finder.CacheParams{
		WorkingDirectory: root,
		RootDirs:         []string{"."},
		ExcludeDirs:      []string{".git", ".repo"},
		PruneFiles:       []string{".out-dir", ".find-ignore"},
		IncludeFiles:     []string{"Android.bp"},
	}, fs.OsFs, logger.New(io.Discard), filepath.Join(out, "files.db"))
	if err != nil {
		return "", fmt.Errorf("scan %q for Android modules: %w", root, err)
	}
	defer files.Shutdown()
	paths := files.FindNamedAt(".", "Android.bp")
	if len(paths) == 0 {
		return "", fmt.Errorf("no Android.bp files in %q", root)
	}
	slices.Sort(paths)
	list := filepath.Join(out, "Android.bp.list")
	if err := os.WriteFile(list, []byte(strings.Join(paths, "\n")), 0o644); err != nil {
		return "", fmt.Errorf("write module list %q: %w", list, err)
	}
	return list, nil
}

// main emits the bootstrap graph without running the primary builder.
func main() {
	c := config{out: os.Getenv("OUT_DIR")}
	if c.out == "" {
		log.Fatal("missing OUT_DIR")
	}
	list, err := moduleList(c.out)
	if err != nil {
		log.Fatal(err)
	}
	ctx := blueprint.NewContext()
	ctx.SetIgnoreUnknownModuleTypes(true)
	args := bootstrap.Args{
		ModuleListFile: list,
		OutFile:        filepath.Join(c.SoongOutDir(), "bootstrap.ninja"),
	}
	if _, err := bootstrap.RunBlueprint(args, bootstrap.DoEverything, ctx, c); err != nil {
		log.Fatalf("generate %s: %v", args.OutFile, err)
	}
}
