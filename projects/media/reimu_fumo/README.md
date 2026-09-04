# Reimu Fumo

This 25 cm Reimu Fumo has a poseable rig and four actions. The
[Sisyphus stage](../another_week_in_the_prompt_factory/2026_w53/README.md) belongs to
week 53 of _Another Week in the Prompt Factory_. Both scenes open separately.

With [repository bucket access](../../../tools/rclone/README.md#read-from-the-repository-bucket),
run `bazel build //projects/media/reimu_fumo:reimu_fumo`. Copy
`bazel-bin/projects/media/reimu_fumo/Reimu.blend` into a working directory.

## Animate the plush

Open `Reimu.blend` in Blender 5.3.1. Play frames 1–72 at 24 fps
for the three-second greeting. To reuse it, append the collection
`Reimu • Plush` into a blank file. The studio, lamps and review
cameras stay behind. The destination keeps its own timeline settings.
Set the frame range to 1–72 and the frame rate to 24 fps there too.

Select `ReimuFumoRig`, enable overlays and enter Pose Mode. Choose
`Seated`, `Head turn`, `Wave` or `Hello` in the Action Editor. R is on
the viewer's right in front view. `Wave` lifts that arm. `Hello` opens
both arms and turns the head. Both gestures rock the torso over the
seated base. Rotate `Body` to lean while the feet stay planted. Use
`Root` to move the whole plush. Turning `Head` moves the locks away
from the sleeves. The two lock bones still take manual adjustments.
The cuffs, feet, bow loops and ribbon tails have separate controls.
Muted tracks in the NLA Editor retain each clip when you change actions
and save the file. Leave those tracks muted while playing an action.

At frame 1 unlink the active action before posing by hand. Change the
armature object's `Drape` custom property from 0 to 1 to fold the bow
over the crown and lower its tails. The `Head turn` action demonstrates
this transition. Pose the sleeves and cuffs independently.
The short fabric pile appears at render time.

## Review the files

Run these commands at the repository root.

```sh
bazel build //projects/media/reimu_fumo:reimu_fumo_review
bazel test //projects/media/reimu_fumo:all
```

Extract `rig215.zip` from `bazel-bin/projects/media/reimu_fumo/assets/review/`.
The packet includes the Blender file, fixed views, motion stills, diagnostic
turn comparisons, measurements and audit reports. The older packets
preserve intermediate studies.

## Acceptance

The [review record](../openspec/changes/archive/2026-12-28-tailor-reimu-temple-hair/review.md)
identifies the model, measurements, reviews and limitations. The packet
copy `Reimu215.blend` is byte-identical to `Reimu.blend`. The
[previous review](../openspec/changes/archive/2026-12-27-reimu-fumo-finish/evidence/seated-plush-142.md#178-result),
[original migration](../openspec/changes/archive/2026-12-27-reimu-fumo-finish/migration.json)
and [ergonomics record](assets/ERGONOMICS_PROVENANCE.md) document
earlier work.

This model is unofficial fan work based on Touhou Project. Touhou Project ©
Team Shanghai Alice. The official
[Touhou fan-content guidelines](https://touhou-project.news/guidelines_en/)
are the recorded franchise-use basis.

## Source authority

Reference paths below are relative to [assets/](assets/).

- `references/canonical_front_25cm.png` controls exact-variant front
  proportions, graphics, silhouette, and the 25 cm overall scale.
- `references/canonical_turn_180.gif` controls exact-variant depth, layer
  order, and side/rear silhouettes.
- `references/physical_front.png` and `references/physical_side.png` control
  sewn construction, stuffing, compression, and contacts when they do not
  conflict with the canonical variant.
- `references/clean_front.png`, `references/sofa.gif`, and
  `references/turn.gif` are supporting evidence only.

[review_contract.json](assets/review_contract.json) binds the exact reference and
[LANDMARKS.md](assets/LANDMARKS.md) bytes, fixed cameras, and reviewer-role policy.
[PROCESS.md](assets/PROCESS.md) defines the stage gates and the meaning of acceptance.
The reference files were recovered from PR #24; their acquisition and rights
status are recorded conservatively in the reference dossier and contract. At
the user's explicit direction, those public reference bytes remain in the
repository. This retention decision does not assert ownership, relicensing, or
an asset-specific sublicense.

## Authoring and verification

One explicitly named local Blender session or native artist is the sole model
writer. Every promoted checkpoint is a new file under
`out/reimu_fumo_finish/`, clean-reopened and rendered with the
repository-pinned Blender toolchain. References, review cameras, lights,
and diagnostics remain outside the reusable export collection.

The user permits only the simplest generic external base mesh; no external
Fumo or character-specific plush may supply the model. Character-specific
geometry, textures, materials, rigging, and animation remain locally authored. This work does not modify or
integrate into a downstream scene.

No historical candidate is accepted. The exact A157 and original A202 bytes
remain only in the ignored recovery workspace because their files are not a
privacy-clean publication or resume contract. The terminal pixels for the five
rejected representation families are visible under
[failure_evidence/](assets/failure_evidence/) and explicitly marked as historical and
non-reproducible. A privacy-sanitized A202 derivative under `assets/donors/a202/` is
the historical tracked parts donor; starting a clean model is also
allowed. Neither route inherits a criterion pass.

The per-image creator and license fields remain `unverified` until better
provenance is found. That status is transparent metadata, not a model-quality
acceptance criterion and not a claim that the files may be relicensed.
