package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

// TestGPT checks both on-disk tables around a small, prewritten payload.
func TestGPT(t *testing.T) {
	build := func() []byte {
		t.Helper()
		path := filepath.Join(t.TempDir(), "disk.img")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := f.Close(); err != nil {
				t.Error(err)
			}
		}()
		if _, err := f.WriteAt([]byte("EFI"), 20*1024); err != nil {
			t.Fatal(err)
		}
		if err := writeGPT(f, "disk", []partition{
			{name: "android_esp", offset: firstPartitionOffset, size: 4096},
			{name: "misc", offset: firstPartitionOffset + 4096, size: 8192},
		}); err != nil {
			t.Fatal(err)
		}
		disk, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return disk
	}
	disk := build()
	if len(disk) != 65536 || string(disk[20480:20483]) != "EFI" {
		t.Fatal("wrong disk size or overwritten partition data")
	}
	if !bytes.Equal(disk, build()) {
		t.Fatal("repeated disk builds differ")
	}
	le := binary.LittleEndian
	if disk[450] != 0xee || le.Uint32(disk[454:]) != 1 || le.Uint32(disk[458:]) != 127 || le.Uint16(disk[510:]) != 0xaa55 {
		t.Fatal("protective MBR does not cover the disk")
	}
	entries := disk[2*512 : 34*512]
	if !bytes.Equal(entries, disk[95*512:127*512]) || bytes.Equal(entries[16:32], entries[144:160]) {
		t.Fatal("partition arrays differ or partition GUIDs collide")
	}
	for lba, table := range map[int]int{1: 2, 127: 95} {
		h := disk[lba*512 : lba*512+92]
		if string(h[:8]) != "EFI PART" || le.Uint64(h[24:]) != uint64(lba) ||
			le.Uint64(h[32:]) != uint64(128-lba) || le.Uint64(h[72:]) != uint64(table) ||
			le.Uint64(h[40:]) != 40 || le.Uint64(h[48:]) != 63 {
			t.Errorf("incorrect GPT geometry at LBA %d", lba)
		}
		checksum := le.Uint32(h[16:])
		clear(h[16:20])
		if checksum != crc32.ChecksumIEEE(h) || le.Uint32(h[88:]) != crc32.ChecksumIEEE(entries) {
			t.Errorf("invalid GPT checksum at LBA %d", lba)
		}
	}
}
