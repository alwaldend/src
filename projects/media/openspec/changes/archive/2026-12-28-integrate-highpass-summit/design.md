## Context

The earlier scenes show an empty causeway in profile. The new camera
looks uphill from behind Reimu, so the two shots need different checks.

## Goals

Let an editor fetch the glacier performance and render it on its own.
Keep the older scenes available for comparison.

## Decisions

Use the existing week 53 manifest for the Blender file and still.
Only the still joins the documentation. Keep the rig inside the scene
and the music outside it, so editing the performance does not require
the standalone character or an audio file.

## Risks

A smooth camera loop can hide a static or reversed boulder. Measure
signed turns between poses, check both hands against the moving surface
and compare the repeat with the opening.
