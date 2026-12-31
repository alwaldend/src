package graphenebook_test

import (
	"bytes"
	"encoding/binary"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestSignedBoot checks the signed payload independently of the GPT assembly.
func TestSignedBoot(t *testing.T) {
	image, avbtool, openssl, key := flag.Arg(0), flag.Arg(1), flag.Arg(2), flag.Arg(3)
	pc := filepath.Base(image) != "boot.img"
	if pc {
		// AVB names the partition "boot" in both slots. verify_image resolves
		// that descriptor relative to the image it is checking.
		target, err := filepath.Abs(image)
		if err != nil {
			t.Fatal(err)
		}
		image = filepath.Join(t.TempDir(), "boot.img")
		if err := os.Symlink(target, image); err != nil {
			t.Fatal(err)
		}
	}
	var original string
	for _, path := range flag.Args()[4:] {
		if filepath.Base(path) == "boot.img" {
			original = path
		}
	}
	t.Setenv("PATH", filepath.Dir(openssl)+":"+os.Getenv("PATH"))
	run := func(args ...string) []byte {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), avbtool, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("avbtool %s: %v\n%s", args[0], err, out)
		}
		return out
	}
	run("verify_image", "--image", image, "--key", key)
	source := run("info_image", "--image", original)
	result := run("info_image", "--image", image)
	for _, line := range bytes.Split(source, []byte("\n")) {
		if !bytes.HasPrefix(bytes.TrimSpace(line), []byte("Digest:")) && !bytes.Contains(result, line) {
			t.Errorf("lost boot metadata %q", line)
		}
	}
	want, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	const args = "console=ttyS0,115200 earlycon=uart8250,io,0x3f8"
	if pc {
		// The disk test checks the complete command against the actual GPT entry.
		if len(got) < 4096 || !bytes.HasPrefix(got[44:1580], []byte(args+" androidboot.boot_part_uuid=")) {
			t.Fatal("expected serial console and PC boot partition arguments")
		}
		copy(want[44:1580], got[44:1580])
	} else {
		copy(want[44:], args)
	}
	// The v4 payload ends at the original image size in the AVB footer.
	end := binary.BigEndian.Uint64(want[len(want)-64+12:])
	if len(got) != len(want) || end < 4096 || end > uint64(len(want)) || !bytes.Equal(got[:end], want[:end]) {
		t.Fatal("expected only the command line to change in the boot payload")
	}
}
