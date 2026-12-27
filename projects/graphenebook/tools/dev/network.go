package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// networkPath selects setup in a fresh user and network namespace before Bubblewrap.
const networkPath = "/graphenebook-network"

// networkMode consumes only a leading launcher option, preserving client flags.
func networkMode(args []string) (bool, []string) {
	if len(args) > 0 && args[0] == "--offline" {
		return false, args[1:]
	}
	return true, args
}

// resolver finds the first host IPv4 resolver, including loopback stubs that
// pasta would otherwise omit from its DNS forwarding configuration.
func resolver(config []byte) (string, error) {
	for line := range strings.Lines(string(config)) {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "nameserver" {
			if address, err := netip.ParseAddr(fields[1]); err == nil && address.Is4() {
				return address.String(), nil
			}
		}
	}
	return "", errors.New("no IPv4 nameserver in /etc/resolv.conf")
}

// networkChild runs a launcher entry point with its own network and a single mapped user.
func networkChild(ctx context.Context, self, entry string, args []string) *exec.Cmd {
	child := exec.CommandContext(ctx, self, args...)
	child.Args[0] = entry
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	child.SysProcAttr = &syscall.SysProcAttr{
		Pdeathsig:   syscall.SIGKILL,
		Cloneflags:  syscall.CLONE_NEWUSER | syscall.CLONE_NEWNET,
		UidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getuid(), Size: 1}},
		GidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getgid(), Size: 1}},
	}
	return child
}

// runNetwork keeps both pasta processes outside the private network. Each
// endpoint gets its own address and MAC. No ports are forwarded on either side.
func runNetwork(ctx context.Context, self string, args []string) error {
	config, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return fmt.Errorf("read host DNS configuration: %w", err)
	}
	dns, err := resolver(config)
	if err != nil {
		return fmt.Errorf("resolve host DNS: %w", err)
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	child := networkChild(ctx, self, networkPath, args)
	if err := child.Start(); err != nil {
		return fmt.Errorf("create network namespace: %w", err)
	}
	var helpers sync.WaitGroup
	for _, opts := range [][]string{
		{"-I", "viewer", "--config-net", "-a", "10.77.0.15/24", "-g", "10.77.0.2", "--dns-forward", "10.77.0.3"},
		{"-I", "android", "-a", "10.78.0.15/24", "-g", "10.78.0.2", "--dns-forward", "10.78.0.3", "--dhcp-dns", "-D", "10.78.0.3"},
	} {
		helpers.Go(func() {
			flags := []string{"-f", "-q", "-4", "--no-netns-quit", "-m", "1500", "--dns-host", dns, "--no-map-gw", "-t", "none", "-u", "none", "-T", "none", "-U", "none"}
			flags = append(flags, opts...)
			cmd := exec.CommandContext(ctx, "pasta", append(flags, strconv.Itoa(child.Process.Pid))...)
			// pasta closes regular file descriptors. Pipe diagnostics even for a
			// redirected launch so failures still reach the caller.
			cmd.Stderr = io.MultiWriter(os.Stderr)
			cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
			if err := cmd.Run(); err != nil {
				cancel(fmt.Errorf("pasta %s: %w", opts[1], err))
			} else {
				cancel(fmt.Errorf("pasta %s stopped unexpectedly", opts[1]))
			}
		})
	}
	err = child.Wait()
	cause := context.Cause(ctx)
	cancel(nil)
	helpers.Wait()
	if cause != nil {
		return fmt.Errorf("network helper: %w", cause)
	}
	if err != nil {
		return fmt.Errorf("network namespace: %w", err)
	}
	return nil
}

// checkNetworkChild guards private interface setup against ordinary host invocation.
func checkNetworkChild(args []string, program string) error {
	mapping, err := os.ReadFile("/proc/self/uid_map")
	if err != nil {
		return fmt.Errorf("read network namespace user mapping: %w", err)
	}
	ids := strings.Fields(string(mapping))
	if len(ids) != 3 || ids[0] != "0" || ids[1] == "0" || ids[2] != "1" || len(args) == 0 || args[0] != program {
		return errors.New("expected a private, single-user network namespace")
	}
	return nil
}

// prepareNetwork runs as namespace root mapped to one unprivileged host user.
// Create the two single-queue TAPs crosvm expects and bridge Ethernet to pasta.
// Bubblewrap then runs the entire session as the original unprivileged UID.
func prepareNetwork(ctx context.Context, args []string) error {
	if err := checkNetworkChild(args, "bwrap"); err != nil {
		return fmt.Errorf("check Cuttlefish namespace: %w", err)
	}
	setup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, name := range []string{"viewer", "android"} {
		for {
			if _, err := net.InterfaceByName(name); err == nil {
				break
			}
			select {
			case <-setup.Done():
				return fmt.Errorf("wait for pasta interface %s: %w", name, setup.Err())
			case <-time.After(50 * time.Millisecond):
			}
		}
	}
	const links = `link set lo up
tuntap add dev cvd-mtap-01 mode tap vnet_hdr user 0
tuntap add dev cvd-etap-01 mode tap vnet_hdr user 0
link add dev cvd-ebr type bridge
link set dev android master cvd-ebr up
link set dev cvd-etap-01 master cvd-ebr up
link set dev cvd-mtap-01 up
link set dev cvd-ebr up
`
	cmd := exec.CommandContext(setup, "ip", "-batch", "-")
	cmd.Stdin = strings.NewReader(links)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("configure Cuttlefish interfaces: %w: %s", err, out)
	}
	if err := foreground(ctx, args); err != nil {
		return fmt.Errorf("start networked Bubblewrap: %w", err)
	}
	return nil
}
