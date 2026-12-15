package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// main fixes the service endpoints so arguments cannot redirect credentials.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cmd := newCommand(endpoints{
		storage:    "https://storage.yandexcloud.net",
		iam:        "https://iam.api.cloud.yandex.net/iam/v1/tokens",
		images:     "https://compute.api.cloud.yandex.net/compute/v1/images",
		operations: "https://operation.api.cloud.yandex.net/operations/",
		wait:       30 * time.Minute,
	})
	if err := cmd.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// newCommand exposes caller-defined image settings without accepting secrets as flags.
func newCommand(api endpoints) *cobra.Command {
	var aws, disk, checksum, bucket, prefix, folder, family, name string
	cmd := &cobra.Command{
		Use: "yc_image", Short: "Publish a prepared disk as a private Yandex Compute image",
		Args: cobra.NoArgs, SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if disk == "" || bucket == "" || folder == "" || family == "" {
				return fmt.Errorf("provide --disk, --bucket, --family and a folder via --folder-id or YC_FOLDER_ID")
			}
			if strings.ContainsAny(bucket, "/\\?#") || strings.Contains("/"+prefix+"/", "/../") || path.IsAbs(prefix) {
				return fmt.Errorf("expected a bucket name and relative object prefix")
			}
			localDisk, err := filepath.Abs(disk)
			if err != nil {
				return fmt.Errorf("resolve disk path: %w", err)
			}
			info, err := os.Stat(localDisk)
			if err != nil {
				return fmt.Errorf("inspect disk: %w", err)
			}
			if !info.Mode().IsRegular() || info.Size() == 0 {
				return fmt.Errorf("expected a nonempty disk file")
			}
			digest := ""
			if checksum != "" {
				digest, err = verifiedDigest(localDisk, checksum)
				if err != nil {
					return fmt.Errorf("verify disk: %w", err)
				}
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), time.Hour)
			defer cancel()
			token, err := api.authenticate(ctx)
			if err != nil {
				return fmt.Errorf("authenticate service account: %w", err)
			}
			object := path.Join(prefix, digest, filepath.Base(disk))
			uri, err := api.upload(ctx, aws, bucket, object, localDisk)
			if err != nil {
				return fmt.Errorf("publish object %q: %w", object, err)
			}
			if name == "" {
				name = family + "-" + time.Now().UTC().Format("20060102150405")
			}
			operation, err := api.create(ctx, token, folder, family, name, uri)
			if err != nil {
				return fmt.Errorf("create Compute image %q: %w", name, err)
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Compute operation %s for %s\n", operation.ID, name)
			id, err := api.waitReady(ctx, token, operation)
			if err != nil {
				return fmt.Errorf("wait for image %q: %w", name, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s READY\n", name, id)
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&disk, "disk", "", "Prepared disk file")
	flags.StringVar(&checksum, "sha256-file", "", "Verify the disk against a sha256sum file and include its digest in the object key")
	flags.StringVar(&bucket, "bucket", "", "Private Object Storage bucket")
	flags.StringVar(&prefix, "prefix", "", "Object key prefix before the disk filename")
	flags.StringVar(&folder, "folder-id", os.Getenv("YC_FOLDER_ID"), "Destination Compute folder")
	flags.StringVar(&family, "family", "", "Compute image family")
	flags.StringVar(&name, "name", "", "Image name (defaults to the family and UTC timestamp)")
	flags.StringVar(&aws, "aws", "aws", "AWS CLI executable")
	return cmd
}
