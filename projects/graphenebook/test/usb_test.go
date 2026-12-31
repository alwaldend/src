package graphenebook_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// androidBoot selects MiniDroid's boot markers instead of the diagnostic reset.
var androidBoot = flag.Bool("android", false, "boot Android from the EFI ramdisk")

// desktopBoot exercises the larger Android framework and software display.
var desktopBoot = flag.Bool("desktop", false, "boot the ARM64 desktop")

// androidReady is emitted by Android init when the native services are ready.
const androidReady = "GRAPHENEBOOK_ANDROID_READY"

// desktopReady requires boot completion with Zygote and SurfaceFlinger running.
const desktopReady = "GRAPHENEBOOK_DESKTOP_READY"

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
		input, err := os.Open(flag.Arg(i + 2))
		if err != nil {
			t.Fatal(err)
		}
		want, got := sha256.New(), sha256.New()
		n, err := io.Copy(want, input)
		if err = errors.Join(err, input.Close()); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), flag.Arg(1), "-c", "mcopy", "-i", volume, "::/"+path, "-")
		cmd.Stdout = got
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
		if n == 0 || !bytes.Equal(got.Sum(nil), want.Sum(nil)) {
			t.Fatalf("USB payload %s differs from %s", path, flag.Arg(i+2))
		}
	}
	t.Run("EFI", func(t *testing.T) {
		bootUSB(t, disk, start*512)
	})
}

// bootUSB replaces only the board description in a scratch copy. EDK2 must
// find the fallback executable and the EFI stub must load both boot files.
func bootUSB(t *testing.T, disk *os.File, offset uint64) {
	t.Helper()
	timeout, memory, cpus := 3*time.Minute, "1536M", "2"
	var ready string
	if *desktopBoot {
		// The initrd and its unpacked partitions coexist during early boot.
		timeout, memory, cpus = 20*time.Minute, "10G", "4"
		ready = desktopReady
	} else if *androidBoot {
		ready = androidReady
	}
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	dir := t.TempDir()
	stick, dtb := filepath.Join(dir, "usb.img"), filepath.Join(dir, "virt.dtb")
	image, err := os.Create(stick)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(image, disk)
	if err = errors.Join(err, image.Close()); err != nil {
		t.Fatal(err)
	}
	const machine = "virt,gic-version=3,acpi=off"
	args := []string{
		"-nodefaults", "-accel", "tcg", "-cpu", "max", "-smp", cpus, "-m", memory,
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
	vm.Stderr = os.Stderr
	pipe, err := vm.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := vm.Start(); err != nil {
		t.Fatal(err)
	}
	// With -no-reboot the diagnostics exit on reset. Android stays running.
	var log strings.Builder
	scanner := bufio.NewScanner(pipe)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Fprintln(&log, line)
		if strings.Contains(line, "Kernel panic") || strings.Contains(line, "GrapheneBook Android boot failed:") ||
			strings.HasSuffix(line, androidReady) || strings.HasSuffix(line, desktopReady) {
			cancel()
			break
		}
	}
	if scanner.Err() != nil {
		cancel()
	}
	waitErr := vm.Wait()
	serial := log.String()
	if out := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); out != "" {
		if err := os.WriteFile(filepath.Join(out, "serial.log"), []byte(serial), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(serial, "Kernel panic") || (ready == "" && waitErr != nil) ||
		(ready != "" && !strings.HasSuffix(serial, ready+"\n")) {
		t.Fatalf("unexpected guest termination (QEMU exit %v)\n%s", waitErr, serial)
	}
	// QEMU's PL031 masks the lack of an OS-owned alarm on the UX3407NA.
	// The first alarm-capable software clock is rtc-test.1.
	if strings.Contains(serial, "rtc-test.1: registered as rtc") != (ready != "") ||
		(ready != "" && strings.Contains(serial, "rtc-pl031")) {
		t.Fatalf("unexpected RTC for Android boot=%t\n%s", ready != "", serial)
	}
	remaining := serial
	markers := []string{
		"Machine model: " + usbModel,
		"clk: Not disabling unused clocks", "genpd: Not disabling unused power domains",
	}
	if *desktopBoot {
		if !strings.Contains(serial, "regulator: Not disabling unused regulators") {
			t.Fatal("desktop boot can turn off the firmware panel supply")
		}
		markers = append(markers, "GrapheneBook starting Android from RAM", "init first stage started!",
			"__mount(source=tmpfs,target=/metadata,type=tmpfs)=0")
		for i, mount := range []string{"system", "vendor", "system_ext", "product", "odm", "system_dlkm", "vendor_dlkm", "odm_dlkm"} {
			markers = append(markers, fmt.Sprintf("__mount(source=/dev/block/loop%d,target=/%s,type=erofs)=0", i, mount))
		}
		markers = append(markers, "__mount(source=tmpfs,target=/data,type=tmpfs)=0",
			"Loading SELinux policy", "init second stage started!",
			"GRAPHENEBOOK_DESKTOP_ZYGOTE_STARTED", desktopReady)
	} else if *androidBoot {
		markers = append(markers, "GrapheneBook starting Android from RAM",
			"init first stage started!",
			"__mount(source=/dev/block/loop0,target=/system,type=ext4)=0",
			"__mount(source=/dev/block/loop1,target=/vendor,type=ext4)=0",
			"Loading SELinux policy", "init second stage started!",
			"Marking APEXd as ready", "started service 'servicemanager'",
			"VIRTUAL_DEVICE_BOOT_COMPLETED", "GUEST_BUILD_FINGERPRINT:", "/aosp_cf_arm64_minidroid/")
	} else {
		markers = append(markers, "Binder: ok", "Board: "+usbModel, "NVMe: nvme0n1",
			"GRAPHENEBOOK_READY", "Restarting in 20s", "reboot: Restarting system")
	}
	for _, marker := range markers {
		var found bool
		_, remaining, found = strings.Cut(remaining, marker)
		if !found {
			t.Fatalf("missing or out-of-order %q\n%s", marker, serial)
		}
	}
}
