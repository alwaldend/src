package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// run selects discovery or exact replay, and publishes only a completed plan or batch.
func (u *updater) run(ctx context.Context, action, filename string, out io.Writer) error {
	if err := withTransaction(ctx, u.root, func(root, state string) error {
		journal := filepath.Join(state, "recovery.json")
		if action == "update" {
			if err := recoverUpdate(ctx, root, u.git, journal); err != nil {
				return fmt.Errorf("recover previous update: %w", err)
			}
			if err := os.RemoveAll(filepath.Join(state, "work")); err != nil {
				return fmt.Errorf("clear abandoned staging checkout: %w", err)
			}
		} else if _, err := os.Lstat(journal); err == nil {
			return fmt.Errorf("an interrupted update needs recovery; run update before reporting")
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("inspect recovery journal: %w", err)
		}
		if filename != "" && !filepath.IsAbs(filename) {
			filename = filepath.Join(root, filename)
		}
		if err := u.runLocked(ctx, root, state, action, filename, out); err != nil {
			return fmt.Errorf("process dependency %s: %w", action, err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("access checkout: %w", err)
	}
	return nil
}

// runLocked uses a single consistent snapshot to report, save, or apply an exact plan.
func (u *updater) runLocked(ctx context.Context, root, state, action, filename string, out io.Writer) error {
	config, err := readConfig(root)
	if err != nil {
		return err
	}
	var plan *updatePlan
	if filename != "" && action == "update" {
		plan, err = readPlan(filename)
		if err != nil {
			return fmt.Errorf("open supplied plan: %w", err)
		}
		if err := plan.checkScope(config); err != nil {
			return err
		}
		if len(plan.Owners) == 0 {
			return reportEmpty(out)
		}
	}
	inv, err := inventory(ctx, root, u.git, config)
	if err != nil {
		return fmt.Errorf("discover dependency owners: %w", err)
	}
	if len(inv.binaryFiles) > 0 {
		if err := u.publisher.prepare(ctx, u.now); err != nil {
			return fmt.Errorf("prepare fetch cache: %w", err)
		}
	}
	if plan == nil {
		plan, err = u.discover(ctx, inv, out)
		if err != nil {
			return fmt.Errorf("plan binary updates: %w", err)
		}
	}
	if action == "report" {
		if filename != "" {
			if err := writePlan(u.root, filename, inv.tracked, plan); err != nil {
				return fmt.Errorf("save plan: %w", err)
			}
		}
		return nil
	}
	var outputs []string
	var count int
	for _, owner := range plan.Owners {
		if _, ok := inv.registrations[owner.File]; !ok {
			return fmt.Errorf("unregistered binary toolchain input %q", owner.File)
		}
		for _, update := range owner.Updates {
			if inv.registrations[owner.File][update.ID] == "" {
				return fmt.Errorf("unregistered toolchain %q in %q", update.ID, owner.File)
			}
		}
		if len(owner.Updates) > 0 {
			outputs = append(outputs, owner.File)
			count += len(owner.Updates)
		}
	}
	if count == 0 {
		return reportEmpty(out)
	}
	inputs, err := inv.bazelInputs(root)
	if err != nil {
		return fmt.Errorf("identify Bazel verification inputs: %w", err)
	}
	inputs = append(inputs, inv.moduleFiles...)
	inputs = append(inputs, configPath)
	for _, f := range []string{"MODULE.bazel.lock", ".bazelversion", ".bazeliskrc"} {
		if inv.tracked[f] {
			inputs = append(inputs, f)
		}
	}
	if err := applyStage(ctx, root, state, u.git, inputs, outputs, func(stage string) error {
		stagedConfig, err := readConfig(stage)
		if err != nil {
			return fmt.Errorf("read staged updater configuration: %w", err)
		}
		if err := plan.checkScope(stagedConfig); err != nil {
			return err
		}
		var checks []consumerCheck
		for _, owner := range plan.Owners {
			if len(owner.Updates) == 0 {
				continue
			}
			staged, err := u.applyOwner(ctx, stage, owner, inv.registrations[owner.File], stagedConfig.cutoff(owner.File, u.now))
			if err != nil {
				return fmt.Errorf("stage %q: %w", owner.File, err)
			}
			checks = append(checks, staged...)
		}
		if err := verifyBinaryConsumers(ctx, stage, checks); err != nil {
			return fmt.Errorf("verify staged consumers: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("apply dependency plan: %w", err)
	}
	if _, err := fmt.Fprintf(out, "Updated toolchains: %d. Changed files: %d.\n", count, len(outputs)); err != nil {
		return fmt.Errorf("write update result: %w", err)
	}
	return nil
}

// reportEmpty confirms a successful no-op for a generated or supplied plan.
func reportEmpty(out io.Writer) error {
	if _, err := fmt.Fprintln(out, "No updates planned."); err != nil {
		return fmt.Errorf("write empty plan result: %w", err)
	}
	return nil
}

// discover reports all tracked owners and includes only eligible upgrades in the returned plan.
func (u *updater) discover(ctx context.Context, inv *repositoryInventory, out io.Writer) (*updatePlan, error) {
	plan := &updatePlan{SchemaVersion: 1, Owners: []planOwner{}}
	for _, file := range inv.binaryFiles {
		selected := inv.registrations[file]
		if len(selected) == 0 {
			if _, err := fmt.Fprintf(out, "%s  manual: no active registration\n", file); err != nil {
				return nil, fmt.Errorf("write inventory: %w", err)
			}
			continue
		}
		lock := filepath.Join(u.root, file)
		inspection, err := u.editor.inspect(ctx, lock)
		if err != nil {
			return nil, fmt.Errorf("inspect %q: %w", file, err)
		}
		owner := planOwner{Tool: binaryManager, File: file, InputSHA256: inspection.InputSHA256}
		cutoff := inv.config.cutoff(file, u.now)
		seen := make(map[string]bool)
		for _, tool := range inspection.Toolchains {
			message := "manual: no active registration"
			if selected[tool.ID] != "" {
				seen[tool.ID] = true
				target, status, err := u.candidate(ctx, file, tool.ID, tool.Version, cutoff)
				if err != nil {
					return nil, fmt.Errorf("check %s in %q: %w", tool.ID, file, err)
				}
				message = status
				if target != "" {
					owner.Updates = append(owner.Updates, planUpdate{ID: tool.ID, From: tool.Version, To: target})
				}
			}
			if _, err := fmt.Fprintf(out, "%s  %s  %s  %s\n", file, tool.ID, tool.Version, message); err != nil {
				return nil, fmt.Errorf("write dependency report: %w", err)
			}
		}
		for id := range selected {
			if !seen[id] {
				return nil, fmt.Errorf("registration %q has no matching toolchain in %q", id, file)
			}
		}
		if len(owner.Updates) > 0 {
			plan.Owners = append(plan.Owners, owner)
		}
	}
	for _, file := range slices.Sorted(maps.Keys(inv.otherLocks)) {
		if _, err := fmt.Fprintf(out, "%s  manual: %s updates are not implemented\n", file, inv.otherLocks[file]); err != nil {
			return nil, fmt.Errorf("write lock inventory: %w", err)
		}
	}
	return plan, nil
}

// candidate derives the publisher from the registered group and selects its newest eligible release.
func (u *updater) candidate(ctx context.Context, file, id, from string, cutoff time.Time) (string, string, error) {
	group, err := u.editor.group(ctx, filepath.Join(u.root, file), id, from)
	if errors.Is(err, errMapping) {
		return "", "manual: " + err.Error(), nil
	}
	if err != nil {
		return "", "", fmt.Errorf("read active group: %w", err)
	}
	candidate, err := u.publisher.latest(ctx, group.source, cutoff)
	var issue *eligibilityError
	if errors.As(err, &issue) {
		return "", "held: " + issue.Error(), nil
	}
	if err != nil {
		return "", "", fmt.Errorf("list releases of %s: %w", group.source.repo, err)
	}
	if candidate == nil {
		return "", "current", nil
	}
	return candidate.version, "-> " + candidate.version, nil
}

// consumerCheck identifies the Bazel binaries to verify after the entire batch has been staged.
type consumerCheck struct {
	// repository is the registered external repository name, including any alias.
	repository string
	// id identifies the lock declaration.
	id string
	// version is the release selected by the plan.
	version string
	// assets supplies verified distfiles for the consumer build.
	assets map[string]verifiedAsset
	// binaries names the executable targets compatible with this host.
	binaries []string
}

// applyOwner verifies each exact target and submits the group to the editor using its current digest.
func (u *updater) applyOwner(ctx context.Context, stage string, owner planOwner, registered map[string]string, cutoff time.Time) ([]consumerCheck, error) {
	checks := make([]consumerCheck, 0, len(owner.Updates))
	lock := filepath.Join(stage, owner.File)
	state, err := u.editor.inspect(ctx, lock)
	if err != nil {
		return nil, fmt.Errorf("inspect staged owner: %w", err)
	}
	if state.InputSHA256 != owner.InputSHA256 {
		return nil, fmt.Errorf("stale plan for %s: input SHA-256 changed", owner.File)
	}
	for _, update := range owner.Updates {
		group, err := u.editor.group(ctx, lock, update.ID, update.From)
		if err != nil {
			return nil, fmt.Errorf("read planned %s: %w", update.ID, err)
		}
		target, ok := group.source.version(group.source.tag(update.To))
		if !ok || target != update.To || compareVersions(target, update.From) <= 0 {
			return nil, fmt.Errorf("expected an exact upgrade for %s from %q, got %q", update.ID, update.From, update.To)
		}
		release, err := u.publisher.exact(ctx, group.source, target, cutoff)
		if err != nil {
			return nil, fmt.Errorf("check %s %s: %w", update.ID, target, err)
		}
		assets, err := u.publisher.verify(ctx, release)
		if err != nil {
			return nil, fmt.Errorf("verify assets for %s %s: %w", update.ID, target, err)
		}
		if err := u.editor.putGroup(ctx, lock, state.InputSHA256, target, group, assets); err != nil {
			return nil, fmt.Errorf("set %s to %s: %w", update.ID, target, err)
		}
		checks = append(checks, consumerCheck{repository: registered[update.ID], id: update.ID, version: target, assets: assets, binaries: group.hostBinaries})

		state, err = u.editor.inspect(ctx, lock)
		if err != nil {
			return nil, fmt.Errorf("inspect updated %s: %w", update.ID, err)
		}
	}
	return checks, nil
}
