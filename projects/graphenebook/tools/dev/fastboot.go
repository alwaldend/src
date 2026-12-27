package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// fastbootPath selects the PC session inside its private network namespace.
const fastbootPath = "/graphenebook-fastboot"

// runFastboot binds only host loopback. The child inherits the listener, not a host route.
func runFastboot(ctx context.Context, args []string, port uint16) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve launcher: %w", err)
	}
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: int(port)}
	listener, err := net.ListenTCP("tcp4", addr)
	if err != nil {
		return fmt.Errorf("listen for Fastboot on %s: %w", addr, err)
	}
	fd, err := listener.File()
	listener.Close()
	if err != nil {
		return fmt.Errorf("duplicate Fastboot listener: %w", err)
	}
	child := networkChild(ctx, self, fastbootPath, args)
	child.ExtraFiles = []*os.File{fd}
	err = child.Start()
	fd.Close()
	if err != nil {
		return fmt.Errorf("create Fastboot network namespace: %w", err)
	}
	if err := child.Wait(); err != nil {
		return fmt.Errorf("Fastboot session: %w", err)
	}
	return nil
}

// fastbootPC gives the EFI driver a single TAP without any external connectivity.
func fastbootPC(ctx context.Context, args []string) error {
	if err := checkNetworkChild(args, "qemu-system-x86_64"); err != nil {
		return fmt.Errorf("check Fastboot namespace: %w", err)
	}
	fd := os.NewFile(3, "fastboot")
	listener, err := net.FileListener(fd)
	fd.Close()
	if err != nil {
		return fmt.Errorf("inherit Fastboot listener: %w", err)
	}
	defer listener.Close()
	setup := exec.CommandContext(ctx, "ip", "-batch", "-")
	setup.Stdin = strings.NewReader("tuntap add dev gbfb mode tap\nlink set gbfb up\n")
	if out, err := setup.CombinedOutput(); err != nil {
		return fmt.Errorf("configure Fastboot TAP: %w: %s", err, out)
	}
	if err := bootFastboot(ctx, args, listener); err != nil {
		return fmt.Errorf("boot into Fastboot: %w", err)
	}
	return nil
}

// bootFastboot owns QEMU's serial input and mirrors the console throughout the session.
func bootFastboot(ctx context.Context, args []string, listener net.Listener) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	vm := exec.CommandContext(ctx, args[0], args[1:]...)
	vm.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	vm.Stderr = os.Stderr
	keys, err := vm.StdinPipe()
	if err != nil {
		return fmt.Errorf("open serial input: %w", err)
	}
	defer keys.Close()
	out, err := vm.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open serial output: %w", err)
	}
	if err := vm.Start(); err != nil {
		return fmt.Errorf("start QEMU: %w", err)
	}
	timer := time.AfterFunc(45*time.Second, func() {
		cancel(errors.New("timed out waiting for GBL Fastboot over TCP"))
	})
	serial := bufio.NewScanner(io.TeeReader(out, os.Stdout))
	peer, err := awaitFastboot(serial, keys)
	timer.Stop()
	if err != nil {
		cancel(err)
	} else {
		session, stop := context.WithCancel(ctx)
		go func() {
			if err := serveFastboot(session, listener, peer); err != nil {
				cancel(err)
			}
		}()
		fmt.Fprintf(os.Stderr, "Fastboot ready at tcp:%s\n", listener.Addr())
		for serial.Scan() {
			if strings.Contains(serial.Text(), "Leaving fastboot mode") {
				stop()
			}
		}
		stop()
		if err := serial.Err(); err != nil {
			cancel(fmt.Errorf("read QEMU serial output: %w", err))
		}
	}
	err = vm.Wait()
	if cause := context.Cause(ctx); cause != nil {
		return fmt.Errorf("PC session: %w", cause)
	}
	if err != nil {
		return fmt.Errorf("wait for QEMU: %w", err)
	}
	return nil
}

// awaitFastboot selects GBL once and confines the advertised peer to the private TAP.
func awaitFastboot(serial *bufio.Scanner, keys io.Writer) (string, error) {
	selected, started := false, false
	for serial.Scan() {
		line := strings.TrimSpace(serial.Text())
		switch {
		case !selected && strings.Contains(line, "Press 'f' to enter fastboot"):
			if _, err := io.WriteString(keys, "f"); err != nil {
				return "", fmt.Errorf("select Fastboot: %w", err)
			}
			selected = true
		case selected && strings.Contains(line, "Started Fastboot over TCP"):
			started = true
		case strings.Contains(line, "No transports found for GBL Fastboot"),
			strings.Contains(line, "Leaving fastboot mode"),
			strings.Contains(line, "Booting kernel @"):
			return "", errors.New("GBL did not start Fastboot over TCP")
		case started:
			ip, err := netip.ParseAddr(line)
			if err == nil && ip.Is6() && !ip.Is4In6() && ip.IsLinkLocalUnicast() && ip.Zone() == "" {
				return netip.AddrPortFrom(ip.WithZone("gbfb"), 5554).String(), nil
			}
		}
	}
	if err := serial.Err(); err != nil {
		return "", fmt.Errorf("read GBL serial output: %w", err)
	}
	return "", errors.New("QEMU exited before GBL announced Fastboot over TCP")
}

// serveFastboot accepts one client at a time, matching GBL's single transport.
func serveFastboot(ctx context.Context, listener net.Listener, peer string) error {
	// Leaving Fastboot must unblock Accept even if QEMU continues into Linux.
	context.AfterFunc(ctx, func() { listener.Close() })
	dialer := net.Dialer{Timeout: 5 * time.Second}
	for ctx.Err() == nil {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			return fmt.Errorf("accept Fastboot client: %w", err)
		}
		guest, err := dialer.DialContext(ctx, "tcp6", peer)
		if err != nil {
			client.Close()
			if ctx.Err() == nil {
				fmt.Fprintf(os.Stderr, "Connect to GBL at %s: %v\n", peer, err)
			}
			continue
		}
		relayFastboot(ctx, client, guest)
	}
	return nil
}

// relayFastboot closes both sockets when either endpoint disconnects or the VM stops.
func relayFastboot(ctx context.Context, client, guest net.Conn) {
	defer client.Close()
	defer guest.Close()
	done := make(chan struct{}, 2)
	copyStream := func(dst, src net.Conn) {
		_, _ = io.Copy(dst, src)
		done <- struct{}{}
	}
	go copyStream(guest, client)
	go copyStream(client, guest)
	select {
	case <-done:
	case <-ctx.Done():
	}
}
