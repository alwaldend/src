## 1. Character

- [x] 1.1 Reproduce the pose failures and extend the Blender checks.
- [x] 1.2 Balance the skeleton, add foot and face controls and fit the outfit.
- [x] 1.3 Check the gestures, clearance, material stability and studio pose.

## 2. Delivery

- [x] 2.1 Render and verify the saved scene and both studio views.
- [x] 2.2 Refresh the asset references, posing guide and validation evidence.

## Verification

The previous character failed the symmetry, shoulder, collar, sock
and blink checks. Both sleeves stayed below twice their rest edge
length at a 30° swing after the refit. The head cleared the collar
in both directions. Both ankle targets held through the 20 mm lift
and 50 mm squat. Rolling onto the left toe lifted the heel 31 mm.

The same sleeve patch retained a correlation above 0.999 after moving
`master` 11 mm with a tracking camera. The check used unlit fabric color
to isolate the weave from shading. Inspected the profile, back, wave,
twist, studio portrait and full figure. Allow for folds on high reaches.

Reopened the scene with automatic scripts disabled, appended the character
alone and checked keyframe interpolation. The bucket copies of the scene
and two renders matched their originals. The packaged scene test passed.
