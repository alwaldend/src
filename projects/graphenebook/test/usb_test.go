package graphenebook_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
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

// The fresh guest starts Settings' FallbackHome before Setup Wizard. Check
// the wizard's own surface, excluding the splash screen and other windows.
const (
	renderOK    = "GRAPHENEBOOK_RENDER_READY"
	setupDrawn  = "GRAPHENEBOOK_SETUP_DRAWN"
	lockPicker  = "GRAPHENEBOOK_LOCK_PICKER"
	homeReady   = "GRAPHENEBOOK_HOME_READY"
	setupFailed = "GRAPHENEBOOK_SETUP_FAILED"
	setupProbe  = `
drawn() {
    dumpsys window -a visible-apps |
        sed -n '/^  Window #.* u[0-9][0-9]* app[.]grapheneos[.]setupwizard\//,/^  Window #/p' |
        grep -q 'Surface: shown=true.*mDrawState=HAS_DRAWN'
}
healthy() {
    crashes=$(logcat -b crash -d) || return 1
    ! echo "$crashes" | grep -E 'swiftshader_jit|(Cmdline: |Process: )(com[.]android[.](systemui|launcher3|settings)|app[.]grapheneos[.]setupwizard)'
}
check_setup() {
    [ "$(getenforce)" = Enforcing ] || return 1
    [ -c /dev/dri/renderD128 ] && : <> /dev/dri/renderD128 || return 1
    echo ` + renderOK + `
    inputs=$(dumpsys input) || return 1
    echo "$inputs" | grep -q 'QEMU USB Keyboard' || return 1
    echo "$inputs" | grep -q 'QEMU USB Mouse' || return 1
    until drawn; do
        healthy || return 1
        sleep 3
    done
    sleep 5
    drawn && healthy
}
if check_setup; then
    echo ` + setupDrawn + `
else
    echo ` + setupFailed + `
fi
`
	// The tap coordinates use the pinned 800x600 EFI mode at 160 dpi.
	// Wait for focus and the slide animation before injecting the next tap.
	lockProbe = `
wait_focus() {
    for attempt in $(seq 1 30); do
        if dumpsys window | grep -q "mCurrentFocus=.*$1}"; then
            sleep 2
            dumpsys window | grep -q "mCurrentFocus=.*$1}"
            return
        fi
        healthy || return 1
        sleep 1
    done
    dumpsys window | grep mCurrentFocus
    return 1
}
check_lock_picker() {
    input tap 712 540 && wait_focus LocationActivity &&
    input tap 712 540 && wait_focus SetupChooseLockGeneric &&
    input keyevent BACK && wait_focus LocationActivity && healthy
}
finish_setup() {
    check_lock_picker || return 1
    echo ` + lockPicker + `
    input tap 712 540 && wait_focus SetupChooseLockGeneric || return 1
    # Not now, then Skip anyway in the confirmation dialog.
    input tap 487 245 && sleep 5 && input tap 609 351 || return 1
    wait_focus MigrationActivity && input tap 637 540 || return 1
    wait_focus FinishActivity && input tap 712 540 || return 1
    wait_focus QuickstepLauncher || return 1
    # SystemUI used to crash after the launcher took focus.
    sleep 20
    [ "$(settings get global device_provisioned)" = 1 ] &&
    [ "$(settings --user current get secure user_setup_complete)" = 1 ] &&
    wait_focus QuickstepLauncher && healthy
}
if finish_setup; then
    echo ` + homeReady + `
else
    echo ` + setupFailed + `
fi
`
)

// checkDesktopGraphics rejects the primary-card fallback seen in Android UI clients.
func checkDesktopGraphics(t *testing.T, serial string) {
	t.Helper()
	for line := range strings.SplitSeq(serial, "\n") {
		if strings.Contains(line, "avc:") && strings.Contains(line, "denied") &&
			strings.Contains(line, `name="card`) &&
			(strings.Contains(line, `comm="RenderThread"`) || strings.Contains(line, `comm="hwuiTask`)) {
			t.Fatalf("UI client denied access to the primary DRM card: %s", line)
		}
	}
}

// firmwareScreen asks QEMU for the pixels being scanned out by the EFI display.
// Android's own screencap can succeed while the panel still shows boot logs.
func firmwareScreen(monitor *os.File, dir string) error {
	path := filepath.Join(dir, "screen.ppm")
	reader := json.NewDecoder(monitor)
	writer := json.NewEncoder(monitor)
	var greeting map[string]any
	if err := reader.Decode(&greeting); err != nil {
		return fmt.Errorf("read QMP greeting: %w", err)
	}
	for _, command := range []map[string]any{
		{"execute": "qmp_capabilities"},
		{"execute": "screendump", "arguments": map[string]string{"filename": path}},
	} {
		if err := writer.Encode(command); err != nil {
			return fmt.Errorf("send QMP command: %w", err)
		}
		for {
			var reply map[string]any
			if err := reader.Decode(&reply); err != nil {
				return fmt.Errorf("read QMP reply: %w", err)
			}
			if reply["event"] != nil {
				continue
			}
			if reply["return"] == nil {
				return fmt.Errorf("QMP %v: %v", command["execute"], reply)
			}
			break
		}
	}
	return checkWelcomeScreen(path)
}

// checkWelcomeScreen distinguishes Setup Wizard's light background, dark text
// and blue Next button from the console, a blank frame or swapped channels.
func checkWelcomeScreen(path string) error {
	// The pinned QEMU supports raw PPM output without libpng.
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	frame := bytes.NewReader(data)
	var width, height int
	if _, err := fmt.Fscanf(frame, "P6\n%d %d\n255\n", &width, &height); err != nil {
		return fmt.Errorf("read QEMU screen dimensions: %w", err)
	}
	if width < 1 || height < 1 || width > 8192 || height > 8192 || frame.Len() != width*height*3 {
		return fmt.Errorf("invalid QEMU screen %dx%d with %d bytes", width, height, frame.Len())
	}
	pixels := data[len(data)-frame.Len():]
	screen := image.NewRGBA(image.Rect(0, 0, width, height))
	var light, dark, blue int
	for i := range width * height {
		r, g, b := pixels[3*i], pixels[3*i+1], pixels[3*i+2]
		copy(screen.Pix[4*i:], []byte{r, g, b, 255})
		switch {
		case r > 210 && g > 210 && b > 210:
			light++
		case r < 65 && g < 65 && b < 65:
			dark++
		case i/width > height/2 && i%width > width/2 && b > g && g > r && b-r > 40:
			blue++
		}
	}
	if out := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); out != "" {
		f, err := os.Create(filepath.Join(out, "firmware.png"))
		if err != nil {
			return err
		}
		if err := errors.Join(png.Encode(f, screen), f.Close()); err != nil {
			return fmt.Errorf("save firmware screen: %w", err)
		}
	}
	if light < width*height/2 || dark < 500 || dark > width*height/10 || blue < 500 {
		return fmt.Errorf("missing welcome screen on firmware display (%dx%d, light %d, dark %d, blue %d)", width, height, light, dark, blue)
	}
	return nil
}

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
		timeout, memory, cpus = 20*time.Minute, "10G", "8"
		ready = homeReady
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
	if *desktopBoot {
		args = append(args, "-device", "ramfb", "-L", filepath.Dir(flag.Arg(6)),
			"-device", "usb-kbd", "-device", "usb-mouse")
	}
	// Only the virtual board has a PL011. Put its console in the fixture DTB.
	// QEMU requires -kernel for -append, but the VM below boots from USB.
	dump := exec.CommandContext(ctx, flag.Arg(5), append(args, "-machine", machine+",dumpdtb="+dtb,
		"-kernel", flag.Arg(2), "-append", "console=ttyAMA0,115200")...)
	if out, err := dump.CombinedOutput(); err != nil {
		t.Fatalf("generate virtual device tree: %v\n%s", err, out)
	}
	// QEMU emits model before compatible. Change only the first string,
	// preserving its length so headless boots can identify the USB tree.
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
	var console io.WriteCloser
	var monitor *os.File
	if *desktopBoot {
		// Pass QMP on a private socket. Serial stdio belongs to the guest shell.
		pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
		if err != nil {
			t.Fatal(err)
		}
		monitor = os.NewFile(uintptr(pair[0]), "qmp")
		defer monitor.Close()
		vm.ExtraFiles = []*os.File{os.NewFile(uintptr(pair[1]), "qemu")}
		vm.Args = append(vm.Args, "-chardev", "socket,id=panel,fd=3", "-mon", "chardev=panel,mode=control")
		console, err = vm.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
	}
	pipe, err := vm.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	err = vm.Start()
	for _, f := range vm.ExtraFiles {
		f.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	// With -no-reboot the diagnostics exit on reset. Android stays running.
	var log strings.Builder
	scanner := bufio.NewScanner(pipe)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Fprintln(&log, line)
		if *desktopBoot && (strings.HasSuffix(line, desktopReady) || line == setupDrawn) {
			probe := setupProbe
			if line == setupDrawn {
				if err := firmwareScreen(monitor, dir); err != nil {
					t.Error(err)
					cancel()
					break
				}
				probe = lockProbe
			} else {
				probeTimeout := time.AfterFunc(4*time.Minute, cancel)
				defer probeTimeout.Stop()
			}
			if _, err := io.WriteString(console, strings.ReplaceAll(probe, "\n", "\r")); err != nil {
				t.Errorf("send setup probe: %v", err)
				cancel()
				break
			}
			continue
		}
		if strings.Contains(line, "Kernel panic") || strings.Contains(line, "GrapheneBook Android boot failed:") ||
			strings.HasSuffix(line, androidReady) || line == homeReady || line == setupFailed {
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
	if *desktopBoot {
		checkDesktopGraphics(t, serial)
		if strings.HasSuffix(serial, setupFailed+"\n") {
			t.Fatal("desktop setup check failed, see serial.log")
		}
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
	markers := []string{"Machine model: " + usbModel}
	if *desktopBoot {
		// The EFI console gets the early model banner before serial starts.
		// Check the device order used by fbcon and the Android composer.
		markers = []string{"fb0: vkmsdrmfb frame buffer device", "fb1: simpledrmdrmfb frame buffer device"}
	}
	markers = append(markers, "clk: Not disabling unused clocks", "genpd: Not disabling unused power domains")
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
			"GRAPHENEBOOK_DESKTOP_ZYGOTE_STARTED", desktopReady,
			"\n"+renderOK+"\n", "\n"+setupDrawn+"\n", "\n"+lockPicker+"\n")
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
