package pose

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"math"
)

// maxInputBytes bounds allocations while reading a JSON document.
const maxInputBytes = 2 << 20

// frame contains the people and pixel dimensions of an OpenPose frame.
type frame struct {
	// Width is the number of pixel columns.
	Width int `json:"canvas_width"`
	// Height is the number of pixel rows.
	Height int `json:"canvas_height"`
	// People holds the ordered pose detections in this frame.
	People []person `json:"people"`
}

// person holds the flat COCO-18 body keypoint triples of one person.
type person struct {
	// Body stores nullable numbers so a malformed null coordinate cannot silently become zero.
	Body []*float64 `json:"pose_keypoints_2d"`
}

// joint records a keypoint's pixel location and visibility.
type joint struct {
	// x is the horizontal pixel coordinate increasing to the right.
	x float64
	// y is the vertical pixel coordinate increasing downwards.
	y float64
	// visible is true when the source reports a positive confidence.
	visible bool
}

// Render rasterizes one frame object, optionally wrapped in a single-element
// array. Only COCO-18 body points are drawn. A zero confidence hides a joint.
func Render(reader io.Reader) (image.Image, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxInputBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read OpenPose JSON: %w", err)
	}
	if len(data) > maxInputBytes {
		return nil, fmt.Errorf("OpenPose JSON exceeds %d bytes", maxInputBytes)
	}
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '[' {
		var frames []json.RawMessage
		if err := json.Unmarshal(data, &frames); err != nil {
			return nil, fmt.Errorf("decode OpenPose frame array: %w", err)
		}
		if len(frames) != 1 {
			return nil, fmt.Errorf("expected one OpenPose frame, got %d", len(frames))
		}
		data = frames[0]
	}
	var f frame
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("decode OpenPose frame: %w", err)
	}
	if f.Width <= 0 || f.Height <= 0 || f.Width > 8192 || f.Height > 8192 || f.Width*f.Height > 16<<20 {
		return nil, fmt.Errorf("invalid canvas %d × %d: dimensions must be 1–8192 with at most %d pixels", f.Width, f.Height, 16<<20)
	}
	if f.People == nil || len(f.People) > 32 {
		return nil, fmt.Errorf("people must be an array of at most 32 people")
	}

	canvas := image.NewRGBA(image.Rect(0, 0, f.Width, f.Height))
	draw.Draw(canvas, canvas.Bounds(), image.Black, image.Point{}, draw.Src)
	scale := float64(min(f.Width, f.Height)) / 768
	for i, p := range f.People {
		joints, err := p.joints()
		if err != nil {
			return nil, fmt.Errorf("decode person %d: %w", i, err)
		}
		drawBody(canvas, joints, scale)
	}
	return canvas, nil
}

// joints validates the flat body triples and retains their anatomical order.
func (p person) joints() ([18]joint, error) {
	var joints [18]joint
	if len(p.Body) != 3*len(joints) {
		return joints, fmt.Errorf("expected 54 COCO-18 body coordinates and confidence values, got %d", len(p.Body))
	}
	for i := range joints {
		x, y, confidence := p.Body[3*i], p.Body[3*i+1], p.Body[3*i+2]
		if x == nil || y == nil || confidence == nil || *confidence < 0 || *confidence > 1 {
			return joints, fmt.Errorf("joint %d needs numeric x, y and a confidence in [0,1]", i)
		}
		if math.Abs(*x) > 1<<24 || math.Abs(*y) > 1<<24 {
			return joints, fmt.Errorf("joint %d pixel coordinate exceeds ±%d", i, 1<<24)
		}
		joints[i] = joint{x: *x, y: *y, visible: *confidence > 0}
	}
	return joints, nil
}

// palette contains the OpenPose COCO-18 joint colors in anatomical index order.
var palette = [...]color.RGBA{
	{255, 0, 0, 255},
	{255, 85, 0, 255},
	{255, 170, 0, 255},
	{255, 255, 0, 255},
	{170, 255, 0, 255},
	{85, 255, 0, 255},
	{0, 255, 0, 255},
	{0, 255, 85, 255},
	{0, 255, 170, 255},
	{0, 255, 255, 255},
	{0, 170, 255, 255},
	{0, 85, 255, 255},
	{0, 0, 255, 255},
	{85, 0, 255, 255},
	{170, 0, 255, 255},
	{255, 0, 255, 255},
	{255, 0, 170, 255},
	{255, 0, 85, 255},
}

// limbs connects COCO-18 indices in the drawing order of the body map.
var limbs = [...][2]int{
	{1, 2},
	{1, 5},
	{2, 3},
	{3, 4},
	{5, 6},
	{6, 7},
	{1, 8},
	{8, 9},
	{9, 10},
	{1, 11},
	{11, 12},
	{12, 13},
	{1, 0},
	{0, 14},
	{14, 16},
	{0, 15},
	{15, 17},
}

// drawBody draws the joint disks, then overlays translucent limbs as in the
// OpenPoses reference maps. Both have widths proportional to the canvas.
func drawBody(canvas *image.RGBA, joints [18]joint, scale float64) {
	for i, j := range joints {
		if j.visible {
			drawJoint(canvas, j, max(1.0, 7*scale), palette[i])
		}
	}
	for i, limb := range limbs {
		a, b := joints[limb[0]], joints[limb[1]]
		if a.visible && b.visible {
			c := palette[i]
			if i == 11 {
				// The collection uses a darker blue for the left shin.
				c.B = 170
			}
			drawLimb(canvas, a, b, max(0.5, 4.5*scale), c)
		}
	}
}

// drawLimb scans a narrow strip along the dominant axis. The distance from
// each pixel center to the butt-ended stroke determines its edge coverage.
func drawLimb(canvas *image.RGBA, a, b joint, radius float64, c color.RGBA) {
	width, height := canvas.Bounds().Dx(), canvas.Bounds().Dy()
	vertical := math.Abs(b.y-a.y) > math.Abs(b.x-a.x)
	if vertical {
		a.x, a.y, b.x, b.y = a.y, a.x, b.y, b.x
		width, height = height, width
	}
	if a.x > b.x {
		a, b = b, a
	}
	if a.x == b.x {
		return
	}
	length := math.Hypot(b.x-a.x, b.y-a.y)
	ux, uy := (b.x-a.x)/length, (b.y-a.y)/length
	halfWidth := (radius + 1) / ux
	start, end := max(0, int(math.Floor(a.x-radius-1))), min(width-1, int(math.Ceil(b.x+radius+1)))
	for x := start; x <= end; x++ {
		dx := float64(x) + 0.5 - a.x
		center := a.y + dx*uy/ux
		top, bottom := max(0, int(math.Floor(center-halfWidth))), min(height-1, int(math.Ceil(center+halfWidth)))
		for y := top; y <= bottom; y++ {
			dy := float64(y) + 0.5 - a.y
			along := dx*ux + dy*uy
			across := math.Abs(dx*uy - dy*ux)
			coverage := min(along, length-along, radius-across) + 0.5
			px, py := x, y
			if vertical {
				px, py = y, x
			}
			blend(canvas, px, py, c, min(1.0, coverage)*0.6)
		}
	}
}

// drawJoint fills a circle centered at the source's subpixel coordinates.
func drawJoint(canvas *image.RGBA, j joint, radius float64, c color.RGBA) {
	start, end := max(0, int(math.Floor(j.y-radius-1))), min(canvas.Bounds().Dy()-1, int(math.Ceil(j.y+radius)))
	left, right := max(0, int(math.Floor(j.x-radius-1))), min(canvas.Bounds().Dx()-1, int(math.Ceil(j.x+radius)))
	for y := start; y <= end; y++ {
		dy := float64(y) + 0.5 - j.y
		for x := left; x <= right; x++ {
			dx := float64(x) + 0.5 - j.x
			coverage := radius + 0.5 - math.Hypot(dx, dy)
			blend(canvas, x, y, c, min(1.0, coverage))
		}
	}
}

// blend composites a colored shape over an already opaque canvas pixel.
func blend(canvas *image.RGBA, x, y int, c color.RGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	bg := canvas.RGBAAt(x, y)
	channel := func(src, dst uint8) uint8 {
		return uint8(float64(src)*alpha + float64(dst)*(1-alpha) + 0.5)
	}
	canvas.SetRGBA(x, y, color.RGBA{
		R: channel(c.R, bg.R), G: channel(c.G, bg.G), B: channel(c.B, bg.B), A: 255,
	})
}
