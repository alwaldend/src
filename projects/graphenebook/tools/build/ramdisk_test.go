package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAndroidRamdisk checks the archive order and the Linux bootconfig wire format.
func TestAndroidRamdisk(t *testing.T) {
	dir := t.TempDir()
	input := func(name, contents string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const config = "kernel.rdinit = /ramboot\n"
	for _, tail := range []string{"", "a", "ab", "abc"} {
		out := filepath.Join(dir, "initrd"+tail)
		if err := androidRamdisk(out, input("root", "cpio"), input("android", "lz4"+tail), input("config", config)); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		if len(data)%4 != 0 || !bytes.HasSuffix(data, []byte("#BOOTCONFIG\n")) {
			t.Fatal("invalid bootconfig footer or alignment")
		}
		footer := data[len(data)-20:]
		size := int(binary.LittleEndian.Uint32(footer))
		start := len(data) - len(footer) - size
		if start < 0 || string(data[:start]) != "cpiolz4"+tail {
			t.Fatal("bootconfig overlaps or changes the initramfs archives")
		}
		body := data[start : start+size]
		if !bytes.HasPrefix(body, []byte(config+"\x00")) || len(bytes.TrimRight(body, "\x00")) != len(config) {
			t.Fatalf("unexpected bootconfig %q", body)
		}
		var sum uint32
		for _, b := range body {
			sum += uint32(b)
		}
		if binary.LittleEndian.Uint32(footer[4:]) != sum {
			t.Fatal("invalid bootconfig checksum")
		}
	}
	// Linux limits the complete configuration, including its terminator, to 32767 bytes.
	oversized := input("large", strings.Repeat("a", 32767))
	if err := androidRamdisk(filepath.Join(dir, "bad"), input("root", "cpio"), input("android", "lz4"), oversized); err == nil {
		t.Fatal("accepted bootconfig beyond the kernel size limit")
	}
}
