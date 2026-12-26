---
title: IBM Bob
description: A rigged Blender character in a tailored suit and blue hard hat
---

Bob wears a cobalt hard hat, a fitted wool jacket with peaked silk lapels
and pressed trousers. The character was modeled from scratch. His enamel
face and helmet are dry. The file opens in the portrait camera with the
rig selected and no animation baked in.

![Studio portrait of Bob in his blue hard hat and dark suit](portrait.png)

## Open the model

With [repository bucket access](../../../tools/rclone/README.md#read-from-the-repository-bucket),
run the following command at the repository root.

```sh
bazel build //projects/media/ibm_bob:bucket_assets
```

Copy `bazel-bin/projects/media/ibm_bob/ibm_bob.blend` into a working
directory before editing. To use Bob without the studio, append the
`Character | IBM Bob` collection. Move `Bob | Root` to place the character
and his rig together.

## Pose and animate

Select `Bob | Rig` and enter Pose Mode. Turn on viewport overlays with
**Shift+Alt+Z** to see the controls. The bone collections group body,
arm, finger and foot controls separately.

- Move `master` to translate the entire rig. Lower `pelvis` to bend both
  knees while the shoes stay planted. Move `foot.L` or `foot.R` to take
  a step and the corresponding `knee` control to steer the bend.
- Rotate `toe.L` by 10° around local X to lift the left heel about 3 cm.
  Rotate `heel.L` in the opposite direction to raise the forefoot.
  The right foot has matching controls.
- Rotate `spine`, `chest`, `neck` and `head` for the upper body. The hat
  follows the head. Rotate `helmet` for an independent tilt.
- Rotate the clavicle, upper arm, forearm and hand on either side.
  To curl a finger, rotate its three bones about local X. For example,
  `index.01.R` starts the right index finger.

Use **I** to key the selected controls. On `Head | Pivot` in Object Mode,
key the custom properties to animate the expression. Set `blink` to 1 to
close the eyes. Adjust `gaze_x`, `gaze_z` and `smile` between −1 and 1.
Zero restores the original expression.

Select all bones in Pose Mode and clear location and rotation with **Alt+G**
and **Alt+R** for a symmetrical stance. Reopen the original file for the
studio stride. The cloth follows the bones. Check the sleeves on high
reaches and the tucked tie and lapels on deep bends.

## Render

Render with Cycles. In Scene Properties, choose `02 | Full length` for the
entire figure, `03 | Profile` for the helmet and collar, or `04 | Front`
and `05 | Back` for inspection.

![Full-length view showing the fitted jacket, articulated hands and shoes](full_length.png)
