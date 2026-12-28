package worker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"
)

// AccountKey accepts exactly one provider-supplied key without SSH options.
func AccountKey() (string, error) {
	publicKey := strings.TrimSpace(os.Getenv("SSH_PUBLIC_KEY"))
	key, _, options, rest, err := ssh.ParseAuthorizedKey([]byte(publicKey))
	if err != nil || len(options) != 0 || len(rest) != 0 || strings.ContainsAny(publicKey, "\r\n") {
		return "", errors.New("SSH_PUBLIC_KEY must contain one OpenSSH public key without options")
	}
	return string(ssh.MarshalAuthorizedKey(key)), nil
}

// StartSSH starts account access before downloads and limits forwarding to the
// local backend. The returned context ends if sshd exits. Call stop to reap it.
func StartSSH(parent context.Context, key string, port int) (context.Context, func(), error) {
	ctx, cancel := context.WithCancelCause(parent)
	daemon, err := startSSH(ctx, key, port)
	if err != nil {
		cancel(err)
		return nil, nil, fmt.Errorf("prepare SSH: %w", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		err := daemon.Wait()
		if err == nil {
			err = errors.New("unexpected exit")
		}
		cancel(fmt.Errorf("sshd: %w", err))
	}()
	return ctx, func() { cancel(nil); <-done }, nil
}

// startSSH supplies the account and host key normally created by Debian postinst.
func startSSH(ctx context.Context, key string, port int) (*exec.Cmd, error) {
	if _, err := user.Lookup("sshd"); err != nil {
		if err := child(ctx, "useradd", "--system", "--no-create-home", "--home-dir", "/run/sshd", "--shell", "/usr/sbin/nologin", "sshd").Run(); err != nil {
			return nil, fmt.Errorf("create privilege separation user: %w", err)
		}
	}
	if err := os.MkdirAll("/run/sshd", 0o755); err != nil {
		return nil, fmt.Errorf("create privilege separation directory: %w", err)
	}
	if err := os.WriteFile("/run/authorized_keys", []byte(key), 0o600); err != nil {
		return nil, fmt.Errorf("install operator key: %w", err)
	}
	const host = "/etc/ssh/ssh_host_ed25519_key"
	if _, err := os.Stat(host); errors.Is(err, os.ErrNotExist) {
		if err := child(ctx, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", host).Run(); err != nil {
			return nil, fmt.Errorf("generate host key: %w", err)
		}
	}
	if err := child(ctx, "ssh-keygen", "-lf", host+".pub").Run(); err != nil {
		return nil, fmt.Errorf("report host fingerprint: %w", err)
	}
	daemon := child(ctx, "/usr/sbin/sshd", "-D", "-e", "-f", "/dev/null", "-h", host,
		"-o", "AuthorizedKeysFile=/run/authorized_keys", "-o", "AuthenticationMethods=publickey",
		"-o", "PermitRootLogin=prohibit-password", "-o", "AllowUsers=root", "-o", "AllowAgentForwarding=no",
		"-o", "AllowTcpForwarding=local", "-o", fmt.Sprintf("PermitOpen=127.0.0.1:%d", port))
	if err := daemon.Start(); err != nil {
		return nil, fmt.Errorf("start sshd: %w", err)
	}
	return daemon, nil
}

// child gives each process a bounded graceful shutdown.
func child(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}
