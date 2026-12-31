package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// androidRamdisk places the board archive before the legacy LZ4 ramdisk.
// The LZ4 decoder expects its last chunk to end at the end of the initrd.
func androidRamdisk(output, board, android, bootconfig string) (err error) {
	config, err := os.ReadFile(bootconfig)
	if err != nil {
		return fmt.Errorf("read bootconfig %q: %w", bootconfig, err)
	}
	out, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("create ramdisk %q: %w", output, err)
	}
	defer func() {
		if closeErr := out.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close ramdisk %q: %w", output, closeErr))
		}
	}()
	var size int64
	for _, path := range []string{board, android} {
		input, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open archive %q: %w", path, err)
		}
		n, err := io.Copy(out, input)
		if err = errors.Join(err, input.Close()); err != nil {
			return fmt.Errorf("append archive %q: %w", path, err)
		}
		size += n
	}

	// Linux tools/bootconfig includes the terminator and alignment in the size.
	config = append(config, 0)
	for (size+int64(len(config)))%4 != 0 {
		config = append(config, 0)
	}
	if len(config) >= 1<<15 {
		return fmt.Errorf("bootconfig %q exceeds the kernel's 32767-byte limit", bootconfig)
	}
	var sum uint32
	for _, b := range config {
		sum += uint32(b)
	}
	trailer := binary.LittleEndian.AppendUint32(config, uint32(len(config)))
	trailer = binary.LittleEndian.AppendUint32(trailer, sum)
	if _, err := out.Write(append(trailer, "#BOOTCONFIG\n"...)); err != nil {
		return fmt.Errorf("append bootconfig to %q: %w", output, err)
	}
	return nil
}
