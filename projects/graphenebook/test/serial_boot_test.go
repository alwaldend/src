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

// TestSerialBoot checks the signed payload independently of the GPT assembly.
func TestSerialBoot(t *testing.T) {
	image, avbtool, openssl, key := flag.Arg(0), flag.Arg(1), flag.Arg(2), flag.Arg(3)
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
	copy(want[44:], args)
	// The v4 payload ends at the original image size in the AVB footer.
	end := binary.BigEndian.Uint64(want[len(want)-64+12:])
	if len(got) != len(want) || end < 4096 || end > uint64(len(want)) || !bytes.Equal(got[:end], want[:end]) {
		t.Fatal("expected only the serial command line to change in the boot payload")
	}
}
