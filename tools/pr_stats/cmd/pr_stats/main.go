package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/spf13/cobra"
)

// main runs the report command with cancellable network requests.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmd := reportCommand()
	if err := cmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// reportCommand renders one repository to standard output.
func reportCommand() *cobra.Command {
	var repositoryURL, forge, asOf, tokenEnv string
	var weeks int
	cmd := &cobra.Command{
		Use:           "pr_stats",
		Short:         "Generate a weekly pull request activity report",
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if weeks < 2 || weeks > 260 {
				return fmt.Errorf("--weeks must be between 2 and 260")
			}
			repository, err := parseRepository(forge, repositoryURL)
			if err != nil {
				return fmt.Errorf("select report source: %w", err)
			}
			var token string
			if tokenEnv != "" {
				if repository.api.Scheme != "https" {
					return fmt.Errorf("--token-env requires an HTTPS repository")
				}
				token = os.Getenv(tokenEnv)
				if token == "" {
					return fmt.Errorf("token environment variable %q is empty", tokenEnv)
				}
			}
			now := time.Now().UTC()
			reference := now
			cutoff := now
			if asOf != "" {
				reference, err = time.Parse(time.DateOnly, asOf)
				if err != nil {
					return fmt.Errorf("parse --as-of: %w", err)
				}
				if reference.After(now) {
					return fmt.Errorf("--as-of cannot be in the future")
				}
				cutoff = reference.AddDate(0, 0, 1)
				if cutoff.After(now) {
					cutoff = now
				}
			}
			pulls, err := repository.listPullRequests(cmd.Context(), token)
			if err != nil {
				return fmt.Errorf("read pull requests for %s: %w", repository.name, err)
			}
			referenceWeek := weekStart(reference)
			activity := summarize(pulls, referenceWeek.AddDate(0, 0, 7), cutoff, weeks+1)
			previous := summarize(pulls, referenceWeek, cutoff.AddDate(0, 0, -7), 1)[0]
			if err := writeReport(cmd.OutOrStdout(), repository, activity, previous, cutoff); err != nil {
				return fmt.Errorf("write report for %s: %w", repository.name, err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&repositoryURL, "repo", "", "Repository web URL (required)")
	cmd.Flags().StringVar(&forge, "forge", "forgejo", "Forge API (forgejo or github)")
	cmd.Flags().StringVar(&asOf, "as-of", "", "Include activity through this UTC date (YYYY-MM-DD, defaults to now)")
	cmd.Flags().StringVar(&tokenEnv, "token-env", "", "Environment variable holding the selected forge's API token")
	cmd.Flags().IntVar(&weeks, "weeks", 12, "Number of completed UTC weeks preceding the reference week")
	return cmd
}
