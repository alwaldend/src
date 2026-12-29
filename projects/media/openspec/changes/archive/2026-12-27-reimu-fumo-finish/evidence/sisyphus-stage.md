# Sisyphus stage review

The [stage](../../../../../fumo_sisyphus/README.md) is a separate set for
later character animation. The [earlier composition study](https://forgejo.alwaldend.com/alwaldend/src/src/commit/08f3c710eb18a664e4e332a3ee59b4e5595b05fd/projects/renders/docs/fumo_sisyphus/references.md)
records the source. The supplied 1090 × 1127 reference has SHA-256
`3d40e2726ae5ff84983f642e20809bb6689c77ecffe5060c6aa760bdee121519`.
Only the placement, light and physical subject informed the set.
The lettering, figure and reference pixels are absent.

## What changed in the picture

The early stage read as a ball balanced on the edge of a striped slab.
In study 09, a bright tangent and a nearly circular lower contour made
the boulder look light. The next cut overcorrected with square shoulders
and a staircase along the slope. A grayscale render with the surface
materials replaced made both problems visible at thumbnail size.

Study 12 rounded the crown and left a worn, oblique plane underneath.
Independent review still found a narrow slit of bright sky near
pixel (500, 610) and a band of deep pits that drew attention away
from the contact. Raising the near lip closed that slit. Study 13
made the cliff brighter but projected a row of ribs across the shadow.
Study 14 separated the irregular outer edge from the broader supporting
face. A second review confirmed the improvement in weight and flagged
the remaining pitting and width of the shadow.

The delivered cut, 15, softens the upper fracture and narrows the
shadow. In both the first and highest grayscale poses the supporting
ledge remains legible. The stone spans 46.3 percent of the frame width
at rest. Its left edge is at 14.3 percent and its top at 11.0 percent,
close to the supplied composition. The lower right still has more
parallel bedding than the reference. The small repeated effort leaves
room for a performer to push from below. The shot has no scale cue
from a person until that separate work takes place.

## Reopening and motion

The [manifest](../../../../../fumo_sisyphus/files.json) pins both the
editable scene and the frame-one portrait. Blender 5.3.1 build
`6dba84d904e6` reopened the stage with automatic scripts disabled.
Cycles rendered the saved view on an A100 with OptiX, 72 samples
and denoising. The scene uses a fixed orthographic camera.

The stone, slope and shale meshes had no nonadjacent self-intersections
in the geometry audit. At each integer frame from 1 through 73, rays
from the lowermost stone vertices toward the incline measured the
separation from the actual cliff. The contacts overlap by 0.026 to
0.065 mm. Travel differs from the rolling arc by less than 0.001 mm.
Frame 73 returns to the opening transform. These are measurements of
a keyed roll along a 19 cm contact radius. They do not predict the
behaviour of a freely falling rock.

The [Blender regression](../../../../../fumo_sisyphus/scene_test.py) checks
the independent set, the open area in front of the incline, the climb
and return, and samples surface contact at four poses. The model's
separate review and acceptance criteria remain in force.

## Preview verification

The three-second H.264 preview contains 72 frames at 24 fps. Its
SHA-256 is `5004ec695b75e08bd69e59163d5a0b1d5f8e72fe5d90a8e0e0a60155340b8f80`.
It uses a smaller 800 × 826 frame and 12 samples. All 72 downloaded
images matched the worker manifest. After encoding, a fresh decode
and reverse seeks to frames 72, 37 and 1 agreed. The lowest per-frame
RGB PSNR against the source sequence was 42.11 dB. The maximum mean
change in two stationary patches of sky and cliff was under 0.003
of one 8-bit grayscale step between source frames, including the wrap.
The full-size portrait remains the reference for surface detail.
