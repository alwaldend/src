package render_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// runfile resolves the CLI or a declared fixture under Bazel.
func runfile(t *testing.T, name string) string {
	t.Helper()
	path, err := runfiles.Rlocation(name)
	if err != nil {
		t.Fatalf("locate %s: %v", name, err)
	}
	return path
}

// renderPose invokes the same file interface used by a pose author.
func renderPose(t *testing.T, input, output string, wantSuccess bool) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), runfile(t, os.Getenv("OPENPOSE_CLI")), "render", "--input", input, "--output", output)
	message, err := cmd.CombinedOutput()
	if (err == nil) != wantSuccess {
		t.Fatalf("render %s: %v\n%s", input, err, message)
	}
}

// readPNG decodes a reference or generated artifact from disk.
func readPNG(t *testing.T, path string) image.Image {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return img
}

// TestPublishedPose compares the visible skeleton and its palette with the
// publisher's raster, allowing differences in antialiasing and stroke ends.
func TestPublishedPose(t *testing.T) {
	const pose = "com_civitai_chrgriffin_openposes/dance_01"
	dir := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	output := filepath.Join(dir, "dance_01.png")
	renderPose(t, runfile(t, pose+".json"), output, true)
	got, want := readPNG(t, output), readPNG(t, runfile(t, pose+".png"))
	if got.Bounds() != want.Bounds() {
		t.Fatalf("canvas %v, want %v", got.Bounds(), want.Bounds())
	}
	var foreground, matched int
	for y := 0; y < want.Bounds().Dy(); y++ {
		for x := 0; x < want.Bounds().Dx(); x++ {
			r, g, b, a := got.At(x, y).RGBA()
			wr, wg, wb, _ := want.At(x, y).RGBA()
			if a != 65535 {
				t.Fatalf("transparent pixel at (%d,%d)", x, y)
			}
			if max(r, g, b, wr, wg, wb) < 32*257 {
				continue
			}
			foreground++
			if max(r, wr)-min(r, wr) < 48*257 &&
				max(g, wg)-min(g, wg) < 48*257 &&
				max(b, wb)-min(b, wb) < 48*257 {
				matched++
			}
		}
	}
	if foreground == 0 || matched*100 < foreground*95 {
		t.Errorf("matched skeleton color and position at %d/%d foreground pixels", matched, foreground)
	}
}

// TestAuthoredPose checks independent people, absent joints and replacement
// safety when the next edit contains malformed keypoints.
func TestAuthoredPose(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "pose.json"), filepath.Join(dir, "pose.png")
	// Each person has one visible nose and an undetected neck at (65,55).
	person := func(x, y int) string {
		return fmt.Sprintf(`{"pose_keypoints_2d":[%d,%d,1,65,55,0%s]}`, x, y, strings.Repeat(",0", 48))
	}
	frame := fmt.Sprintf(`{"canvas_width":160,"canvas_height":128,"people":[%s,%s]}`, person(25, 20), person(110, 85))
	if err := os.WriteFile(input, []byte(frame), 0o600); err != nil {
		t.Fatal(err)
	}
	renderPose(t, input, output, true)
	img := readPNG(t, output)
	if img.Bounds() != image.Rect(0, 0, 160, 128) {
		t.Fatalf("authored canvas %v, want 160x128", img.Bounds())
	}
	for p, visible := range map[image.Point]bool{{X: 25, Y: 20}: true, {X: 110, Y: 85}: true, {X: 65, Y: 55}: false} {
		r, g, b, _ := img.At(p.X, p.Y).RGBA()
		if (max(r, g, b) > 0) != visible {
			t.Errorf("unexpected joint visibility at %v", p)
		}
	}
	before, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	invalid := `{"canvas_width":160,"canvas_height":128,"people":[{"pose_keypoints_2d":[1,2]}]}`
	if err := os.WriteFile(input, []byte(invalid), 0o600); err != nil {
		t.Fatal(err)
	}
	renderPose(t, input, output, false)
	after, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("failed render damaged the existing output (read error %v)", err)
	}
}
