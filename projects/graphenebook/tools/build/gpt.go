package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
)

// firstPartitionOffset reserves Cuttlefish's 4 KiB-aligned primary GPT region.
const firstPartitionOffset = 20 * 1024

// partition describes one contiguous extent of the raw disk.
type partition struct {
	// name is the Android partition label, including any slot suffix.
	name string
	// source is the read-only input path, empty for a blank partition.
	source string
	// offset is the first byte of this partition.
	offset int64
	// size is the full aligned extent in bytes, including any padding.
	size int64
}

// diskGUID derives a repeatable UUIDv8 in GPT's mixed-endian wire format.
func diskGUID(name string) []byte {
	sum := sha256.Sum256([]byte("graphenebook/" + name))
	sum[7] = sum[7]&0x0f | 0x80
	sum[8] = sum[8]&0x3f | 0x80
	return sum[:16]
}

// writeGPT completes a newly populated disk using the geometry from
// device/google/cuttlefish/host/libs/image_aggregator/image_aggregator.cc.
func writeGPT(out *os.File, identity string, partitions []partition) error {
	const (
		sector        = 512
		entrySize     = 128
		entryCount    = 128
		diskAlignment = 64 * 1024
	)
	if len(partitions) == 0 || len(partitions) > entryCount {
		return fmt.Errorf("invalid GPT partition count %d", len(partitions))
	}

	le := binary.LittleEndian
	entries := make([]byte, entrySize*entryCount)
	end := int64(firstPartitionOffset)
	for i, p := range partitions {
		if p.offset != end || p.size <= 0 || p.size%4096 != 0 || len(p.name) > 36 {
			return fmt.Errorf("invalid GPT extent or label for %q", p.name)
		}
		end += p.size
		entry := entries[i*entrySize : (i+1)*entrySize]
		if p.name == "android_esp" {
			copy(entry, []byte{
				0x28, 0x73, 0x2a, 0xc1, 0x1f, 0xf8, 0xd2, 0x11,
				0xba, 0x4b, 0x00, 0xa0, 0xc9, 0x3e, 0xc9, 0x3b,
			})
		} else {
			// Cuttlefish marks all other partitions as Linux filesystem data.
			copy(entry, []byte{
				0xaf, 0x3d, 0xc6, 0x0f, 0x83, 0x84, 0x72, 0x47,
				0x8e, 0x79, 0x3d, 0x69, 0xd8, 0x47, 0x7d, 0xe4,
			})
		}
		copy(entry[16:], diskGUID(p.name))
		le.PutUint64(entry[32:], uint64(p.offset/sector))
		le.PutUint64(entry[40:], uint64(end/sector-1))
		// The fixed Android names are ASCII. GPT stores them in UTF-16LE.
		for j := range p.name {
			entry[56+2*j] = p.name[j]
		}
	}

	// Leave any alignment padding between the last partition and the backup GPT.
	size := (end + int64(len(entries)) + sector + diskAlignment - 1) &^ (diskAlignment - 1)
	if err := out.Truncate(size); err != nil {
		return fmt.Errorf("size disk %q: %w", out.Name(), err)
	}
	last := uint64(size/sector - 1)
	mbr := make([]byte, sector)
	mbr[448] = 2 // Starting sector in CHS addressing.
	mbr[450] = 0xee
	mbr[451], mbr[452], mbr[453] = 0xff, 0xff, 0xff
	le.PutUint32(mbr[454:], 1)
	le.PutUint32(mbr[458:], uint32(min(last, 0xffffffff)))
	le.PutUint16(mbr[510:], 0xaa55)

	header := func(current, backup, table uint64) []byte {
		h := make([]byte, sector)
		copy(h, "EFI PART")
		le.PutUint32(h[8:], 0x00010000)
		le.PutUint32(h[12:], 92)
		le.PutUint64(h[24:], current)
		le.PutUint64(h[32:], backup)
		le.PutUint64(h[40:], firstPartitionOffset/sector)
		le.PutUint64(h[48:], uint64(end/sector-1))
		copy(h[56:], diskGUID(identity))
		le.PutUint64(h[72:], table)
		le.PutUint32(h[80:], entryCount)
		le.PutUint32(h[84:], entrySize)
		le.PutUint32(h[88:], crc32.ChecksumIEEE(entries))
		le.PutUint32(h[16:], crc32.ChecksumIEEE(h[:92]))
		return h
	}
	primary := append(mbr, header(1, last, 2)...)
	primary = append(primary, entries...)
	if _, err := out.WriteAt(primary, 0); err != nil {
		return fmt.Errorf("write primary GPT to %q: %w", out.Name(), err)
	}
	backup := append(entries, header(last, 1, last-uint64(len(entries)/sector))...)
	if _, err := out.WriteAt(backup, size-int64(len(backup))); err != nil {
		return fmt.Errorf("write backup GPT to %q: %w", out.Name(), err)
	}
	return nil
}
