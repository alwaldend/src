package graphenebook_test

import (
	"bytes"
	"compress/gzip"
	"flag"
	"io"
	"os"
	"testing"
)

// TestKernel checks the ARM64 boot header, release and configuration inside Image.
func TestKernel(t *testing.T) {
	if flag.NArg() != 1 {
		t.Fatal("expected an ARM64 Image path")
	}
	image, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		t.Fatal(err)
	}
	if len(image) < 64 || string(image[56:60]) != "ARM\x64" || string(image[:2]) != "MZ" {
		t.Fatal("missing ARM64 or EFI image header")
	}
	if !bytes.Contains(image, []byte("Linux version 6.18.67-graphenebook-4k ")) {
		t.Error("missing GrapheneBook kernel release")
	}
	_, data, ok := bytes.Cut(image, []byte("IKCFG_ST"))
	if !ok {
		t.Fatal("missing embedded kernel configuration")
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	reader.Multistream(false)
	config, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	for _, option := range []string{
		"CONFIG_ARM64_4K_PAGES=y", "CONFIG_EFI_STUB=y", "CONFIG_BLK_DEV_INITRD=y",
		"CONFIG_ANDROID_BINDER_IPC=y", "CONFIG_ANDROID_BINDERFS=y", "CONFIG_BOOT_CONFIG=y",
		"CONFIG_SECURITY_SELINUX=y", "CONFIG_RANDSTRUCT_FULL=y", "CONFIG_CFI=y",
		"CONFIG_KVM=y", "CONFIG_MODULE_SIG_FORCE=y", `CONFIG_MODULE_SIG_KEY=""`,
		"CONFIG_RUSTC_VERSION=0", "CONFIG_PAHOLE_VERSION=0",
	} {
		if !bytes.Contains(config, []byte("\n"+option+"\n")) {
			t.Errorf("missing %s", option)
		}
	}
}
