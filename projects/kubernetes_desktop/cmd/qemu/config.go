package main

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"

	"github.com/goccy/go-yaml"
)

// config describes the virtual hardware and connectivity of one disposable guest.
type config struct {
	// CPUs is the number of virtual processors.
	CPUs int `yaml:"cpus"`
	// MemoryMiB is guest RAM in mebibytes.
	MemoryMiB int `yaml:"memoryMiB"`
	// DiskGiB is the size of the expanded system drive in gibibytes.
	DiskGiB uint32 `yaml:"diskGiB"`
	// Acceleration selects software emulation or hardware virtualization.
	Acceleration string `yaml:"acceleration"`
	// GPU selects the VirtIO graphics device.
	GPU string `yaml:"gpu"`
	// Network configures the user-mode network.
	Network struct {
		// Isolated must be explicit so a missing field cannot open the network.
		Isolated *bool `yaml:"isolated"`
		// DHCPStart is the first IPv4 lease and the guest's API address.
		DHCPStart netip.Addr `yaml:"dhcpStart"`
		// TalosHostPort exposes the guest's Talos API on host loopback.
		TalosHostPort uint16 `yaml:"talosHostPort"`
		// KubeHostPort exposes the Kubernetes API on host loopback.
		KubeHostPort uint16 `yaml:"kubeHostPort"`
	} `yaml:"network"`
}

// parseConfig rejects unsupported profiles before creating guest files.
func parseConfig(data []byte) (config, error) {
	var cfg config
	if err := yaml.UnmarshalWithOptions(data, &cfg, yaml.Strict()); err != nil {
		return config{}, fmt.Errorf("decode QEMU settings: %w", err)
	}
	if cfg.CPUs <= 0 || cfg.MemoryMiB <= 0 || cfg.DiskGiB == 0 {
		return config{}, errors.New("cpus, memoryMiB and diskGiB must be positive")
	}
	if cfg.Acceleration != "tcg" && cfg.Acceleration != "kvm" {
		return config{}, errors.New("acceleration must be tcg or kvm")
	}
	if cfg.GPU != "virtio-vga" && cfg.GPU != "virtio-gpu-pci" {
		return config{}, errors.New("gpu must be virtio-vga or virtio-gpu-pci")
	}
	if cfg.Network.Isolated == nil || !cfg.Network.DHCPStart.Is4() {
		return config{}, errors.New("network requires isolated and an IPv4 dhcpStart")
	}
	n := cfg.Network
	if !*n.Isolated && (n.TalosHostPort == 0 || n.KubeHostPort == 0 || n.TalosHostPort == n.KubeHostPort) {
		return config{}, errors.New("connected guests need distinct, nonzero talosHostPort and kubeHostPort")
	}
	return cfg, nil
}

// args translates validated settings into QEMU options.
func (cfg config) args(bios string, apiPort uint16) []string {
	cpu := "max"
	if cfg.Acceleration == "kvm" {
		cpu = "host"
	}
	n := cfg.Network
	nic := "user,model=virtio-net-pci,dhcpstart=" + n.DHCPStart.String()
	if *n.Isolated {
		nic += ",restrict=on"
	} else {
		nic += fmt.Sprintf(",restrict=off,hostfwd=tcp:127.0.0.1:%d-%s:50000,hostfwd=tcp:127.0.0.1:%d-%s:%d",
			n.TalosHostPort, n.DHCPStart, n.KubeHostPort, n.DHCPStart, apiPort)
	}
	return []string{
		"-machine", "q35", "-accel", cfg.Acceleration, "-cpu", cpu,
		"-smp", strconv.Itoa(cfg.CPUs), "-m", strconv.Itoa(cfg.MemoryMiB),
		"-bios", bios, "-drive", "file=disk.raw,format=raw,if=none,id=system",
		// Declare the system disk first so the read-only seed follows it.
		"-device", "virtio-blk-pci,drive=system,bootindex=1",
		// Expose the FAT filesystem at offset zero, without an MBR.
		"-blockdev", "driver=vvfat,node-name=seed,dir=seed,label=CIDATA,read-only=on,floppy=on",
		"-device", "virtio-blk-pci,drive=seed",
		"-vga", "none", "-device", cfg.GPU,
		"-nic", nic,
		"-serial", "mon:stdio", "-no-reboot",
	}
}
