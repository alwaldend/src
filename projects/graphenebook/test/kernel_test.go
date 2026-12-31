package graphenebook_test

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"flag"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

// desktopKernel checks the built-in drivers used before any modules are available.
var desktopKernel = flag.Bool("desktop", false, "check the ARM64 desktop kernel")

// TestKernel checks the ARM64 boot header, release and configuration inside Image.
func TestKernel(t *testing.T) {
	if flag.NArg() != 1 && flag.NArg() != 2 {
		t.Fatal("expected an ARM64 Image and optionally the Zenbook DTB")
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
	options := []string{
		"CONFIG_ARM64_4K_PAGES=y", "CONFIG_EFI_STUB=y", "CONFIG_BLK_DEV_INITRD=y",
		"CONFIG_ANDROID_BINDER_IPC=y", "CONFIG_ANDROID_BINDERFS=y", "CONFIG_BOOT_CONFIG=y",
		"CONFIG_SECURITY_SELINUX=y", "CONFIG_RANDSTRUCT_FULL=y", "CONFIG_CFI=y",
		"CONFIG_KVM=y", "CONFIG_MODULE_SIG_FORCE=y", `CONFIG_MODULE_SIG_KEY=""`,
		"CONFIG_RUSTC_VERSION=0", "CONFIG_PAHOLE_VERSION=0",
	}
	if flag.NArg() == 1 && bytes.Contains(config, []byte("CONFIG_RTC_DRV_TEST=y")) {
		t.Error("generic kernel includes a software test clock")
	}
	if flag.NArg() == 2 {
		checkZenbookDTB(t, flag.Arg(1))
		_, commandLine, _ := bytes.Cut(config, []byte(`CONFIG_CMDLINE="`))
		commandLine, _, _ = bytes.Cut(commandLine, []byte{'"'})
		args := strings.Fields(string(commandLine))
		for _, arg := range args {
			if strings.HasPrefix(arg, "console=") && arg != "console=tty0" {
				t.Errorf("unexpected console on the Zenbook: %s", arg)
			}
		}
		for _, arg := range []string{
			"dtb=/zenbook.dtb", "initrd=/initrd.cpio", "console=tty0",
			"clk_ignore_unused", "pd_ignore_unused", "panic=0",
		} {
			if !slices.Contains(args, arg) {
				t.Errorf("missing Zenbook boot argument %q", arg)
			}
		}
		options = append(options,
			"CONFIG_EFI_ARMSTUB_DTB_LOADER=y", "CONFIG_CMDLINE_EXTEND=y", "CONFIG_PINCTRL_GLYMUR=y",
			"CONFIG_SYSFB_SIMPLEFB=y", "CONFIG_DRM_SIMPLEDRM=y",
			"CONFIG_VT_CONSOLE=y", "CONFIG_FRAMEBUFFER_CONSOLE=y", "CONFIG_DRM_FBDEV_EMULATION=y",
			"CONFIG_CLK_GLYMUR_GCC=y", "CONFIG_CLK_GLYMUR_TCSRCC=y",
			"CONFIG_INTERCONNECT_QCOM_GLYMUR=y", "CONFIG_QCOM_RPMHPD=y",
			"CONFIG_QCOM_PDC=y", "CONFIG_REGULATOR_QCOM_RPMH=y",
			"CONFIG_QCOM_CPUCP_MBOX=y", "CONFIG_QCOM_COMMAND_DB=y",
			"CONFIG_QCOM_RPMH=y", "CONFIG_REGULATOR_FIXED_VOLTAGE=y",
			"CONFIG_SPMI_MSM_PMIC_ARB=y", "CONFIG_PINCTRL_QCOM_SPMI_PMIC=y",
			"CONFIG_ARM_SMMU_V3=y", "CONFIG_PHY_QCOM_QMP_PCIE_MULTIPHY=y",
			"CONFIG_PCIE_QCOM=y", "CONFIG_BLK_DEV_NVME=y",
		)
	}
	if *desktopKernel {
		options = append(options, "CONFIG_EROFS_FS=y", "CONFIG_BLK_DEV_LOOP=y",
			"CONFIG_TMPFS_XATTR=y", "CONFIG_TMPFS_POSIX_ACL=y",
			"CONFIG_I2C_QCOM_GENI=y", "CONFIG_QCOM_GPI_DMA=y", "CONFIG_I2C_HID_OF=y",
			"CONFIG_INPUT_EVDEV=y", "CONFIG_HID_GENERIC=y", "CONFIG_HID_MULTITOUCH=y",
			"CONFIG_RTC_DRV_TEST=y", "CONFIG_DMABUF_HEAPS_SYSTEM=y", "CONFIG_DRM_VKMS=y")
	}
	for _, option := range options {
		if !bytes.Contains(config, []byte("\n"+option+"\n")) {
			t.Errorf("missing %s", option)
		}
	}
}

// checkZenbookDTB checks the flattened device tree header and board bindings.
func checkZenbookDTB(t *testing.T, path string) {
	t.Helper()
	dtb, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(dtb) < 40 || binary.BigEndian.Uint32(dtb) != 0xd00dfeed ||
		int(binary.BigEndian.Uint32(dtb[4:])) != len(dtb) {
		t.Fatal("invalid flattened device tree header")
	}
	for _, compatible := range []string{
		"asus,zenbook-a14-ux3407na\x00qcom,glymur",
		"qcom,glymur-pcie\x00qcom,pcie-x1e80100", "qcom,glymur-tcsr",
		"qcom,glymur-qmp-gen5x8-pcie-phy", "qcom,pmh0101-gpio", "qcom,glymur-spmi-pmic-arb",
		"qcom,geni-i2c", "hid-over-i2c",
	} {
		if !bytes.Contains(dtb, []byte(compatible+"\x00")) {
			t.Errorf("missing device tree compatible %q", compatible)
		}
	}
}
