package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestFastbootPC checks the EFI network boot order and disposable disk.
func TestFastbootPC(t *testing.T) {
	disk := filepath.Join(t.TempDir(), "disk.img")
	if err := os.WriteFile(disk, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	args, err := pcArgs([]string{"code.fd", "vars.fd"}, disk, "", true, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"tap,id=gbfb,ifname=gbfb,script=no,downscript=no",
		"e1000e,netdev=gbfb,bootindex=3",
		"nvme,drive=os,serial=graphenebook,bootindex=2",
		"if=none,id=os,format=raw,snapshot=on,file=" + disk,
	} {
		if !slices.Contains(args, want) {
			t.Errorf("missing %q in %q", want, args)
		}
	}
	if slices.Contains(args, "-nic") {
		t.Fatal("Fastboot kept the default network interface")
	}
}

// TestFastbootFlags rejects unusable settings before starting the VM.
func TestFastbootFlags(t *testing.T) {
	for flag, want := range map[string]string{"--fastboot": "requires --disk or --usb", "--fastboot=65536": "out of range"} {
		cmd := devCommand()
		cmd.SetArgs([]string{"qemu-pc", "code", "vars", flag})
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: expected %q, got %v", flag, want, err)
		}
	}
}

// TestFastbootPrompt accepts only a link-local address announced by GBL after selection.
func TestFastbootPrompt(t *testing.T) {
	const prompt = "Press 'f' to enter fastboot now, 'p' to enter fastboot after load.\r\n"
	const started = "Started Fastboot over TCP\r\nIP address:\r\n\t"
	var keys strings.Builder
	serial := "fe80::2\n" + prompt + prompt + "Locate Fastboot Transport Protocols: NotFound.\n" + started + "fe80::1\r\n"
	addr, err := awaitFastboot(bufio.NewScanner(strings.NewReader(serial)), &keys)
	if err != nil || addr != "[fe80::1%gbfb]:5554" || keys.String() != "f" {
		t.Fatalf("got %q, %q, %v", addr, keys.String(), err)
	}
	for _, input := range []string{
		started + "fe80::1\n", prompt + "fe80::1\n", prompt + "No transports found for GBL Fastboot\n",
		prompt + started + "::1\n", prompt + started + "fe80::1%lo\n", prompt + started + "169.254.1.1\n",
	} {
		if _, err := awaitFastboot(bufio.NewScanner(strings.NewReader(input)), io.Discard); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

// TestFastbootRelay exchanges binary data in both directions and interrupts idle copies.
func TestFastbootRelay(t *testing.T) {
	client, host := net.Pipe()
	defer client.Close()
	guest, server := net.Pipe()
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		relayFastboot(ctx, host, guest)
		close(done)
	}()
	exchange := func(src, dst net.Conn, data string) {
		t.Helper()
		written := make(chan error, 1)
		go func() {
			_, err := io.WriteString(src, data)
			written <- err
		}()
		buf := make([]byte, len(data))
		if _, err := io.ReadFull(dst, buf); err != nil || string(buf) != data {
			t.Fatalf("received %q, %v", buf, err)
		}
		if err := <-written; err != nil {
			t.Fatal(err)
		}
	}
	exchange(client, server, "FB01")
	exchange(server, client, "FB01\x00\x00\x00\x00\x00\x00\x00\x06OKAYno")
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("relay still running after cancellation")
	}
}
