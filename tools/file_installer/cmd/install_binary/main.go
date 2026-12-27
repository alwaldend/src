package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// main adapts installer arguments and reports operation failures.
func main() {
	var sources, names []string
	var directory string
	var cache bool
	command := &cobra.Command{
		Use:          "install_binary",
		Short:        "Install standalone executables with atomic replacement per file",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(command *cobra.Command, arguments []string) error {
			if len(sources) != len(names) {
				return errors.New("each --source requires a matching --name")
			}
			for i, source := range sources {
				if err := install(command.Context(), source, names[i], directory, cache); err != nil {
					return fmt.Errorf("install executable %q: %w", names[i], err)
				}
			}
			return nil
		},
	}
	command.Flags().StringArrayVar(&sources, "source", nil, "Standalone source executable (repeat with --name)")
	command.Flags().StringArrayVar(&names, "name", nil, "Installed command name in source order")
	command.Flags().BoolVar(&cache, "cache", false, "Use ~/.cache/alwaldend/tools instead of ~/.local/bin")
	command.Flags().StringVar(&directory, "directory", "", "Override the destination directory")
	for _, flag := range []string{"source", "name"} {
		if err := command.MarkFlagRequired(flag); err != nil {
			fmt.Fprintf(os.Stderr, "configure installer: %s\n", err)
			os.Exit(1)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := command.ExecuteContext(ctx)
	stop()
	if err != nil {
		os.Exit(1)
	}
}

// install copies a regular executable before atomically replacing its destination.
func install(ctx context.Context, source, name, directory string, cache bool) (result error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("invalid command name %q", name)
	}
	if directory == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("resolve home directory: %w", err)
		}
		if cache {
			directory = filepath.Join(home, ".cache", "alwaldend", "tools")
		} else {
			directory = filepath.Join(home, ".local", "bin")
		}
	}
	// Reject special files before opening them. A FIFO can block during Open.
	metadata, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("inspect source %q: %w", source, err)
	}
	if !metadata.Mode().IsRegular() {
		return fmt.Errorf("source %q is not a regular executable", source)
	}
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open source %q: %w", source, err)
	}
	defer func() {
		if err := input.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("close source %q: %w", source, err))
		}
	}()
	info, err := input.Stat()
	if err != nil {
		return fmt.Errorf("inspect source %q: %w", source, err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf("source %q is not a regular executable", source)
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create destination directory %q: %w", directory, err)
	}
	output, err := os.CreateTemp(directory, "."+name+"-*")
	if err != nil {
		return fmt.Errorf("create temporary executable: %w", err)
	}
	temporary := output.Name()
	defer func() {
		if result == nil {
			return
		}
		if err := os.Remove(temporary); err != nil && !errors.Is(err, os.ErrNotExist) {
			result = errors.Join(result, fmt.Errorf("remove temporary executable: %w", err))
		}
	}()
	copyErr := copyExecutable(ctx, output, input, info.Size())
	modeErr := output.Chmod(0o755)
	closeErr := output.Close()
	if err := errors.Join(copyErr, modeErr, closeErr); err != nil {
		return fmt.Errorf("write temporary executable: %w", err)
	}
	destination := filepath.Join(directory, name)
	repair := cache && unreadableEntry(destination)
	if err := os.Rename(temporary, destination); err != nil {
		return fmt.Errorf("replace executable %q: %w", destination, err)
	}
	if repair {
		return recordRepair(directory, name)
	}
	return nil
}

// unreadableEntry checks the caller's access without opening pipes or devices.
func unreadableEntry(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return os.IsPermission(err)
	}
	if !info.Mode().IsRegular() {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return true
	}
	return file.Close() != nil
}

// recordRepair lets Bazel notice a same-name replacement it could not hash.
func recordRepair(directory, name string) error {
	stamp, err := os.CreateTemp(directory, ".repair-*")
	if err != nil {
		return fmt.Errorf("create cache repair stamp: %w", err)
	}
	path := stamp.Name()
	_, writeErr := stamp.WriteString(filepath.Base(path))
	if err := errors.Join(writeErr, stamp.Close()); err != nil {
		return fmt.Errorf("write cache repair stamp: %w", errors.Join(err, os.Remove(path)))
	}
	if err := os.Rename(path, filepath.Join(directory, "."+name+".repair")); err != nil {
		return fmt.Errorf("publish cache repair stamp: %w", errors.Join(err, os.Remove(path)))
	}
	return nil
}

// copyExecutable copies the size observed at open and checks for cancellation between chunks.
func copyExecutable(ctx context.Context, output, input *os.File, size int64) error {
	const chunkSize = 1 << 20
	for size > 0 {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("copy executable: %w", err)
		}
		count, err := io.CopyN(output, input, min(size, chunkSize))
		if err != nil {
			return fmt.Errorf("copy source %q: %w", input.Name(), err)
		}
		size -= count
	}
	return nil
}
