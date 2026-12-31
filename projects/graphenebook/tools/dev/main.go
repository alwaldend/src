package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"
)

// innerPath is the read-only mount of this executable in the private session.
const innerPath = "/graphenebook"

// viewerCSS replaces the host package's blank custom.css for offline use.
//
//go:embed viewer.css
var viewerCSS []byte

// viewerPrefs configures only the temporary Firefox viewer.
const viewerPrefs = `user_pref("media.peerconnection.ice.loopback", true);
user_pref("browser.startup.homepage_override.mstone", "ignore");
user_pref("datareporting.policy.firstRunURL", "");
user_pref("datareporting.healthreport.uploadEnabled", false);
user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.shell.checkDefaultBrowser", false);
`

// offlinePrefs allows loopback ICE without a default route using simulated media.
const offlinePrefs = `user_pref("media.navigator.streams.fake", true);
user_pref("permissions.default.microphone", 1);
`

// main cancels the entire isolated process tree on an interrupted launch.
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if os.Args[0] == fastbootPath {
		if err := fastbootPC(ctx, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[0] == networkPath {
		if err := prepareNetwork(ctx, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[0] == innerPath {
		if err := session(ctx, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := devCommand().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// devCommand accepts the original Cuttlefish arguments alongside the QEMU profiles.
func devCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "run HOST_ARCHIVE CVD INPUT ALLOCATOR IMAGES... -- [--offline] [CLIENT ...]",
		Args:         cobra.ArbitraryArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			n := cmd.ArgsLenAtDash()
			if n < 5 {
				return errors.New("launch with bazel run //projects/graphenebook:run")
			}
			if err := launch(cmd.Context(), args[:n], args[n:]); err != nil {
				return fmt.Errorf("launch GrapheneBook: %w", err)
			}
			return nil
		},
	}
	cmd.AddCommand(qemuCommand(), pcCommand(), pcAndroidCommand())
	return cmd
}

// foreground keeps the client attached to the invoking terminal.
func foreground(ctx context.Context, args []string) error {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	return nil
}

// launch keeps expanded Android images on disk and removes only this session.
func launch(ctx context.Context, inputs, client []string) (err error) {
	if _, err := os.Stat("/dev/kvm"); err != nil {
		return fmt.Errorf("GrapheneBook requires KVM: %w", err)
	}
	root := filepath.Join(os.Getenv("BUILD_WORKSPACE_DIRECTORY"), "out", "graphenebook")
	if err := os.MkdirAll(root, 0o700); err != nil {
		return fmt.Errorf("prepare desktop scratch: %w", err)
	}
	dir, err := os.MkdirTemp(root, "session-")
	if err != nil {
		return fmt.Errorf("create session directory: %w", err)
	}
	defer func() {
		if failure := os.RemoveAll(dir); failure != nil {
			err = errors.Join(err, fmt.Errorf("remove session directory: %w", failure))
		}
	}()
	fmt.Fprintln(os.Stderr, "Preparing disposable GrapheneBook desktop…")
	online, client := networkMode(client)
	if err := stage(ctx, dir, inputs, online); err != nil {
		return fmt.Errorf("stage Cuttlefish: %w", err)
	}
	if err := sandbox(ctx, dir, inputs[1:4], client, online); err != nil {
		return fmt.Errorf("run private session: %w", err)
	}
	return nil
}

// stage gives Cuttlefish writable copies for expansion and host substitution.
func stage(ctx context.Context, dir string, inputs []string, online bool) error {
	for _, path := range []string{"etc/fonts", "etc/pki/ca-trust/extracted", "etc/ssl/certs", "host", "images", "var", "home/browser"} {
		if err := os.MkdirAll(filepath.Join(dir, path), 0o700); err != nil {
			return fmt.Errorf("create %s: %w", path, err)
		}
	}
	uid, gid := os.Getuid(), os.Getgid()
	prefs := viewerPrefs
	if !online {
		prefs += offlinePrefs
	}
	for path, content := range map[string]string{
		"etc/passwd":           fmt.Sprintf("root:x:0:0:root:/root:/bin/sh\nandroid:x:%d:%d:Android:/home/android:/bin/bash\n", uid, gid),
		"etc/group":            fmt.Sprintf("root:x:0:\nandroid:x:%d:android\ncvdnetwork:x:%d:android\n", gid, gid),
		"etc/hosts":            "127.0.0.1 localhost\n::1 localhost\n",
		"etc/nsswitch.conf":    "passwd: files\ngroup: files\nhosts: files dns\n",
		"home/browser/user.js": prefs,
		"etc/resolv.conf":      "nameserver 10.77.0.3\n",
		"sandbox":              "",
	} {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0o600); err != nil {
			return fmt.Errorf("create session file %s: %w", path, err)
		}
	}
	if _, err := command(ctx, "tar", "-xzf", inputs[0], "-C", filepath.Join(dir, "host")); err != nil {
		return fmt.Errorf("extract host archive: %w", err)
	}
	if !online {
		if err := os.WriteFile(dir+"/host/usr/share/webrtc/assets/custom.css", viewerCSS, 0o600); err != nil {
			return fmt.Errorf("prepare offline viewer controls: %w", err)
		}
	}
	// Bazel runfiles can point to read-only artifacts. Only the copies may change.
	args := []string{"--dereference", "--no-preserve=mode", "--reflink=auto", "--sparse=always", "-t", filepath.Join(dir, "images"), "--"}
	if _, err := command(ctx, "cp", append(args, inputs[4:]...)...); err != nil {
		return fmt.Errorf("copy desktop images: %w", err)
	}
	return nil
}

// sandbox isolates Cuttlefish state, ADB and WebRTC from other devices.
// Only a graphical client needs the user's Wayland socket.
func sandbox(ctx context.Context, dir string, tools, client []string, online bool) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve launcher: %w", err)
	}
	args := []string{
		"bwrap", "--die-with-parent", "--new-session", "--unshare-user", "--unshare-pid",
		"--unshare-ipc", "--unshare-uts", "--hostname", "graphenebook", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/sbin", "/sbin",
		"--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--dev", "/dev", "--proc", "/proc", "--ro-bind", "/sys", "/sys", "--dev-bind", "/dev/kvm", "/dev/kvm",
		"--tmpfs", "/tmp", "--tmpfs", "/run", "--ro-bind", self, innerPath,
		"--ro-bind", dir + "/etc", "/etc", "--ro-bind-try", "/etc/fonts", "/etc/fonts",
		"--bind", dir + "/host", "/host", "--bind", dir + "/images", "/images",
		"--bind", dir + "/home", "/home/android", "--bind", dir + "/var", "/var/tmp",
		"--ro-bind", dir + "/sandbox", "/manager.sock", "--setenv", "CVD_IN_SANDBOX", "1",
		"--setenv", "PATH", "/opt/cuttlefish-common/bin:/host/bin:/usr/bin:/usr/sbin",
		"--setenv", "USER", "android", "--setenv", "LOGNAME", "android", "--setenv", "HOME", "/home/android",
		"--setenv", "LANG", "C.UTF-8", "--setenv", "ANDROID_HOST_OUT", "/host",
		"--setenv", "ANDROID_SOONG_HOST_OUT", "/host", "--setenv", "ANDROID_PRODUCT_OUT", "/images",
	}
	if online {
		args = append(args, "--uid", fmt.Sprint(os.Getuid()), "--gid", fmt.Sprint(os.Getgid()),
			"--dev-bind", "/dev/net/tun", "/dev/net/tun", "--setenv", "GRAPHENEBOOK_NETWORK", "1",
			"--ro-bind-try", "/etc/pki/ca-trust/extracted", "/etc/pki/ca-trust/extracted",
			"--ro-bind-try", "/etc/ssl/certs", "/etc/ssl/certs")
	} else {
		args = append(args, "--unshare-net")
	}
	for _, path := range tools {
		args = append(args, "--ro-bind", path, "/opt/cuttlefish-common/bin/"+filepath.Base(path))
	}
	if len(client) == 0 {
		client = []string{"adb", "shell"}
		if display := os.Getenv("WAYLAND_DISPLAY"); display != "" {
			if !filepath.IsAbs(display) {
				display = filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), display)
			}
			args = append(args, "--ro-bind", display, "/run/wayland-0", "--setenv", "WAYLAND_DISPLAY", "/run/wayland-0",
				"--setenv", "XDG_RUNTIME_DIR", "/home/android", "--setenv", "MOZ_ENABLE_WAYLAND", "1")
			client = []string{"firefox", "--no-remote", "--profile", "/home/android/browser", "http://localhost:8443/client.html?deviceId=graphenebook"}
		}
	}
	args = append(args, "--chdir", "/home/android", "--", innerPath)
	if online {
		if err := runNetwork(ctx, self, append(args, client...)); err != nil {
			return fmt.Errorf("networked session (use --offline to skip networking): %w", err)
		}
		return nil
	}
	if err := foreground(ctx, append(args, client...)); err != nil {
		return fmt.Errorf("start Bubblewrap: %w", err)
	}
	return nil
}
