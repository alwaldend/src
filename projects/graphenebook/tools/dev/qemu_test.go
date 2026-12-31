package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	cmd, _, err = root.Find([]string{"qemu-pc", "code.fd", "vars.fd"})
	if err != nil || cmd == root || cmd.Name() != "qemu-pc" {
		t.Fatalf("PC command missing: %v", err)
	}
	cmd, _, err = root.Find([]string{"qemu-pc-android", "code.fd", "vars.fd", "pc.img", "rutabaga.so"})
	if err != nil || cmd == root || cmd.Name() != "qemu-pc-android" {
		t.Fatalf("Android PC command missing: %v", err)
	}
}

// TestPCAndroid checks the single NVMe disk and the devices Android needs at startup.
func TestPCAndroid(t *testing.T) {
	t.Setenv("DISPLAY", ":1")
	args := pcAndroidArgs([]string{"code.fd", "vars.fd", "pc,1.img", "lib/rutabaga.so"}, true)
	for _, want := range []string{
		"q35,accel=kvm", "if=pflash,unit=0,format=raw,readonly=on,file=code.fd",
		"if=pflash,unit=1,format=raw,snapshot=on,file=vars.fd",
		"if=none,id=os,format=raw,snapshot=on,file=pc,,1.img",
		"nvme,drive=os,serial=graphenebook,bootindex=2",
		"usb-kbd,bus=xhci.0", "usb-tablet,bus=xhci.0", "user,model=e1000e,restrict=on",
		"virtio-serial-pci-non-transitional,id=serial,max_ports=31",
		"socket,fd=3,id=hvc10", "socket,fd=4,id=hvc18", "virtio-rng-pci-non-transitional",
	} {
		if !slices.Contains(args, want) {
			t.Errorf("missing %q", want)
		}
	}
	devices := strings.Join(args, " ")
	if strings.Count(devices, "if=none,") != 1 || strings.Contains(devices, "VGA") ||
		!strings.Contains(devices, "virtio-gpu-rutabaga-pci,") || !strings.Contains(devices, "-display none") ||
		strings.Count(devices, "virtconsole,bus=serial.0,") != 31 {
		t.Errorf("unexpected Android PC devices: %s", devices)
	}
}

// TestPCBoot checks that the default PC can start the firmware shell without boot media.
func TestPCBoot(t *testing.T) {
	t.Setenv("DISPLAY", ":1")
	args, err := pcArgs([]string{"code.fd", "vars.fd"}, "", "", true, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"q35,accel=kvm", "VGA", "qemu-xhci,id=xhci", "usb-kbd,bus=xhci.0", "usb-tablet,bus=xhci.0",
		"user,model=e1000e,restrict=on",
		"if=pflash,unit=0,format=raw,readonly=on,file=code.fd",
		"if=pflash,unit=1,format=raw,snapshot=on,file=vars.fd",
		"if=none,id=os,format=raw,snapshot=on,file.driver=null-co,file.read-zeroes=on,file.size=64G",
		"nvme,drive=os,serial=graphenebook,bootindex=2",
	} {
		if !slices.Contains(args, want) {
			t.Errorf("missing %q in %q", want, args)
		}
	}
	if i := slices.Index(args, "-display"); i < 0 || i+1 >= len(args) || args[i+1] != "none" {
		t.Fatalf("headless PC requested a display: %q", args)
	}
	for _, arg := range args {
		if strings.Contains(arg, "virtio") || strings.Contains(arg, "hvc") || strings.Contains(arg, "usb-storage") {
			t.Errorf("unexpected default device %q", arg)
		}
	}
}

// TestPCMedia exercises disk-only boot, USB priority and host device rejection.
func TestPCMedia(t *testing.T) {
	dir := t.TempDir()
	disk := filepath.Join(dir, "test, disk.img")
	usb := filepath.Join(dir, "usb.img")
	for _, name := range []string{disk, usb} {
		if err := os.WriteFile(name, make([]byte, 512), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	inputs := []string{"code.fd", "vars.fd"}
	for _, media := range []string{"", usb} {
		args, err := pcArgs(inputs, disk, media, true, false)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(args, "if=none,id=os,format=raw,snapshot=on,file="+filepath.Join(dir, "test,, disk.img")) {
			t.Errorf("missing disposable disk in %q", args)
		}
		line := strings.Join(args, " ")
		if strings.Contains(line, "usb-storage") != (media != "") {
			t.Errorf("wrong boot media for %q: %q", media, args)
		}
		if media != "" && (!slices.Contains(args, "if=none,id=usb,format=raw,readonly=on,file="+usb) ||
			!slices.Contains(args, "usb-storage,bus=xhci.0,drive=usb,bootindex=1")) {
			t.Error("USB image must be read only and boot first")
		}
	}
	args, err := pcArgs(inputs, "", usb, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(args, "if=none,id=usb,format=raw,readonly=on,file="+usb) || !strings.Contains(strings.Join(args, " "), "file.driver=null-co") {
		t.Error("USB-only boot must keep the blank NVMe drive")
	}
	for _, invalid := range []string{dir, "/dev/null", "relative.img", filepath.Join(dir, "missing.img")} {
		if _, err := pcArgs(inputs, invalid, "", true, false); err == nil {
			t.Errorf("accepted invalid disk %q", invalid)
		}
		if _, err := pcArgs(inputs, "", invalid, true, false); err == nil {
			t.Errorf("accepted invalid USB image %q", invalid)
		}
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
