package graphenebook_test

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDisk checks the Cuttlefish EFI partition order and the actual desktop payloads.
func TestDisk(t *testing.T) {
	disk, err := os.Open(flag.Arg(0))
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()
	files := make(map[string]string)
	var settings string
	for _, path := range flag.Args()[1:] {
		if filepath.Ext(path) == ".bootconfig" {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			settings = strings.Join(strings.Fields(string(data)), " ")
		}
		files[filepath.Base(path)] = path
	}
	read := func(offset, size int64) []byte {
		t.Helper()
		data := make([]byte, size)
		if _, err := disk.ReadAt(data, offset); err != nil {
			t.Fatalf("read %d bytes at %d: %v", size, offset, err)
		}
		return data
	}
	names := []string{
		"android_esp", "misc", "boot_a", "boot_b", "init_boot_a", "init_boot_b",
		"vendor_boot_a", "vendor_boot_b", "vbmeta_a", "vbmeta_b",
		"vbmeta_system_a", "vbmeta_system_b", "vbmeta_vendor_dlkm_a", "vbmeta_vendor_dlkm_b",
		"vbmeta_system_dlkm_a", "vbmeta_system_dlkm_b", "super", "userdata", "metadata",
	}
	entries := read(1024, 128*128)
	next := int64(20 * 1024)
	for i, name := range names {
		entry := entries[i*128 : (i+1)*128]
		label := string(bytes.ReplaceAll(entry[56:], []byte{0}, nil))
		start := int64(binary.LittleEndian.Uint64(entry[32:])) * 512
		nextByte := (int64(binary.LittleEndian.Uint64(entry[40:])) + 1) * 512
		if label != name || start != next || nextByte <= start {
			t.Fatalf("partition %d is %q at [%d,%d), want %q at %d", i+1, label, start, nextByte, name, next)
		}
		size := nextByte - start
		next = nextByte
		switch name {
		case "super", "userdata":
			// Check the Android logical partition geometry and F2FS superblock.
			offset, magic := int64(4096), uint32(0x616c4467)
			if name == "userdata" {
				offset, magic = 1024, 0xf2f52010
			}
			if size != 8<<30 || binary.LittleEndian.Uint32(read(start+offset, 4)) != magic {
				t.Errorf("expected expanded 8 GiB %s", name)
			}
		case "misc", "metadata":
			want := int64(1 << 20)
			if name == "metadata" {
				want = 64 << 20
			}
			if size != want || !bytes.Equal(read(start, want), make([]byte, want)) {
				t.Errorf("%s must contain %d zero bytes", name, want)
			}
		default:
			base := strings.TrimSuffix(strings.TrimSuffix(name, "_a"), "_b")
			if base == "boot" && settings != "" {
				base = name
				// Decode the on-disk UUID independently of the builder's GUID generator.
				id := entry[16:32]
				uuid := fmt.Sprintf("%02x%02x%02x%02x-%02x%02x-%02x%02x-%x-%x",
					id[3], id[2], id[1], id[0], id[5], id[4], id[7], id[6], id[8:10], id[10:])
				cmdline := read(start+44, 1536)
				want := "console=ttyS0,115200 earlycon=uart8250,io,0x3f8 androidboot.boot_part_uuid=" + uuid + " " + settings
				if cmdline[len(cmdline)-1] != 0 || string(bytes.TrimRight(cmdline, "\x00")) != want {
					t.Errorf("%s must select its own GPT UUID and the shared desktop settings", name)
				}
			}
			want, err := os.ReadFile(files[base+".img"])
			if err != nil {
				t.Fatal(err)
			}
			if size != int64(len(want)) || !bytes.Equal(read(start, size), want) {
				t.Errorf("%s differs from %s.img", name, base)
			}
		}
	}
	if !bytes.Equal(entries[128*len(names):], make([]byte, len(entries)-128*len(names))) {
		t.Fatal("unexpected extra GPT entries")
	}
}
