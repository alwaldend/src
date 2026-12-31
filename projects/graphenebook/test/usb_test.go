package graphenebook_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestUSB inspects the GPT and reads each payload through the finished FAT32 filesystem.
func TestUSB(t *testing.T) {
	if flag.NArg() != 7 {
		t.Fatal("expected disk, mtools, Image, DTB, initramfs, QEMU and EDK2")
	}
	disk, err := os.Open(flag.Arg(0))
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()
	header := make([]byte, 1024+128*128)
	if _, err := disk.ReadAt(header, 0); err != nil {
		t.Fatal(err)
	}
	if string(header[512:520]) != "EFI PART" || header[450] != 0xee {
		t.Fatal("missing GPT or protective MBR")
	}
	esp := []byte{0x28, 0x73, 0x2a, 0xc1, 0x1f, 0xf8, 0xd2, 0x11, 0xba, 0x4b, 0x00, 0xa0, 0xc9, 0x3e, 0xc9, 0x3b}
	entries := header[1024:]
	if !bytes.HasPrefix(entries, esp) || len(bytes.Trim(entries[128:], "\x00")) != 0 {
		t.Fatal("expected a single EFI System Partition")
	}
	start := binary.LittleEndian.Uint64(entries[32:])
	end := binary.LittleEndian.Uint64(entries[40:])
	boot := make([]byte, 512)
	if _, err := disk.ReadAt(boot, int64(start)*512); err != nil {
		t.Fatal(err)
	}
	if string(boot[82:90]) != "FAT32   " || uint64(binary.LittleEndian.Uint32(boot[28:])) != start ||
		uint64(binary.LittleEndian.Uint32(boot[32:])) != end-start+1 {
		t.Fatal("FAT32 geometry does not match the GPT")
	}
	volume := fmt.Sprintf("%s@@%d", flag.Arg(0), start*512)
	for i, path := range []string{"EFI/BOOT/BOOTAA64.EFI", "zenbook.dtb", "initrd.cpio"} {
		want, err := os.ReadFile(flag.Arg(i + 2))
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), flag.Arg(1), "-c", "mcopy", "-i", volume, "::/"+path, "-")
		cmd.Stderr = os.Stderr
		got, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		if len(want) == 0 || !bytes.Equal(got, want) {
			t.Fatalf("USB payload %s differs from %s", path, flag.Arg(i+2))
		}
	}
	t.Run("EFI", func(t *testing.T) {
		bootUSB(t, start*512)
	})
}

// bootUSB replaces only the board description in a scratch copy. EDK2 must
// find the fallback executable and the EFI stub must load both boot files.
func bootUSB(t *testing.T, offset uint64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	dir := t.TempDir()
	stick, dtb := filepath.Join(dir, "usb.img"), filepath.Join(dir, "virt.dtb")
	image, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stick, image, 0o600); err != nil {
		t.Fatal(err)
	}
	const machine = "virt,gic-version=3,acpi=off"
	args := []string{
		"-nodefaults", "-accel", "tcg", "-cpu", "max", "-smp", "2", "-m", "1536M",
		"-display", "none", "-serial", "stdio", "-monitor", "none", "-net", "none",
		"-bios", flag.Arg(6), "-no-reboot", "-device", "qemu-xhci",
		"-drive", "if=none,id=stick,format=raw,readonly=on,file=" + stick,
		"-device", "usb-storage,drive=stick,bootindex=1",
		"-blockdev", "driver=null-co,size=134217728,node-name=ssd",
		"-device", "nvme,drive=ssd,serial=diagnostic",
	}
	dump := exec.CommandContext(ctx, flag.Arg(5), append(args, "-machine", machine+",dumpdtb="+dtb)...)
	if out, err := dump.CombinedOutput(); err != nil {
		t.Fatalf("generate virtual device tree: %v\n%s", err, out)
	}
	// QEMU emits model before compatible. Change only the first string,
	// preserving its length so the firmware's own tree cannot pass this test.
	tree, err := os.ReadFile(dtb)
	if err != nil {
		t.Fatal(err)
	}
	const usbModel = "USB boot fixture"
	model := []byte("linux,dummy-virt\x00")
	marker := []byte(usbModel + "\x00")
	if len(model) != len(marker) || !bytes.Contains(tree, model) {
		t.Fatal("unexpected QEMU device tree model")
	}
	if err := os.WriteFile(dtb, bytes.Replace(tree, model, marker, 1), 0o600); err != nil {
		t.Fatal(err)
	}
	volume := fmt.Sprintf("%s@@%d", stick, offset)
	replace := exec.CommandContext(ctx, flag.Arg(1), "-c", "mcopy", "-o", "-i", volume, dtb, "::/zenbook.dtb")
	if out, err := replace.CombinedOutput(); err != nil {
		t.Fatalf("install virtual device tree: %v\n%s", err, out)
	}
	vm := exec.CommandContext(ctx, flag.Arg(5), append(args, "-machine", machine)...)
	// With -no-reboot, QEMU exits when the guest requests a reset.
	vm.Stderr = os.Stderr
	serial, waitErr := vm.Output()
	if out := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); out != "" {
		if err := os.WriteFile(filepath.Join(out, "serial.log"), serial, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if waitErr != nil || bytes.Contains(serial, []byte("Kernel panic")) {
		t.Fatalf("expected a clean guest restart (QEMU exit %v)\n%s", waitErr, serial)
	}
	remaining := string(serial)
	for _, marker := range []string{
		"clk: Not disabling unused clocks", "genpd: Not disabling unused power domains",
		"Binder: ok", "Board: " + usbModel, "NVMe: nvme0n1", "GRAPHENEBOOK_READY",
		"Restarting in 20s", "reboot: Restarting system",
	} {
		var found bool
		_, remaining, found = strings.Cut(remaining, marker)
		if !found {
			t.Fatalf("missing or out-of-order %q\n%s", marker, serial)
		}
	}
}
