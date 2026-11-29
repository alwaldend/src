package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// main reads the declared action arguments and reports stamping errors.
func main() {
	var manifest, output, status string
	command := &cobra.Command{
		Use: "stamp_manifest", Args: cobra.NoArgs, SilenceUsage: true, SilenceErrors: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			return stamp(manifest, output, status)
		},
	}
	flags := command.Flags()
	flags.StringVar(&manifest, "manifest", "", "source Android manifest")
	flags.StringVar(&output, "output", "", "generated Android manifest")
	flags.StringVar(&status, "workspace-status", "", "stable status file for a release build")
	if err := command.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// stamp sets the version attributes on the root manifest element.
func stamp(manifest, output, status string) error {
	if manifest == "" || output == "" {
		return fmt.Errorf("--manifest and --output are required")
	}
	version, code := "0.0.0-dev", 1
	if status != "" {
		stampedVersion, err := releaseVersion(status)
		if err != nil {
			return fmt.Errorf("get release version: %w", err)
		}
		version = stampedVersion
		code, err = releaseCode(version)
		if err != nil {
			return fmt.Errorf("derive Android version code: %w", err)
		}
	}

	source, err := os.ReadFile(manifest)
	if err != nil {
		return fmt.Errorf("read manifest %q: %w", manifest, err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(source))
	for {
		token, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("read root element in %q: %w", manifest, err)
		}
		root, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if root.Name.Local != "manifest" {
			return fmt.Errorf("expected <manifest> in %q", manifest)
		}
		for _, attr := range root.Attr {
			if attr.Name.Space == "http://schemas.android.com/apk/res/android" &&
				(attr.Name.Local == "versionCode" || attr.Name.Local == "versionName") {
				return fmt.Errorf("manifest %q already declares %s", manifest, attr.Name.Local)
			}
		}
		end := int(decoder.InputOffset()) - 1
		if source[end-1] == '/' {
			end--
		}
		var result bytes.Buffer
		result.Write(source[:end])
		fmt.Fprintf(&result, " android:versionCode=\"%d\" android:versionName=\"", code)
		if err := xml.EscapeText(&result, []byte(version)); err != nil {
			return fmt.Errorf("escape version name: %w", err)
		}
		result.WriteByte('"')
		result.Write(source[end:])
		if err := os.WriteFile(output, result.Bytes(), 0o644); err != nil {
			return fmt.Errorf("write manifest %q: %w", output, err)
		}
		return nil
	}
}

// releaseVersion reads the stable version emitted by the repository workspace-status command.
func releaseVersion(path string) (string, error) {
	status, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read workspace status %q: %w", path, err)
	}
	for line := range strings.SplitSeq(string(status), "\n") {
		if version, found := strings.CutPrefix(line, "STABLE_VERSION "); found {
			version = strings.TrimSpace(version)
			if version != "" && version != "0.0.0-dev" {
				return version, nil
			}
			break
		}
	}
	return "", fmt.Errorf("stamped APK requires a publishable STABLE_VERSION in %q", path)
}

// releaseCode orders ISO weeks, daily nightlies, and weekly patches in
// separate slots. Code 1 belongs to development builds.
func releaseCode(version string) (int, error) {
	const (
		weeksPerYear = 53
		codesPerWeek = 10000
		nightlySlots = 7
	)
	number, date, nightly := strings.Cut(version, "-nightly.")
	parts := strings.Split(number, ".")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid repository version %q", version)
	}
	year, yearErr := strconv.Atoi(parts[0])
	week, weekErr := strconv.Atoi(parts[1])
	patch, patchErr := strconv.Atoi(parts[2])
	if yearErr != nil || weekErr != nil || patchErr != nil || year < 2000 ||
		year > 9999 || week < 1 || patch < 0 || patch >= codesPerWeek-nightlySlots {
		return 0, fmt.Errorf("repository version %q is outside the Android version range", version)
	}
	_, lastWeek := time.Date(year, time.December, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
	if week > lastWeek {
		return 0, fmt.Errorf("invalid ISO week in %q", version)
	}
	offset := nightlySlots + patch
	if nightly {
		day, err := time.Parse("20060102", date)
		if err != nil {
			return 0, fmt.Errorf("parse nightly date in %q: %w", version, err)
		}
		isoYear, isoWeek := day.ISOWeek()
		if isoYear != year || isoWeek != week || patch != 0 {
			return 0, fmt.Errorf("nightly date and version line disagree in %q", version)
		}
		offset = (int(day.Weekday()) + 6) % nightlySlots
	}
	code := 2 + int64((year-2000)*weeksPerYear+week-1)*codesPerWeek + int64(offset)
	if code > 2100000000 {
		return 0, fmt.Errorf("Android version code exceeds the maximum for %q", version)
	}
	return int(code), nil
}
