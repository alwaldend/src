package graphenebook_test

import (
	"bytes"
	"encoding/binary"
	"flag"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestPersistentDisk checks the firmware inputs from the published GPT, including both AVB chains.
func TestPersistentDisk(t *testing.T) {
	disk, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		t.Fatal(err)
	}
	if len(disk) < 20480 || string(disk[512:520]) != "EFI PART" {
		t.Fatal("missing primary GPT")
	}
	dir := t.TempDir()
	le := binary.LittleEndian
	next := uint64(20480)
	for i, name := range []string{"uboot_env", "vbmeta", "frp", "bootconfig"} {
		entry := disk[1024+128*i:][:128]
		start, end := le.Uint64(entry[32:])*512, (le.Uint64(entry[40:])+1)*512
		label := bytes.ReplaceAll(entry[56:], []byte{0}, nil)
		if string(label) != name || start != next || end <= start || end > uint64(len(disk)) {
			t.Fatalf("invalid partition %d: %q [%d,%d)", i, label, start, end)
		}
		next = end
		data := disk[start:end]
		switch name {
		case "uboot_env":
			if len(data) < 4096 || crc32.ChecksumIEEE(data[4:4096]) != le.Uint32(data) ||
				!bytes.Contains(data[:4096], []byte("efi/boot/bootx64.efi")) || !bytes.Contains(data[:4096], []byte{0, 0}) {
				t.Fatal("invalid U-Boot environment")
			}
		case "frp":
			if !bytes.Equal(data, make([]byte, 1<<20)) {
				t.Fatal("expected 1 MiB blank FRP partition")
			}
		case "bootconfig":
			for _, line := range []string{
				"androidboot.boot_devices=pci0000:00/0000:00:05.0,pci0000:00/0000:00:06.0",
				"androidboot.fstab_suffix=cf.f2fs.hctr2",
				"androidboot.vsock_lights_port=6900",
				"androidboot.openthread_node_id=1",
				"androidboot.hardware.egl=angle",
				"androidboot.hardware.vulkan=ranchu",
				"androidboot.hardware.gltransport=virtio-gpu-asg",
				"androidboot.hardware.guest_hwui_renderer=skiagl",
				"androidboot.vendor.apex.com.google.emulated.camera.provider.hal=com.google.emulated.camera.provider.hal",
			} {
				if !bytes.Contains(data, []byte(line+"\n")) {
					t.Errorf("missing setting %q", line)
				}
			}
		}
		if err := os.WriteFile(filepath.Join(dir, name+".img"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	openssl, err := filepath.Abs(flag.Arg(2))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(openssl)+":"+os.Getenv("PATH"))
	cmd := exec.CommandContext(t.Context(), flag.Arg(1), "verify_image",
		"--image", filepath.Join(dir, "vbmeta.img"), "--key", flag.Arg(3), "--follow_chain_partitions",
		"--expected_chain_partition", "uboot_env:1:"+flag.Arg(4),
		"--expected_chain_partition", "bootconfig:2:"+flag.Arg(4))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("verify companion disk: %v\n%s", err, out)
	}
}
