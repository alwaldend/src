package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// main probes the compositor, refreshes the catalog or activates a desktop entry.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var api cluster
	configure := func(*cobra.Command, []string) error {
		var err error
		api, err = connect("https://kubernetes.default.svc", "/var/run/secrets/kubernetes.io/serviceaccount")
		if err != nil {
			return fmt.Errorf("configure catalog client: %w", err)
		}
		return nil
	}
	cmd := &cobra.Command{Use: "catalog", SilenceUsage: true}
	cmd.AddCommand(&cobra.Command{
		Use:  "probe SOCKET",
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return checkDisplay(args[0])
		},
	}, &cobra.Command{
		Use:     "sync",
		PreRunE: configure,
		Args:    cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for {
				if err := api.refresh(cmd.Context(), "/usr/local/share/applications"); err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "Refresh catalog:", err)
				}
				select {
				case <-cmd.Context().Done():
					return
				case <-ticker.C:
				}
			}
		},
	}, &cobra.Command{
		Use:     "launch NAME",
		PreRunE: configure,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := api.launch(cmd.Context(), args[0]); err != nil {
				return fmt.Errorf("launch %q: %w", args[0], err)
			}
			return nil
		},
	})
	if err := cmd.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// checkDisplay verifies that the compositor accepts Wayland connections.
func checkDisplay(path string) error {
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return fmt.Errorf("connect to Wayland display %q: %w", path, err)
	}
	if err := conn.Close(); err != nil {
		return fmt.Errorf("close Wayland probe: %w", err)
	}
	return nil
}
