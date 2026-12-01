package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/spf13/cobra"
)

// updater binds a checkout, its tools, and the evaluation time shared by one command.
type updater struct {
	// root is the caller's repository, independent of Bazel's runfiles directory.
	root string
	// git locates Git for inventory and private checkout operations.
	git string
	// editor invokes the ruleset's offline binary toolchain CLI.
	editor binaryEditor
	// publisher discovers GitHub releases and verifies their selected assets.
	publisher *githubPublisher
	// now determines publication eligibility throughout this invocation.
	now time.Time
}

// newUpdater locates the configured editor only when a subcommand needs it.
func newUpdater() (*updater, error) {
	root := os.Getenv("BUILD_WORKSPACE_DIRECTORY")
	if root == "" {
		var err error
		root, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("locate working directory: %w", err)
		}
	}
	editor, err := runfiles.Rlocation(os.Getenv("BINARY_TOOLCHAIN"))
	if err != nil {
		return nil, fmt.Errorf("locate binary_toolchain runfile: %w", err)
	}
	git, err := exec.LookPath("git")
	if err != nil {
		return nil, fmt.Errorf("locate git: %w", err)
	}
	return &updater{
		root: root, git: git, editor: binaryEditor(editor), now: time.Now().UTC(),
		publisher: newGitHubPublisher(root),
	}, nil
}

// command defines the two actions. Help and root invocation never open the repository.
func command(open func() (*updater, error)) *cobra.Command {
	root := &cobra.Command{Use: "deps_updater", Short: "Report and apply repository dependency updates", SilenceUsage: true, SilenceErrors: true}
	for _, spec := range []struct{ name, description, planHelp string }{
		{"report", "Report eligible releases and manual dependencies", "Save the exact update plan to FILE"},
		{"update", "Verify and apply all planned updates together", "Apply the exact updates in FILE (default: generate a plan)"},
	} {
		var filename string
		sub := &cobra.Command{
			Use: spec.name, Short: spec.description, Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if cmd.Flags().Changed("plan") && filename == "" {
					return fmt.Errorf("--plan requires a filename")
				}
				app, err := open()
				if err != nil {
					return fmt.Errorf("open updater: %w", err)
				}
				if err := app.run(cmd.Context(), cmd.Name(), filename, cmd.OutOrStdout()); err != nil {
					return fmt.Errorf("%s: %w", cmd.Name(), err)
				}
				return nil
			},
		}
		sub.Flags().StringVar(&filename, "plan", "", spec.planHelp)
		root.AddCommand(sub)
	}
	return root
}

// main propagates interruption to publisher requests and staged commands.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := command(newUpdater).ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
