package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// buildKernel merges configuration fragments in order and builds the Image and optional DTB.
func buildKernel(ctx context.Context, image, source, clang, tools, openssl, dtb string, configs []string) error {
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("locate Bazel execution root: %w", err)
	}
	out, err := os.MkdirTemp(filepath.Dir(filepath.Join(root, image)), "kbuild-")
	if err != nil {
		return fmt.Errorf("create kernel output directory: %w", err)
	}
	defer os.RemoveAll(out)

	// GrapheneOS uses the local version as the input to its RANDSTRUCT seed.
	if err := os.WriteFile(filepath.Join(out, "localversion"), []byte("-graphenebook\n"), 0o600); err != nil {
		return fmt.Errorf("write kernel local version: %w", err)
	}
	src := filepath.Join(root, source)
	bin := filepath.Join(root, tools, "linux-x86/bin")
	utilities := filepath.Join(root, tools, "path/linux-x86")
	env := append(os.Environ(),
		"PATH="+filepath.Join(root, clang, "bin")+":"+bin+":"+utilities+":/usr/bin:/bin",
		"BISON_PKGDATADIR="+filepath.Join(root, tools, "common/bison"),
		"M4="+filepath.Join(bin, "m4"),
		"TMPDIR="+out,
	)
	// Link Kbuild's certificate tools against Bazel's OpenSSL, independent of host pkg-config.
	crypto := filepath.Join(root, openssl, "lib64/libcrypto.a")
	makeArgs := []string{
		"-s", "-j8", "-C", src, "O=" + out, "ARCH=arm64", "LLVM=1",
		"KCFLAGS=-D__ANDROID_COMMON_KERNEL__", "LOCALVERSION=", "RUSTC=false", "PAHOLE_VERSION=0",
		"HOSTPKG_CONFIG=false", "HOSTCFLAGS=-I" + filepath.Join(root, openssl, "include"),
		"HOSTLDLIBS_sign-file=" + crypto, "HOSTLDLIBS_extract-cert=" + crypto,
	}
	mergeArgs := []string{"-m", "-Q", filepath.Join(src, "arch/arm64/configs/gki_defconfig")}
	for _, config := range configs {
		mergeArgs = append(mergeArgs, filepath.Join(root, config))
	}
	targets := []string{"Image"}
	if dtb != "" {
		targets = append(targets, filepath.Join("qcom", filepath.Base(dtb)))
	}
	for _, cmd := range []*exec.Cmd{
		exec.CommandContext(ctx, filepath.Join(src, "scripts/kconfig/merge_config.sh"), mergeArgs...),
		exec.CommandContext(ctx, filepath.Join(bin, "make"), append(makeArgs, "olddefconfig")...),
		exec.CommandContext(ctx, filepath.Join(bin, "make"), append(makeArgs, targets...)...),
	} {
		cmd.Dir, cmd.Env = out, env
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("run %s: %w", cmd.Path, err)
		}
	}
	if err := os.Rename(filepath.Join(out, "arch/arm64/boot/Image"), image); err != nil {
		return fmt.Errorf("publish kernel image: %w", err)
	}
	if dtb != "" {
		if err := os.Rename(filepath.Join(out, "arch/arm64/boot/dts/qcom", filepath.Base(dtb)), dtb); err != nil {
			return fmt.Errorf("publish device tree: %w", err)
		}
	}
	return nil
}
