package graphenebook_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"testing"
)

// TestESP reads the finished FAT image and checks both files against the locked sources.
func TestESP(t *testing.T) {
	if flag.NArg() != 4 {
		t.Fatal("expected image, mtools, bootloader and metadata paths")
	}
	image, mtools := flag.Arg(0), flag.Arg(1)
	info, err := os.Stat(image)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 16<<20 {
		t.Fatalf("ESP size is %d bytes, want 16 MiB", info.Size())
	}
	read := func(command string, args ...string) []byte {
		t.Helper()
		args = append([]string{"-c", command, "-i", image}, args...)
		cmd := exec.CommandContext(t.Context(), mtools, args...)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", command, err)
		}
		return out
	}
	if !bytes.Contains(read("minfo", "::"), []byte(`disk type="FAT16`)) {
		t.Fatal("expected a FAT16 filesystem")
	}
	for name, source := range map[string]string{"BOOTX64.EFI": flag.Arg(2), "prebuilt-info.txt": flag.Arg(3)} {
		want, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(read("mcopy", "::/EFI/BOOT/"+name, "-"), want) {
			t.Errorf("EFI/BOOT/%s differs from %s", name, source)
		}
	}
}
