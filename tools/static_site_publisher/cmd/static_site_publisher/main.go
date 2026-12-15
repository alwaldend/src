package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"git.alwaldend.com/alwaldend/src/projects/al/pkg/al"
	"github.com/spf13/cobra"
)

// main cancels transfers if the operator interrupts the publisher.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := newCommand().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// newCommand exposes separate operations for the startup document and rendered content.
func newCommand() *cobra.Command {
	var rclone, buckets, config, host, dir string
	var dryRun bool
	cmd := &cobra.Command{Use: "static_site_publisher", SilenceUsage: true}
	flags := cmd.PersistentFlags()
	flags.StringVar(&rclone, "rclone", "rclone", "Rclone executable")
	flags.StringVar(&buckets, "buckets", "", "Bucket manifest")
	flags.StringVar(&config, "config", "", "Guest startup document")
	flags.BoolVar(&dryRun, "dry-run", false, "Preview transfers without writing objects")
	var names map[string]string
	var settings struct{ Sites []string }
	cmd.PersistentPreRunE = func(c *cobra.Command, _ []string) error {
		if err := readJSON(buckets, &names); err != nil {
			return fmt.Errorf("read bucket manifest: %w", err)
		}
		cfg, content := names["config"], names["content"]
		if !keySegment.MatchString(cfg) || !keySegment.MatchString(content) ||
			cfg == content || cfg == names["state"] || content == names["state"] {
			return fmt.Errorf("expected distinct config and content buckets")
		}
		if err := readJSON(config, &settings); err != nil {
			return fmt.Errorf("read startup document: %w", err)
		}
		if len(settings.Sites) == 0 {
			return fmt.Errorf("empty site list")
		}
		return nil
	}
	upload := func(c *cobra.Command, input io.Reader, args ...string) error {
		args = append(args, "--s3-no-check-bucket")
		if dryRun {
			args = append(args, "--dry-run")
		}
		if err := al.RunCommand(al.CommandArgs{
			Ctx: c.Context(), Name: rclone, Args: args,
			Stdin: input, Stdout: c.OutOrStdout(), Stderr: c.ErrOrStderr(),
		}); err != nil {
			return fmt.Errorf("rclone %s: %w", args[0], err)
		}
		return nil
	}
	cmd.AddCommand(&cobra.Command{
		Use: "config", Short: "Upload the guest startup document", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			file, err := filepath.EvalSymlinks(config)
			if err != nil {
				return fmt.Errorf("resolve startup document: %w", err)
			}
			if err := upload(c, nil, "copyto", "--ignore-times", file, "remote:"+names["config"]+"/config.json"); err != nil {
				return fmt.Errorf("publish configuration: %w", err)
			}
			return nil
		},
	})
	site := &cobra.Command{
		Use: "site", Short: "Upload one rendered site and switch its release", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if !slices.Contains(settings.Sites, host) || !keySegment.MatchString(host) {
				return fmt.Errorf("select a hostname from the startup document")
			}
			if dir == "" {
				return fmt.Errorf("provide --dir with a rendered site")
			}
			if !filepath.IsAbs(dir) {
				dir = filepath.Join(os.Getenv("BUILD_WORKING_DIRECTORY"), dir)
			}
			if err := checkSite(dir); err != nil {
				return fmt.Errorf("check rendered site: %w", err)
			}
			release := rand.Text()
			root := "remote:" + names["content"] + "/sites/" + host
			if err := upload(c, nil, "copy", "--immutable", "--header-upload", "Cache-Control: no-cache", dir, root+"/releases/"+release); err != nil {
				return fmt.Errorf("upload release %s: %w", release, err)
			}
			pointer := fmt.Sprintf("{\"release\":%q}\n", release)
			if err := upload(c, strings.NewReader(pointer), "rcat", root+"/current.json"); err != nil {
				return fmt.Errorf("promote release %s: %w", release, err)
			}
			fmt.Fprintf(c.OutOrStdout(), "%s %s\n", host, release)
			return nil
		},
	}
	site.Flags().StringVar(&host, "host", "", "Configured hostname")
	site.Flags().StringVar(&dir, "dir", "", "Directory containing index.html")
	cmd.AddCommand(site)
	return cmd
}

// keySegment keeps a bucket or hostname within a single object-key segment.
var keySegment = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)

// readJSON loads a caller-provided manifest.
func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %q: %w", path, err)
	}
	if err := json.Unmarshal(data, value); err != nil {
		return fmt.Errorf("decode %q: %w", path, err)
	}
	return nil
}

// checkSite rejects missing indexes, symlinks and special files before transfer.
func checkSite(dir string) error {
	index, err := os.Lstat(filepath.Join(dir, "index.html"))
	if err != nil {
		return fmt.Errorf("inspect index.html: %w", err)
	}
	if !index.Mode().IsRegular() {
		return fmt.Errorf("index.html must be a regular file")
	}
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("inspect %q: %w", path, err)
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return fmt.Errorf("expected a regular file at %q", path)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("walk site: %w", err)
	}
	return nil
}
