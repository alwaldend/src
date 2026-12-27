package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

// TestSerialHeader protects existing arguments and signatures from accidental replacement.
func TestSerialHeader(t *testing.T) {
	header := make([]byte, 4096)
	copy(header, "ANDROID!")
	binary.LittleEndian.PutUint32(header[20:], 1584)
	binary.LittleEndian.PutUint32(header[40:], 4)
	for name, offset := range map[string]int{"magic": 0, "size": 20, "version": 40, "command line": 44, "GKI signature": 1580} {
		bad := bytes.Clone(header)
		bad[offset]++
		if err := setSerialConsole(bad); err == nil {
			t.Errorf("accepted incompatible %s", name)
		}
	}
	if err := setSerialConsole(header[:100]); err == nil {
		t.Error("accepted a truncated boot header")
	}
	if err := setSerialConsole(header); err != nil {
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
	write("userdata.img", []byte("truncated"))
	reject("corrupt.img", files)
}
