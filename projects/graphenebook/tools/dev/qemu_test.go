package main

import (
	"bytes"
	"slices"
	"testing"
)

// TestOEMLock exercises Cuttlefish's little-endian wire protocol on virtio console 10.
func TestOEMLock(t *testing.T) {
	requests := []byte{
		3, 0, 0, 0, 0, 0, 0, 0, // Read locked.
		1, 0, 0, 0, 1, 0, 0, 0, 1, // Request unlock permission from device.
		2, 0, 0, 0, 0, 0, 0, 0, // Read combined unlock permission.
	}
	var response bytes.Buffer
	if err := serveConsole(10, bytes.NewReader(requests), &response); err != nil {
		t.Fatal(err)
	}
	want := []byte{
		3, 0, 0, 128, 1, 0, 0, 0, 1,
		1, 0, 0, 128, 1, 0, 0, 0, 0,
		2, 0, 0, 128, 1, 0, 0, 0, 0,
	}
	if !bytes.Equal(response.Bytes(), want) {
		t.Fatalf("unexpected replies %x", response.Bytes())
	}
	for _, invalid := range [][]byte{{3}, {3, 0, 0, 0, 2, 0, 0, 0}, {4, 0, 0, 0, 0, 0, 0, 0}} {
		if err := serveConsole(10, bytes.NewReader(invalid), &response); err == nil {
			t.Errorf("accepted malformed request %x", invalid)
		}
	}
}

// TestSensorDiscovery checks that the Android HAL can enumerate a desktop without sensors.
func TestSensorDiscovery(t *testing.T) {
	request := []byte("\x00\x00\x00\x00\x0c\x00\x00\x00list-sensors")
	var response bytes.Buffer
	if err := serveConsole(18, bytes.NewReader(request), &response); err != nil {
		t.Fatal(err)
	}
	if want := "\x02\x00\x00\x80\x02\x00\x00\x000\n"; response.String() != want {
		t.Fatalf("unexpected sensor discovery reply %x", response.Bytes())
	}
}

// TestDevDispatch keeps the original Cuttlefish invocation and its client arguments intact.
func TestDevDispatch(t *testing.T) {
	root := devCommand()
	args := []string{"host.tar.gz", "cvd", "input", "allocator", "boot.img", "--", "--offline", "qemu"}
	cmd, rest, err := root.Find(args)
	if err != nil || cmd != root || !slices.Equal(rest, args) {
		t.Fatalf("Cuttlefish command changed: %q, %v", rest, err)
	}
	cmd, _, err = root.Find([]string{"qemu", "u-boot.rom"})
	if err != nil || cmd == root || cmd.Name() != "qemu" {
		t.Fatalf("QEMU command missing: %v", err)
	}
}

// TestQEMUArgs checks the two firmware-visible disks and the serial-only launch mode.
func TestQEMUArgs(t *testing.T) {
	inputs := []string{"boot,1.rom", "desktop image.img", "state,1.img", "lib/rutabaga.so", "05", "06"}
	for _, mode := range []struct {
		headless bool
		display  string
		wayland  string
		backend  string
	}{
		{false, ":1", "", "sdl"},
		{false, "", "wayland-0", "sdl"},
		{true, ":1", "wayland-0", "none"},
		{false, "", "", "none"},
	} {
		t.Setenv("DISPLAY", mode.display)
		t.Setenv("WAYLAND_DISPLAY", mode.wayland)
		args, err := qemuArgs(inputs, mode.headless)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"driver=file,filename=boot,,1.rom,node-name=uboot,read-only=on",
			"if=none,id=os,file=desktop image.img,format=raw,snapshot=on",
			"if=none,id=state,file=state,,1.img,format=raw,snapshot=on",
			"virtio-blk-pci-non-transitional,drive=os,addr=05,bootindex=1",
			"virtio-blk-pci-non-transitional,drive=state,addr=06",
			"virtio-gpu-rutabaga-pci,gfxstream-vulkan=on,x-gfxstream-composer=on,hostmem=256M,addr=02,xres=1280,yres=720",
		} {
			if !slices.Contains(args, want) {
				t.Errorf("missing %q in %q", want, args)
			}
		}
		for flag, want := range map[string]string{"-serial": "stdio", "-nic": "none", "-display": mode.backend} {
			if i := slices.Index(args, flag); i < 0 || i+1 >= len(args) || args[i+1] != want {
				t.Errorf("expected %s %s in %q", flag, want, args)
			}
		}
	}
	inputs[5] = "06,bootindex=2"
	if _, err := qemuArgs(inputs, false); err == nil {
		t.Fatal("accepted a PCI slot containing device options")
	}
}
