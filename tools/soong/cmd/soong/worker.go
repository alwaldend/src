package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// requestMessage contains the fields used by a singleplex Bazel JSON worker.
type requestMessage struct {
	// Arguments holds the expanded multiline parameter file.
	Arguments []string `json:"arguments"`
	// RequestID correlates responses with work requests.
	RequestID int `json:"requestId"`
	// Cancel identifies a late cancellation for an already answered request.
	Cancel bool `json:"cancel"`
}

// responseMessage reserves stdout for Bazel and returns diagnostics in-band.
type responseMessage struct {
	// RequestID echoes the request identifier.
	RequestID int `json:"requestId"`
	// ExitCode is zero for a successful build.
	ExitCode int `json:"exitCode"`
	// Output contains the end of the combined driver log.
	Output string `json:"output"`
}

// worker retains temporary state or opens a persistent directory per request.
type worker struct {
	// base selects persistent storage when set.
	base string
	// out is uniquely allocated per process, outside request sandboxes.
	out string
	// key is the full action configuration, excluding ordinary source contents.
	key string
}

// reset drops state after infrastructure errors, a configuration change or shutdown.
func (w *worker) reset() error {
	if w.out != "" {
		w.key = ""
		if err := os.RemoveAll(w.out); err != nil {
			return fmt.Errorf("remove worker output %q: %w", w.out, err)
		}
		w.out = ""
	}
	return nil
}

// prepare retains intermediates but requires the driver to produce each final artifact again.
func (w *worker) prepare(key string, artifacts []string) (err error) {
	if w.key != key || w.out == "" {
		if err := w.reset(); err != nil {
			return fmt.Errorf("switch configuration: %w", err)
		}
		w.out, err = os.MkdirTemp("", "soong-worker-")
		if err != nil {
			return fmt.Errorf("allocate worker output: %w", err)
		}
		w.key = key
		return nil
	}
	return clearArtifacts(w.out, artifacts)
}

// clearArtifacts prevents a failed or interrupted build from supplying stale outputs.
func clearArtifacts(out string, artifacts []string) (err error) {
	root, err := os.OpenRoot(out)
	if err != nil {
		return fmt.Errorf("open worker output: %w", err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close worker output: %w", closeErr))
		}
	}()
	for _, path := range artifacts {
		if err := root.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("clear previous artifact %q: %w", path, err)
		}
	}
	return nil
}

// buildKey ignores Soong scheduling options without changing the driver arguments.
// Bootstrap scripts use positional arguments and do not parse Soong flags.
func buildKey(cfg configuration) (string, error) {
	if cfg.Bootstrap == "" {
		args := cfg.Goals
		cfg.Goals = nil
		for i := 0; i < len(args); i++ {
			arg := args[i]
			if arg == "-j" {
				if i+1 < len(args) {
					if _, err := strconv.ParseUint(args[i+1], 10, 31); err == nil {
						i++
					}
				}
				continue
			}
			if count, ok := strings.CutPrefix(arg, "-j"); ok {
				if _, err := strconv.ParseUint(count, 10, 31); err == nil {
					continue
				}
			}
			cfg.Goals = append(cfg.Goals, arg)
		}
	}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("encode worker configuration: %w", err)
	}
	return string(encoded), nil
}

// statePath separates products and toolchains while leaving source edits to Ninja.
func statePath(base, key string, cfg configuration) (string, error) {
	hash := sha256.New()
	hash.Write([]byte(key))
	launcher, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate worker executable: %w", err)
	}
	for _, paths := range [][]string{{launcher}, cfg.Tools, cfg.StateTools} {
		for _, path := range paths {
			file, err := os.Open(path)
			if err != nil {
				return "", fmt.Errorf("open state input %q: %w", path, err)
			}
			digest := sha256.New()
			_, err = io.Copy(digest, file)
			if err = errors.Join(err, file.Close()); err != nil {
				return "", fmt.Errorf("hash state input %q: %w", path, err)
			}
			hash.Write(digest.Sum(nil))
		}
	}
	return filepath.Join(base, fmt.Sprintf("soong-v1-%x", hash.Sum(nil)[:16])), nil
}

// persistentBuild holds a directory lock from artifact cleanup through export.
// The driver inherits it so a worker crash cannot immediately admit another writer.
func persistentBuild(ctx context.Context, base, key string, cfg configuration, log io.Writer) (err error) {
	out, err := statePath(base, key, cfg)
	if err != nil {
		return err
	}
	if err := os.Mkdir(out, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("create persistent output %q: %w", out, err)
	}
	lock, err := os.OpenFile(out, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return fmt.Errorf("open persistent output %q: %w", out, err)
	}
	defer func() {
		if closeErr := lock.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("release persistent output: %w", closeErr))
		}
	}()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("lock persistent output %q: %w", out, err)
	}
	if err := clearArtifacts(out, cfg.Artifacts); err != nil {
		return err
	}
	cfg.lock = lock
	return build(ctx, cfg, out, log)
}

// diagnostics retains a bounded tail even when Ninja prints a large build log.
type diagnostics struct {
	// tail holds at most 64 KiB of the most recent output.
	tail bytes.Buffer
}

// Write discards old messages before appending the latest driver output.
func (d *diagnostics) Write(p []byte) (int, error) {
	const limit = 64 << 10
	n := len(p)
	if n >= limit {
		d.tail.Reset()
		p = p[n-limit:]
	}
	if excess := d.tail.Len() + len(p) - limit; excess > 0 {
		d.tail.Next(excess)
	}
	d.tail.Write(p)
	return n, nil
}

// handle keeps Ninja intermediates on ordinary driver exits. Only successful
// requests export files, and prepare clears declared artifacts before retrying.
func (w *worker) handle(ctx context.Context, req requestMessage) responseMessage {
	var log diagnostics
	var cfg configuration
	var err error
	if len(req.Arguments) != 1 {
		err = fmt.Errorf("expected one Soong configuration")
	} else {
		var key string
		if err = json.Unmarshal([]byte(req.Arguments[0]), &cfg); err == nil {
			key, err = buildKey(cfg)
		}
		if err == nil {
			if w.base != "" {
				err = persistentBuild(ctx, w.base, key, cfg, &log)
			} else if err = w.prepare(key, cfg.Artifacts); err == nil {
				err = build(ctx, cfg, w.out, &log)
			}
		}
	}
	resp := responseMessage{RequestID: req.RequestID, Output: log.tail.String()}
	if err != nil {
		resp.ExitCode = 1
		var exit *exec.ExitError
		if ctx.Err() != nil || !errors.As(err, &exit) || !exit.Exited() {
			err = errors.Join(err, w.reset())
		}
		resp.Output += fmt.Sprintf("\nSoong build failed: %v\n", err)
	}
	return resp
}

// serve serializes requests so two drivers never mutate the same Ninja state.
func serve(ctx context.Context, input io.Reader, output io.Writer, base string) (err error) {
	if base != "" && !filepath.IsAbs(base) {
		return fmt.Errorf("worker state directory must be absolute")
	}
	w := worker{base: base}
	defer func() { err = errors.Join(err, w.reset()) }()
	decoder, encoder := json.NewDecoder(input), json.NewEncoder(output)
	for {
		var req requestMessage
		if err := decoder.Decode(&req); err != nil {
			if errors.Is(err, io.EOF) || ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("read worker request: %w", err)
		}
		if req.Cancel {
			continue
		}
		if err := encoder.Encode(w.handle(ctx, req)); err != nil {
			return fmt.Errorf("write worker response: %w", err)
		}
	}
}

// runWorker interrupts blocked reads during Bazel shutdown so scratch space is released.
func runWorker(parent context.Context, base string) error {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()
	input, writer := io.Pipe()
	go func() {
		_, err := io.Copy(writer, os.Stdin)
		_ = writer.CloseWithError(err)
	}()
	interrupt := context.AfterFunc(ctx, func() { _ = input.CloseWithError(ctx.Err()) })
	defer interrupt()
	defer input.Close()
	if err := serve(ctx, input, os.Stdout, base); err != nil {
		return fmt.Errorf("serve Soong builds: %w", err)
	}
	return nil
}
