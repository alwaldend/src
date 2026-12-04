package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// templateConversionInput identifies inputs that need conversion before upload.
func templateConversionInput(path, outputFormat string) (string, error) {
	if strings.HasSuffix(path, ".raw.xz") && (outputFormat == "" || outputFormat == "vhd") {
		return "raw.xz", nil
	}
	if outputFormat != "vhd" {
		return "", nil
	}
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open image %q: %w", path, err)
	}
	defer file.Close()
	var magic [4]byte
	if _, err := io.ReadFull(file, magic[:]); err != nil {
		return "", fmt.Errorf("read image header %q: %w", path, err)
	}
	if magic == [4]byte{'Q', 'F', 'I', 0xfb} {
		return "qcow2", nil
	}
	return "", nil
}

// verifyStandaloneQCOW2 rejects QCOW2 dependencies outside the verified file.
func verifyStandaloneQCOW2(file *os.File) error {
	var header [80]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return fmt.Errorf("read QCOW2 header: %w", err)
	}
	version := binary.BigEndian.Uint32(header[4:8])
	if version != 2 && version != 3 {
		return fmt.Errorf("unsupported QCOW2 version %d", version)
	}
	backingFileOffset := binary.BigEndian.Uint64(header[8:16])
	const externalDataFile = 1 << 2
	if backingFileOffset != 0 || (version == 3 && binary.BigEndian.Uint64(header[72:80])&externalDataFile != 0) {
		return errors.New("QCOW2 source must be self-contained")
	}
	return nil
}

// diskDigest hashes a local disk file for verification and provenance.
func diskDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open image %q: %w", path, err)
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", fmt.Errorf("hash image %q: %w", path, err)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// localDiskPath resolves paths supplied to commands launched through Bazel.
func localDiskPath(path string) string {
	workingDirectory := os.Getenv("BUILD_WORKING_DIRECTORY")
	if filepath.IsAbs(path) || workingDirectory == "" {
		return path
	}
	return filepath.Join(workingDirectory, path)
}

// writeVerifiedVHD converts a disk to dynamic VHD and verifies the guest-visible data.
// Its caller owns the output path and cleanup after a failed conversion.
func writeVerifiedVHD(ctx context.Context, inputFormat, image, vhdPath string) error {
	convert := exec.CommandContext(ctx, "qemu-img", "convert", "-f", inputFormat, "-O", "vpc", "-o", "subformat=dynamic,force_size=on", image, vhdPath)
	convert.Env = []string{"LC_ALL=C"}
	convert.Stderr = os.Stderr
	if err := convert.Run(); err != nil {
		return fmt.Errorf("convert source disk to VHD with qemu-img: %w", err)
	}
	compare := exec.CommandContext(ctx, "qemu-img", "compare", "-f", inputFormat, "-F", "vpc", image, vhdPath)
	compare.Env = []string{"LC_ALL=C"}
	compare.Stdout = os.Stderr
	compare.Stderr = os.Stderr
	if err := compare.Run(); err != nil {
		return fmt.Errorf("verify converted VHD with qemu-img: %w", err)
	}
	return nil
}

// convertRawVHD publishes a verified raw disk conversion without replacing an existing file.
func convertRawVHD(ctx context.Context, image, destination string, out io.Writer) error {
	image, destination = localDiskPath(image), localDiskPath(destination)
	directory, err := os.MkdirTemp(filepath.Dir(destination), ".vhd-conversion-")
	if err != nil {
		return fmt.Errorf("stage disk conversion for %q: %w", destination, err)
	}
	defer func() {
		if err := os.RemoveAll(directory); err != nil {
			fmt.Fprintln(os.Stderr, "remove disk conversion directory:", err)
		}
	}()
	staged := filepath.Join(directory, "disk.vhd")
	if err := writeVerifiedVHD(ctx, "raw", image, staged); err != nil {
		return fmt.Errorf("prepare VHD from %q: %w", image, err)
	}
	digest, err := diskDigest(staged)
	if err != nil {
		return fmt.Errorf("identify converted VHD: %w", err)
	}
	if err := os.Link(staged, destination); err != nil {
		return fmt.Errorf("publish VHD %q: %w", destination, err)
	}
	if _, err := fmt.Fprintf(out, "%s  %s\n", digest, destination); err != nil {
		return fmt.Errorf("write VHD checksum: %w", err)
	}
	return nil
}

// prepareTemplateDisk creates an uploadable VHD and verifies its guest-visible data.
// The caller owns cleanup after preparation succeeds.
func prepareTemplateDisk(ctx context.Context, options *templateOptions, inputFormat string) (func(), error) {
	if options.Name == "" || options.SR == "" || options.Base == "" {
		return nil, errors.New("XO_TEMPLATE_NAME, XO_TEMPLATE_SR and XO_BASE_TEMPLATE_ID are required")
	}
	image, err := filepath.Abs(options.Image)
	if err != nil {
		return nil, fmt.Errorf("resolve source disk path: %w", err)
	}
	var sourceDigest string
	if inputFormat == "qcow2" {
		file, err := checkedImage(image, options.Digest, "qcow2")
		if err != nil {
			return nil, fmt.Errorf("verify QCOW2 source: %w", err)
		}
		defer file.Close()
		if err := verifyStandaloneQCOW2(file); err != nil {
			return nil, fmt.Errorf("verify QCOW2 source: %w", err)
		}
		sourceDigest = strings.ToLower(options.Digest)
	} else {
		sourceDigest, err = diskDigest(image)
		if err != nil {
			return nil, fmt.Errorf("identify compressed source disk: %w", err)
		}
		if options.Digest != "" && !strings.EqualFold(options.Digest, sourceDigest) {
			return nil, errors.New("compressed source disk SHA256 mismatch; no resources created")
		}
	}
	directory, err := os.MkdirTemp("", "xo-template-disk-")
	if err != nil {
		return nil, fmt.Errorf("create template preparation directory: %w", err)
	}
	cleanup := func() {
		if err := os.RemoveAll(directory); err != nil {
			fmt.Fprintln(os.Stderr, "remove template preparation directory:", err)
		}
	}
	var prepared bool
	defer func() {
		if !prepared {
			cleanup()
		}
	}()

	if inputFormat == "raw.xz" {
		rawPath := filepath.Join(directory, "disk.raw")
		raw, err := os.Create(rawPath)
		if err != nil {
			return nil, fmt.Errorf("create intermediate raw disk: %w", err)
		}
		decompress := exec.CommandContext(ctx, "xz", "--decompress", "--stdout", "--", image)
		decompress.Env = []string{"LC_ALL=C"}
		decompress.Stdout = raw
		decompress.Stderr = os.Stderr
		decompressErr := decompress.Run()
		if err := errors.Join(decompressErr, raw.Close()); err != nil {
			return nil, fmt.Errorf("decompress source disk with xz: %w", err)
		}
		image, inputFormat = rawPath, "raw"
	}

	vhdPath := filepath.Join(directory, "disk.vhd")
	if err := writeVerifiedVHD(ctx, inputFormat, image, vhdPath); err != nil {
		return nil, fmt.Errorf("prepare template VHD: %w", err)
	}
	digest, err := diskDigest(vhdPath)
	if err != nil {
		return nil, fmt.Errorf("identify converted VHD: %w", err)
	}
	if inputFormat == "raw" {
		if err := os.Remove(image); err != nil {
			return nil, fmt.Errorf("remove intermediate raw disk: %w", err)
		}
	}
	options.Image, options.Format, options.Digest, options.SourceDigest = vhdPath, "vhd", digest, sourceDigest
	prepared = true
	return cleanup, nil
}
