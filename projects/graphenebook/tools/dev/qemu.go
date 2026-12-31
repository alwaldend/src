package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

// qemuCommand boots the raw desktop and companion disks without Cuttlefish host services.
func qemuCommand() *cobra.Command {
	var headless bool
	cmd := &cobra.Command{
		Use:   "qemu FIRMWARE DISK PERSISTENT RUTABAGA OS_SLOT STATE_SLOT",
		Short: "Boot the GrapheneBook disks in QEMU with KVM",
		Args:  cobra.ExactArgs(6),
		RunE: func(cmd *cobra.Command, inputs []string) error {
			args, err := qemuArgs(inputs, headless)
			if err != nil {
				return fmt.Errorf("configure QEMU: %w", err)
			}
			if err := runQEMU(cmd.Context(), args, filepath.Dir(inputs[3])); err != nil {
				return fmt.Errorf("boot GrapheneBook: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&headless, "headless", false, "Use only the serial console")
	return cmd
}

// qemuBaseArgs shares the KVM resource limits, serial console and display policy.
func qemuBaseArgs(machine string, headless bool) []string {
	// GTK advertises its initial 640x480 window to the guest during boot.
	display := "sdl"
	if headless || os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		display = "none"
	}
	return []string{
		"qemu-system-x86_64", "-no-user-config", "-nodefaults", "-no-reboot",
		"-machine", machine, "-cpu", "host", "-smp", "4", "-m", "6144",
		"-serial", "stdio", "-monitor", "none", "-display", display,
	}
}

// qemuPath escapes literal commas in QEMU's comma-separated device options.
func qemuPath(path string) string {
	return strings.ReplaceAll(path, ",", ",,")
}

// qemuArgs places the two virtio disks at the PCI addresses in Android's bootconfig.
func qemuArgs(inputs []string, headless bool) ([]string, error) {
	for _, slot := range inputs[4:] {
		if _, err := strconv.ParseUint(slot, 16, 5); err != nil {
			return nil, fmt.Errorf("parse PCI slot %q: %w", slot, err)
		}
	}
	args := qemuBaseArgs("pc,accel=kvm,pflash0=uboot,pflash1=vars", headless)
	args = append(args,
		"-nic", "none",
		"-blockdev", "driver=file,filename="+qemuPath(inputs[0])+",node-name=uboot,read-only=on",
		"-blockdev", "driver=null-co,read-zeroes=on,size=2097152,node-name=vars",
		"-drive", "if=none,id=os,file="+qemuPath(inputs[1])+",format=raw,snapshot=on",
		"-drive", "if=none,id=state,file="+qemuPath(inputs[2])+",format=raw,snapshot=on",
		"-device", "virtio-blk-pci-non-transitional,drive=os,addr="+inputs[4]+",bootindex=1",
		"-device", "virtio-blk-pci-non-transitional,drive=state,addr="+inputs[5],
	)
	args = androidDevices(args, ",addr=02", ",addr=03")
	args = append(args,
		"-device", "virtio-keyboard-pci,disable-legacy=on",
		"-device", "virtio-tablet-pci,disable-legacy=on",
	)
	return args, nil
}

// androidDevices provides the same graphics and control channels on both machines.
func androidDevices(args []string, gpuAddr, serialAddr string) []string {
	args = append(args,
		"-device", "virtio-gpu-rutabaga-pci,gfxstream-vulkan=on,x-gfxstream-composer=on,hostmem=256M"+gpuAddr+",xres=1280,yres=720",
		"-device", "virtio-serial-pci-non-transitional,id=serial,max_ports=31"+serialAddr,
		"-device", "virtio-rng-pci-non-transitional",
	)
	// U-Boot probes all 31 ports. Keep the Linux hvc numbers stable.
	for i := range 31 {
		id := "hvc" + strconv.Itoa(i)
		backend := "null"
		for index, port := range consolePorts {
			if i == port {
				backend = "socket,fd=" + strconv.Itoa(3+index)
			}
		}
		args = append(args, "-chardev", backend+",id="+id, "-device", "virtconsole,bus=serial.0,chardev="+id)
	}
	return args
}

// consolePorts is the order of the inherited sockets for OEM lock and sensor discovery.
var consolePorts = [...]int{10, 18}

// runQEMU keeps both control channels private to this process and its guest.
func runQEMU(ctx context.Context, args []string, graphicsDir string) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	// Use the pinned decoder only for QEMU and select Mesa's software Vulkan driver.
	cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+graphicsDir, "VK_LOADER_DRIVERS_SELECT=*lvp*")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Close our copies once QEMU inherits them, including on partial startup.
	closeGuests := func() {
		for _, guest := range cmd.ExtraFiles {
			guest.Close()
		}
		cmd.ExtraFiles = nil
	}
	defer closeGuests()
	var hosts [len(consolePorts)]*os.File
	for i := range consolePorts {
		pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
		if err != nil {
			return fmt.Errorf("create hvc%d socket: %w", consolePorts[i], err)
		}
		hosts[i] = os.NewFile(uintptr(pair[0]), "host")
		defer hosts[i].Close()
		cmd.ExtraFiles = append(cmd.ExtraFiles, os.NewFile(uintptr(pair[1]), "guest"))
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", args[0], err)
	}
	closeGuests()
	done := make(chan struct{}, len(hosts))
	for i, host := range hosts {
		go func(port int, socket *os.File) {
			if err := serveConsole(port, socket, socket); err != nil {
				cancel(fmt.Errorf("serve hvc%d: %w", port, err))
			}
			done <- struct{}{}
		}(consolePorts[i], host)
	}
	err := cmd.Wait()
	for range hosts {
		<-done
	}
	if cause := context.Cause(ctx); cause == context.Canceled {
		return nil
	} else if cause != nil {
		return fmt.Errorf("stop QEMU: %w", cause)
	}
	if err != nil {
		return fmt.Errorf("wait for QEMU: %w", err)
	}
	return nil
}

// serveConsole handles Cuttlefish RawMessage frames with bounded payloads.
// The dev guest stays locked and has no physical sensors.
func serveConsole(port int, in io.Reader, out io.Writer) error {
	for {
		var header [8]byte
		if _, err := io.ReadFull(in, header[:]); err == io.EOF {
			return nil
		} else if err != nil {
			return fmt.Errorf("read request: %w", err)
		}
		command := binary.LittleEndian.Uint32(header[:4])
		size := binary.LittleEndian.Uint32(header[4:])
		var data [64]byte
		if size > uint32(len(data)) {
			return fmt.Errorf("invalid payload size %d", size)
		}
		if _, err := io.ReadFull(in, data[:size]); err != nil {
			return fmt.Errorf("read payload: %w", err)
		}
		var reply [10]byte
		switch port {
		case 10:
			// OemLockField. Writes return the unchanged value.
			if command > 3 || size > 1 {
				return fmt.Errorf("invalid OEM lock field %d or length %d", command, size)
			}
			if command == 3 { // LOCKED
				reply[8] = 1
			}
			size = 1
		case 18:
			if string(data[:size]) != "list-sensors" {
				continue
			}
			command = 2 // kUpdateHal
			size = 2
			copy(reply[8:], "0\n")
		default:
			return fmt.Errorf("unknown control port %d", port)
		}
		binary.LittleEndian.PutUint32(reply[:4], command|1<<31)
		binary.LittleEndian.PutUint32(reply[4:8], size)
		if _, err := out.Write(reply[:8+size]); err != nil {
			return fmt.Errorf("respond to command %d: %w", command, err)
		}
	}
}
