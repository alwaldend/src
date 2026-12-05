package main

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

// main runs the installer with the two certificate paths supplied by Bazel.
func main() {
	command := &cobra.Command{
		Use:          "install_ca ROOT_CA SERVER_CA",
		Short:        "Install the local TLS certificate authorities on Ubuntu or Fedora",
		Args:         cobra.ExactArgs(2),
		SilenceUsage: true,
		RunE: func(command *cobra.Command, sources []string) error {
			if err := install(command.Context(), sources); err != nil {
				return fmt.Errorf("install host CA certificates: %w", err)
			}
			return nil
		},
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := command.ExecuteContext(ctx)
	stop()
	if err != nil {
		os.Exit(1)
	}
}

// trustStore selects the system anchor directory and refresh command.
func trustStore() (string, []string, error) {
	source := "/etc/os-release"
	release, err := os.ReadFile(source)
	if errors.Is(err, os.ErrNotExist) {
		source = "/usr/lib/os-release"
		release, err = os.ReadFile(source)
	}
	if err != nil {
		return "", nil, fmt.Errorf("read distribution ID from %q: %w", source, err)
	}
	for line := range strings.SplitSeq(string(release), "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		if key != "ID" {
			continue
		}
		switch id := strings.Trim(value, `"'`); id {
		case "ubuntu":
			return "/usr/local/share/ca-certificates", []string{"/usr/sbin/update-ca-certificates", "--fresh"}, nil
		case "fedora":
			return "/etc/pki/ca-trust/source/anchors", []string{"/usr/bin/update-ca-trust", "extract"}, nil
		default:
			return "", nil, fmt.Errorf("unsupported Linux distribution %q", id)
		}
	}
	return "", nil, fmt.Errorf("missing distribution ID in %q", source)
}

// install checks both inputs before replacing the anchors and refreshing trust.
func install(ctx context.Context, sources []string) error {
	directory, refresh, err := trustStore()
	if err != nil {
		return fmt.Errorf("select system trust store: %w", err)
	}
	if os.Geteuid() != 0 {
		if err := installWithSudo(ctx, sources); err != nil {
			return fmt.Errorf("run installer with sudo: %w", err)
		}
		return nil
	}
	if _, err := exec.LookPath(refresh[0]); err != nil {
		return fmt.Errorf("find trust store updater %q (provided by ca-certificates): %w", refresh[0], err)
	}

	names := [...]string{"pki_ca_root.crt", "pki_ca_servers.crt"}
	var certificates [len(names)][]byte
	for index, source := range sources {
		certificate, err := readCertificate(source)
		if err != nil {
			return fmt.Errorf("load CA certificate %q: %w", source, err)
		}
		certificates[index] = certificate
	}

	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create trust anchor directory %q: %w", directory, err)
	}
	lock, err := os.Open(directory)
	if err != nil {
		return fmt.Errorf("open trust anchor directory %q: %w", directory, err)
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("lock trust anchor directory %q: %w", directory, err)
	}
	for index, name := range names {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("install anchor %q: %w", name, err)
		}
		destination := filepath.Join(directory, name)
		if err := replaceCertificate(destination, certificates[index]); err != nil {
			return fmt.Errorf("install anchor %q: %w", destination, err)
		}
	}

	command := exec.CommandContext(ctx, refresh[0], refresh[1:]...)
	command.Env = append(os.Environ(), "PATH=/usr/sbin:/usr/bin:/sbin:/bin")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("refresh system trust with %q: %w", refresh[0], err)
	}
	return nil
}

// installWithSudo restarts only the installer with root privileges.
func installWithSudo(ctx context.Context, sources []string) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve installer executable: %w", err)
	}
	args := []string{"-u", "root", "--", executable}
	for _, source := range sources {
		absolute, err := filepath.Abs(source)
		if err != nil {
			return fmt.Errorf("resolve certificate path %q: %w", source, err)
		}
		args = append(args, absolute)
	}
	command := exec.CommandContext(ctx, "/usr/bin/sudo", args...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("execute sudo: %w", err)
	}
	return nil
}

// readCertificate reads the first CA certificate from a PEM certificate chain.
func readCertificate(source string) ([]byte, error) {
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("read certificate: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("expected a PEM-encoded certificate")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse X.509 certificate: %w", err)
	}
	if !certificate.IsCA {
		return nil, errors.New("certificate does not have CA basic constraints")
	}
	return pem.EncodeToMemory(block), nil
}

// replaceCertificate stages an anchor in its destination directory before renaming it.
func replaceCertificate(destination string, data []byte) (result error) {
	file, err := os.CreateTemp(filepath.Dir(destination), ".ca-install-*")
	if err != nil {
		return fmt.Errorf("create temporary certificate: %w", err)
	}
	defer func() {
		if result == nil {
			return
		}
		if err := os.Remove(file.Name()); err != nil {
			result = errors.Join(result, fmt.Errorf("remove temporary certificate: %w", err))
		}
	}()
	_, writeErr := file.Write(data)
	modeErr := file.Chmod(0o644)
	closeErr := file.Close()
	if err := errors.Join(writeErr, modeErr, closeErr); err != nil {
		return fmt.Errorf("write temporary certificate: %w", err)
	}
	if err := os.Rename(file.Name(), destination); err != nil {
		return fmt.Errorf("replace certificate: %w", err)
	}
	return nil
}
