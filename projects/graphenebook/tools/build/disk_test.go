package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPCCommandLine checks the firmware argument format and protects disk selection.
func TestPCCommandLine(t *testing.T) {
	const settings = "androidboot.fstab_suffix=cf.f2fs.hctr2\nandroidboot.serialconsole=1\n"
	for slot, uuid := range map[string]string{
		"boot_a": "7cb8f039-91f7-8cef-b986-5b3689e1eb2b",
		"boot_b": "5721fa59-d60b-8459-8124-f95f4a34d5be",
	} {
		got, err := pcCommandLine(slot, settings)
		if err != nil {
			t.Fatal(err)
		}
		want := serialConsole + " androidboot.boot_part_uuid=" + uuid + " androidboot.fstab_suffix=cf.f2fs.hctr2 androidboot.serialconsole=1"
		if got != want {
			t.Errorf("%s command line %q, want %q", slot, got, want)
		}
	}
	for _, invalid := range []string{
		"", "androidboot.fstab_suffix=\n", "androidboot.fstab_suffix=cf other=1",
		settings + "androidboot.boot_devices=pci0000:00", settings + "androidboot.boot_device=wrong",
		settings + "androidboot.boot_part_uuid=wrong", settings + "androidboot.foo=bad\x00tail",
		settings + "androidboot.serialconsole=0", settings + "init=/bin/sh",
	} {
		if _, err := pcCommandLine("boot_a", invalid); err == nil {
			t.Errorf("accepted invalid settings %q", invalid)
		}
	}
}

// TestBootHeaderLimit requires room for a terminator before the GKI signature field.
func TestBootHeaderLimit(t *testing.T) {
	header := make([]byte, 4096)
	copy(header, "ANDROID!")
	binary.LittleEndian.PutUint32(header[20:], 1584)
	binary.LittleEndian.PutUint32(header[40:], 4)
	if err := setBootCommandLine(header, strings.Repeat("x", 1536)); err == nil {
		t.Fatal("accepted a command line without room for a terminator")
	}
	if err := setBootCommandLine(header, strings.Repeat("x", 1535)); err != nil {
		t.Fatal(err)
	}
	if header[1578] != 'x' || header[1579] != 0 {
		t.Fatal("command line truncated or unterminated")
	}
}

// TestSerialHeader protects existing arguments and signatures from accidental replacement.
func TestSerialHeader(t *testing.T) {
	header := make([]byte, 4096)
	copy(header, "ANDROID!")
	binary.LittleEndian.PutUint32(header[20:], 1584)
	binary.LittleEndian.PutUint32(header[40:], 4)
	for name, offset := range map[string]int{"magic": 0, "size": 20, "version": 40, "command line": 44, "GKI signature": 1580} {
		bad := bytes.Clone(header)
		bad[offset]++
		if err := setBootCommandLine(bad, serialConsole); err == nil {
			t.Errorf("accepted incompatible %s", name)
		}
	}
	if err := setBootCommandLine(header[:100], serialConsole); err == nil {
		t.Error("accepted a truncated boot header")
	}
	if err := setBootCommandLine(header, serialConsole); err != nil {
		t.Fatal(err)
	}
	if got := string(bytes.TrimRight(header[44:1580], "\x00")); got != "console=ttyS0,115200 earlycon=uart8250,io,0x3f8" {
		t.Fatalf("unexpected kernel command line %q", got)
	}
}

// TestAssemble exercises the real converter with small images and paths containing spaces.
func TestAssemble(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// Android sparse v1 with one fill block followed by a skipped block.
	sparse := []byte{
		0x3a, 0xff, 0x26, 0xed, 1, 0, 0, 0, 28, 0, 12, 0,
		0, 16, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0,
		0xc2, 0xca, 0, 0, 1, 0, 0, 0, 16, 0, 0, 0, 1, 2, 3, 4,
		0xc3, 0xca, 0, 0, 1, 0, 0, 0, 12, 0, 0, 0,
	}
	esp := write("efi partition.img", []byte("EFI"))
	var files []string
	for _, name := range []string{"boot", "init_boot", "vendor_boot", "vbmeta", "vbmeta_system", "vbmeta_system_dlkm", "vbmeta_vendor_dlkm"} {
		files = append(files, write(name+".img", []byte(name)))
	}
	files = append(files, write("super.img", sparse), write("userdata.img", sparse))
	slots := []string{write("boot_a.img", []byte("A")), write("boot_b.img", []byte("B"))}
	parts, err := layout(esp, append(slots, files[1:]...))
	if err != nil {
		t.Fatal(err)
	}
	if parts[2].source != slots[0] || parts[3].source != slots[1] {
		t.Fatalf("incorrect slot sources: %v", parts[2:4])
	}
	output := filepath.Join(dir, "raw disk.img")
	if err := assemble(t.Context(), output, flag.Arg(0), esp, files); err != nil {
		t.Fatal(err)
	}
	disk, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()
	for _, index := range []int{16, 17} {
		entry := make([]byte, 128)
		if _, err := disk.ReadAt(entry, int64(1024+128*index)); err != nil {
			t.Fatal(err)
		}
		data := make([]byte, 8192)
		if _, err := disk.ReadAt(data, int64(binary.LittleEndian.Uint64(entry[32:]))*512); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data[:4096], bytes.Repeat([]byte{1, 2, 3, 4}, 1024)) || !bytes.Equal(data[4096:], make([]byte, 4096)) {
			t.Errorf("incorrect sparse expansion at partition index %d", index)
		}
	}
	reject := func(name string, inputs []string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := assemble(t.Context(), path, flag.Arg(0), esp, inputs); err == nil {
			t.Errorf("accepted invalid inputs for %q", path)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("expected no partial disk at %q, got %v", path, err)
		}
	}
	reject("missing.img", files[1:])
	reject("partial.img", append(slots[:1:1], files[1:]...))
	reject("ambiguous.img", append(slots, files...))
	write("userdata.img", []byte("truncated"))
	reject("corrupt.img", files)
}
