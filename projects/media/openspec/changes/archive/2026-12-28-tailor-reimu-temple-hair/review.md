# Temple fitting

The front photograph shows the red bands directly below the side fringe.
In the angled view the tied ends are narrow and the hair continues over
the cheek. The previous boxy side pieces left a wedge of bare cushion.
The new pieces turn around the cheek and taper below the binding.

## Findings

- The folded bow in study 206 had daylight under both loops. Lowering
  the tails in 207 introduced contact with a raised sleeve.
- Studies 208 and 209 fixed that contact. The latter exposed the rear
  point and lowered the high folds, but the open bow still turned up in
  profile. One independent reviewer rated the silhouette 7.5 out of 10.
- The next two fits missed the ruffle depth and visible face width
  respectively. Study 212 met the measurement bands, but its side hem
  looked horizontal and the same silhouette objection remained.
- The deeper cut in 213 touched the left sleeve at 44° of lift in six
  head positions. Study 214 lifts the hem locally and rolls the bow
  tips back. Both manual sweeps now pass.

## Temple and ribbon review

The model SHA-256 is
`3b49e5f76ccebda1dad257dde4500f7fbbf30c2ce2068fae29efb6ccca5a9772`.
The contract SHA-256 is
`4835f1595995db408567044849ff8f2f19717b9ce1a6492fc85de34755ac7be4`.

The cheek panels now slope toward the nape, the banded locks follow
a shallow curve and the back lock projects below the ribbon. The open
bow has a rolled upper edge. The draped variant rests closer to the
crown and reads more naturally from the side.

A reviewer spotted a small white fleck in rear views 06 and 07 of
study 214. Rays through those pixels hit the inner left streamer trim.
Study 215 tucks that scallop beneath the crown. The rays now hit hair.
Of the 25 images, only the two rear views had pixels changing by more
than 24 grayscale levels. Those changes cover 25 and 27 pixels.

All 12 front and 10 depth bands hold. Alignment error is 0.010525 head
widths. The clear gap between the boots is 0.072851 head widths against
a reference minimum of 0.100543, within the 0.05 tolerance. The seated
base and boots stay planted. The tie moves up to 3.11 mm in Wave and
3.99 mm in Hello across the samples.

The 15 controls and 24 native drivers survived append and reopening
without the source. Checks covered 288 frames in each file, 864 action
switches, 33,984 sleeve comparisons and two 153-pose manual sweeps.
The 61 evaluated meshes passed the geometry checks. The file audit
found no external dependency or privacy issue in 426 data blocks.

The local greeting is 72 frames at 24 fps. Each rendered frame was
checked against its hash. The encoded copy decoded in full and passed
seeks to frames 72, 37 and 1. Its SHA-256 is
`dcf1cce06f20ae80c1f931dbb433f4bef6f53da2e508a0ee39d7d6df2ddee037`.

## Independent visual checks

Both reviewers identified the seated 25 cm Reimu Fumo and checked
the same 25 rendered views, source identity, landmark guide and
contract. Neither found a major visible failure. Their scores cover
the stills only.

| Reviewer   | Focus                            | Silhouette | Identity | Fabric | Face | Contact | Pose | Light |
| ---------- | -------------------------------- | ---------- | -------- | ------ | ---- | ------- | ---- | ----- |
| form-215   | Silhouette and sewn construction | 9          | 9.5      | 8.5    | 9.5  | 9       | 8.5  | 8.5   |
| motion-215 | Pose, gesture and ribbon contact | 8.5        | 9        | 8      | 9    | 8.5     | 8.5  | 8.5   |

The tapered locks read naturally in the angled views. Both reviewers
confirmed the white speck was gone in 06 and 07. The upright bow
still curls sharply in profile. A small pale edge near the knot in
03, close alignment of a lock and sleeve in Hello, evenly spaced
skirt gathers and a faint floor transition in the fixed views remain
visible. Portrait contact shadows are stronger. The sampled poses do
not guarantee clearance for arbitrary hand animation.

## Acceptance and delivery

Study 215 is the accepted reusable rig. Both repository targets returned
byte-identical copies of the reviewed Blender file and sealed packet.
The packet SHA-256 is
`0d381d99ad6142604b6a89a00a4f67e76988665499093872d430c557e0173847`.

All 80 files listed in the packet manifest passed their checksum checks.
The embedded Blender file matches the standalone download. The five
fixed views rendered from that download differed from the reviewed
images by at most one value per 8-bit color channel. The earlier files
remain available under their original content hashes.
