package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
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

// worker owns at most one incremental output directory for its lifetime.
type worker struct {
	// base is an optional parent directory on a volume with room for Android.
	base string
	// out is uniquely allocated per process, outside request sandboxes.
	out string
	// key is the full action configuration, excluding ordinary source contents.
	key string
}

// reset drops state after failure, a configuration change or shutdown.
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
		w.out, err = os.MkdirTemp(w.base, "soong-worker-")
		if err != nil {
			return fmt.Errorf("allocate worker output: %w", err)
		}
		w.key = key
		return nil
	}
	root, err := os.OpenRoot(w.out)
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

// handle runs one request without retaining partial results after any failure.
func (w *worker) handle(ctx context.Context, req requestMessage) responseMessage {
	var log diagnostics
	var cfg configuration
	var err error
	if len(req.Arguments) != 1 {
		err = fmt.Errorf("expected one Soong configuration")
	} else {
		key := req.Arguments[0]
		if err = json.Unmarshal([]byte(key), &cfg); err == nil {
			err = w.prepare(key, cfg.Artifacts)
		}
		if err == nil {
			err = build(ctx, cfg, w.out, &log)
		}
	}
	resp := responseMessage{RequestID: req.RequestID, Output: log.tail.String()}
	if err != nil {
		resp.ExitCode = 1
		resp.Output += fmt.Sprintf("\nSoong build failed: %v\n", errors.Join(err, w.reset()))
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
