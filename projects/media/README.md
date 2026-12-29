---
title: Media
description: Repository-owned media productions, source assets, and verification
aliases:
  - /docs/projects/renders/
statuses:
  - maintenance
---

Media owns repository-produced content and the source assets and workflows
used to create and verify it. Maintained work uses the shared
[OpenSpec workspace](https://github.com/alwaldend/src/tree/master/projects/media/openspec/).

[Another Week in the Prompt Factory](https://forgejo.alwaldend.com/alwaldend/src/src/branch/master/projects/media/another_week_in_the_prompt_factory/)
collects Monday music videos with editable HyperFrames and Blender sources and
rendering instructions. [Week 52 · Sunrise](https://forgejo.alwaldend.com/alwaldend/src/src/branch/master/projects/media/another_week_in_the_prompt_factory/2026_w52/)
includes the finished film and editable Blender scene.
[Week 53 · Sisyphus](another_week_in_the_prompt_factory/2026_w53/README.md)
follows Reimu pushing a boulder up a glacier in _Highpass · Circuit_.
Build the HyperFrames loop, still and full film locally from the
scene and the recording of _Rite Of Ascendancy_. The two earlier
causeway studies remain available separately.

[IBM Bob](ibm_bob/README.md) is a rigged Blender character with
articulated hands, a cobalt hard hat and a tailored suit.
[IBM Bob’s Killer Bean dance](ibm_bob_killer_bean_dance/README.md)
puts ten variations of the character on a machine-room floor.

[Reimu Fumo](https://forgejo.alwaldend.com/alwaldend/src/src/branch/master/projects/media/reimu_fumo/README.md) is a reusable 25 cm plush with a
Blender rig, four actions and a [review record](https://forgejo.alwaldend.com/alwaldend/src/src/branch/master/projects/media/openspec/changes/archive/2026-12-28-tailor-reimu-temple-hair/review.md).

[Series of Tubes](series_of_tubes/series_of_tubes.blend)
is a Blender portrait of Lain Iwakura from _Serial Experiments Lain_. The
default camera frames her left eye with her fingers along the edges of
the image. Corroded pipes form the iris around a torn square pupil.

The file opens in `08 | Embedded Network`. Follow the stepped teal pipes
on the left, the ochre drop on the right and the turquoise return below
the pupil. Iris fibres overlap the lower pipe ends. Solid shading exposes
the pipe layout for editing. Render with Cycles to see the corrosion,
tissue and reflection across the cornea.

Three groups of capillaries taper into the whites near the eye corners.
Edit their curves in `08 | Episcleral vessels`. The Geometry Nodes
modifier on `08 | Conjunctiva` tints the tissue around the curves.

Use the Camera field in Scene Properties to switch from the **Pipework**
close-up to the wider **Portrait** view showing the complete hand gesture
and crossed ribbon.

Use the Scene selector to compare the earlier studies. The original
`Series of Tubes | Realism` and `Series of Tubes | Engraving` scenes and
studies 01 through 04 show the pipes inside a larger wound.

| Scene                | Pipework                                                       |
| -------------------- | -------------------------------------------------------------- |
| 01 · Vanishing Point | Teal, ivory and ochre runs narrow toward a distant opening.    |
| 02 · Ruptured Main   | A broken pipe faces the camera, with oil hanging from its rim. |
| 03 · Furnace         | A red light silhouettes the pipes from deep inside the eye.    |
| 04 · Iris Graft      | Three pipes cross the wound and enter the surrounding iris.    |
| 05 · Ciliary Folds   | Rows of folded pipes form the iris.                            |
| 06 · Vascular Iris   | The pipework follows the branching pattern of blood vessels.   |
| 07 · Under Glass     | Smaller pipes recede toward a light deep in the pupil.         |

The face and hands are painted relief meshes composed for these two views.
Move a hand to reveal the face beneath it. Editing a finger in Edit Mode
updates all scenes. Each numbered scene has its own collection of editable
pipes and fittings.

## Publishing production files

All productions share the [media project uploader](../../tools/rclone/README.md#publish-a-file).
Pass the path relative to `projects/media/`, including the production
directory. For example, from the repository root, run

```sh
production=another_week_in_the_prompt_factory/2026_w52
bazel run //projects/media:upload -- "$PWD/out/$production/Sunrise.blend" \
  --path "$production/Sunrise.blend"
```

Use the printed integrity value to pin the new revision in the consuming
package. Build the asset and compare it with the original before publishing
the updated pin.
