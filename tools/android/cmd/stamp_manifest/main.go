package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// manifestAttribute matches complete quoted attributes in a manifest start tag.
var manifestAttribute = regexp.MustCompile(`\s+([^\s=]+)\s*=\s*(?:"[^"]*"|'[^']*')`)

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

// stamp sets the version and nightly application ID on the root manifest element.
func stamp(manifest, output, status string) error {
	if manifest == "" || output == "" {
		return fmt.Errorf("--manifest and --output are required")
	}
	version, code := "0.0.0-dev", 1
	nightly := false
	if status != "" {
		var err error
		version, code, nightly, err = releaseStamp(status)
		if err != nil {
			return fmt.Errorf("read Android release stamp: %w", err)
		}
	}

	source, err := os.ReadFile(manifest)
	if err != nil {
		return fmt.Errorf("read manifest %q: %w", manifest, err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(source))
	for {
		start := int(decoder.InputOffset())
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
		if nightly {
			position, err := packageValueEnd(source[start:end])
			if err != nil {
				return fmt.Errorf("set nightly application ID in %q: %w", manifest, err)
			}
			position += start
			result.Write(source[:position])
			result.WriteString(".nightly")
			result.Write(source[position:end])
		} else {
			result.Write(source[:end])
		}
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

// packageValueEnd finds the insertion point before the package attribute's closing quote.
func packageValueEnd(tag []byte) (int, error) {
	for _, match := range manifestAttribute.FindAllSubmatchIndex(tag, -1) {
		if string(tag[match[2]:match[3]]) == "package" {
			return match[1] - 1, nil
		}
	}
	return 0, fmt.Errorf("manifest lacks a package attribute")
}

// releaseStamp derives the manifest version and code from AL's workspace status.
func releaseStamp(path string) (string, int, bool, error) {
	status, err := os.ReadFile(path)
	if err != nil {
		return "", 0, false, fmt.Errorf("read workspace status %q: %w", path, err)
	}
	var version, channel, nightlyDate string
	for line := range strings.SplitSeq(string(status), "\n") {
		key, value, _ := strings.Cut(line, " ")
		switch key {
		case "STABLE_VERSION":
			version = strings.TrimSpace(value)
		case "STABLE_VERSION_CHANNEL":
			channel = strings.TrimSpace(value)
		case "STABLE_NIGHTLY_DATE":
			nightlyDate = strings.TrimSpace(value)
		}
	}
	if version == "" || version == "0.0.0-dev" {
		return "", 0, false, fmt.Errorf("stamped APK requires a publishable STABLE_VERSION in %q", path)
	}
	switch channel {
	case "nightly":
		date, err := time.Parse("20060102", nightlyDate)
		if err != nil {
			return "", 0, false, fmt.Errorf("parse STABLE_NIGHTLY_DATE in %q: %w", path, err)
		}
		code := date.Year()*10000 + int(date.Month())*100 + date.Day()
		return version, code, true, nil
	case "release", "":
		code, err := releaseCode(version)
		if err != nil {
			return "", 0, false, fmt.Errorf("derive weekly Android version code: %w", err)
		}
		return version, code, false, nil
	default:
		return "", 0, false, fmt.Errorf("invalid version channel %q in %q", channel, path)
	}
}

// releaseCode orders weekly updates and preserves existing release codes.
func releaseCode(version string) (int, error) {
	const (
		weeksPerYear = 53
		codesPerWeek = 10000
		// Preserve the weekly version codes assigned when both channels shared an application ID.
		weeklyPatchStart = 7
	)
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid repository version %q", version)
	}
	year, yearErr := strconv.Atoi(parts[0])
	week, weekErr := strconv.Atoi(parts[1])
	patch, patchErr := strconv.Atoi(parts[2])
	if yearErr != nil || weekErr != nil || patchErr != nil || year < 2000 ||
		year > 9999 || week < 1 || patch < 0 || patch >= codesPerWeek-weeklyPatchStart {
		return 0, fmt.Errorf("repository version %q is outside the Android version range", version)
	}
	_, lastWeek := time.Date(year, time.December, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
	if week > lastWeek {
		return 0, fmt.Errorf("invalid ISO week in %q", version)
	}
	code := 2 + int64((year-2000)*weeksPerYear+week-1)*codesPerWeek + int64(weeklyPatchStart+patch)
	if code > 2100000000 {
		return 0, fmt.Errorf("Android version code exceeds the maximum for %q", version)
	}
	return int(code), nil
}
