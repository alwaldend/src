package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// command executes a short-lived setup command, preserving the failing diagnostic.
func command(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w\n%s", name, err, out[max(0, len(out)-4096):])
	}
	return strings.TrimSpace(string(out)), nil
}

// provision completes device and user setup on the fresh, isolated desktop.
// GrapheneOS checks the per-user flag when its welcome activity starts.
func provision(shell func(...string) (string, error)) error {
	current, err := shell("am", "get-current-user")
	if err != nil {
		return fmt.Errorf("get desktop user: %w", err)
	}
	user := strings.TrimSpace(current)
	if id, err := strconv.ParseUint(user, 10, 32); err != nil || id == 0 {
		return fmt.Errorf("expected an interactive desktop user, got %q", user)
	}
	for _, args := range [][]string{
		{"settings", "put", "global", "device_provisioned", "1"},
		{"settings", "--user", user, "put", "secure", "user_setup_complete", "1"},
		{"am", "start", "-S", "--user", user, "-n", "app.grapheneos.setupwizard/.view.activity.WelcomeActivity"},
	} {
		if _, err := shell(args...); err != nil {
			return fmt.Errorf("prepare desktop user %s with %s: %w", user, args[0], err)
		}
	}
	return nil
}

// connectEthernet lets normal apps use the desktop Ethernet adapter.
// Cuttlefish's connectivity overlay restricts eth1. A fresh name selects
// Android's ordinary Ethernet capabilities and DHCP for this boot only.
func connectEthernet(ctx context.Context, shell func(...string) (string, error)) error {
	for _, args := range [][]string{
		{"eth1", "down"},
		{"eth1", "name", "eth2"},
		{"eth2", "up"},
	} {
		if _, err := shell(append([]string{"su", "0", "ip", "link", "set", "dev"}, args...)...); err != nil {
			return fmt.Errorf("configure guest Ethernet %v: %w", args, err)
		}
	}
	for {
		state, err := shell("dumpsys", "connectivity")
		if err != nil {
			return fmt.Errorf("check guest connectivity: %w", err)
		}
		for line := range strings.Lines(state) {
			if id, ok := strings.CutPrefix(strings.TrimSpace(line), "Active default network: "); ok {
				if _, err := strconv.Atoi(id); err == nil {
					return nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for default Android network: %w", ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

// waitHome waits for the wizard to relinquish focus before starting the client.
func waitHome(ctx context.Context, shell func(...string) (string, error)) error {
	for {
		windows, err := shell("dumpsys", "window")
		if err != nil {
			return fmt.Errorf("read focused window: %w", err)
		}
		for line := range strings.Lines(windows) {
			if strings.Contains(line, "mCurrentFocus=") && strings.Contains(line, "com.android.launcher3/") {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for desktop focus: %w", ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

// linkConfig restores links omitted by sandboxed assemble_cvd but required
// by the client. Wait for the kernel log because assembly removes old links
// after writing its configuration.
func linkConfig(root string) (bool, error) {
	homes, err := filepath.Glob(filepath.Join(root, "*/*/home"))
	if err != nil {
		return false, fmt.Errorf("find Cuttlefish assembly: %w", err)
	}
	if len(homes) == 0 {
		return false, nil
	}
	home := homes[0]
	if _, err := os.Stat(filepath.Join(home, "cuttlefish/instances/cvd-1/logs/kernel.log")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("check for kernel log: %w", err)
	}
	for name, target := range map[string]string{
		".cuttlefish_config.json": "cuttlefish/assembly/cuttlefish_config.json",
		"cuttlefish_assembly":     "cuttlefish/assembly",
		"cuttlefish_runtime":      "cuttlefish/instances/cvd-1",
	} {
		if err := os.Symlink(target, filepath.Join(home, name)); err != nil {
			return false, fmt.Errorf("link %s: %w", name, err)
		}
	}
	return true, nil
}

// boot waits for the Cuttlefish boot notification and targets only this VM's ADB.
func boot(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := command(ctx, "cvd", "create",
			"--host_substitutions=bin/cf_vhost_user_input", "--host_path=/host",
			"--product_path=/images", "--system_image_dir=/images", "--config=desktop",
			"--vm_manager=crosvm", "--cpus=4", "--memory_mb=6144",
			"--gpu_mode=gfxstream_guest_angle_host_lavapipe", "--guest_hwui_renderer=skiagl",
			"--enable_tap_devices="+strconv.FormatBool(os.Getenv("GRAPHENEBOOK_NETWORK") == "1"), "--enable_wifi=false", "--use_allocd=false",
			"--enable_modem_simulator=false", "--enable_host_bluetooth=false",
			"--enable_host_nfc=false", "--enable_host_uwb=false", "--enable_audio=false",
			"--use_sdcard=false", "--report_anonymous_usage_stats=n", "--vhost_user_vsock=true",
			"--start_webrtc=true", "--start_webrtc_sig_server=true", "--webrtc_sig_server_secure=false",
			"--webrtc_device_id=graphenebook", "--run_adb_connector=false")
		done <- err
	}()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			linked, err := linkConfig("/var/tmp/cvd")
			if err != nil {
				return fmt.Errorf("prepare Cuttlefish configuration: %w", err)
			}
			if linked {
				tick.Stop()
			}
		case err := <-done:
			if err != nil {
				return fmt.Errorf("boot GrapheneBook: %w", err)
			}
			return nil
		}
	}
}

// session runs inside the private namespaces. Exiting also tears down any
// device processes left by an interrupted launch or an unsuccessful stop.
func session(ctx context.Context, client []string) (err error) {
	if err := boot(ctx); err != nil {
		return fmt.Errorf("start session: %w", err)
	}
	defer func() {
		stop, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if _, failure := command(stop, "cvd", "stop"); failure != nil {
			err = errors.Join(err, fmt.Errorf("stop Cuttlefish: %w", failure))
		}
	}()
	setup, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	const serial = "127.0.0.1:6520"
	if _, err := command(setup, "adb", "connect", serial); err != nil {
		return fmt.Errorf("connect to guest: %w", err)
	}
	if _, err := command(setup, "adb", "-s", serial, "wait-for-device"); err != nil {
		return fmt.Errorf("wait for guest ADB: %w", err)
	}
	shell := func(args ...string) (string, error) {
		out, err := command(setup, "adb", append([]string{"-s", serial, "shell"}, args...)...)
		if err != nil {
			return "", fmt.Errorf("guest shell: %w", err)
		}
		return out, nil
	}
	if err := provision(shell); err != nil {
		return fmt.Errorf("provision guest: %w", err)
	}
	if os.Getenv("GRAPHENEBOOK_NETWORK") == "1" {
		if err := connectEthernet(setup, shell); err != nil {
			return fmt.Errorf("connect desktop: %w", err)
		}
	}
	if err := waitHome(setup, shell); err != nil {
		return fmt.Errorf("finish setup: %w", err)
	}
	fmt.Fprintln(os.Stderr, "GrapheneBook is ready. Close the client to discard the session.")
	if err := foreground(ctx, client); err != nil {
		return fmt.Errorf("run desktop client: %w", err)
	}
	return nil
}
