# Blender asset safety and verification

## Establish identities before mutation

Resolve and record:

- workspace root and task-owned `out/<task>/` root;
- source and candidate absolute paths;
- source hash when preservation matters;
- Blender toolchain identity;
- scene and linked-library inventory;
- missing external resources; and
- the exact scene, objects, cameras, and outputs in scope.

Use a new candidate path. Do not rely on Blender's numbered backup as a
rollback mechanism, and direct backup/temp/cache outputs under the task root.
After opening, verify that Blender loaded the intended file rather than a
startup scene or stale session.

## Separate editing from evidence rendering

Never render a file concurrently with a foreground save. Publish a complete
checkpoint copy, hash it, and use the pinned background Blender to reopen that
immutable snapshot. Give every render packet a fresh output directory and a
manifest containing the candidate, toolchain, scene, cameras, settings, and
output hashes.

Keep one regression series on one recorded Blender and graphics environment.
Backend changes may still yield useful qualitative images, but byte hashes
and small pixel differences are not comparable as one deterministic series.

Render or viewport success is not visual acceptance. Inspect the final image,
including framing, blank or missing subjects, clipping, lighting failures, and
the views most likely to expose regressions. Compare those views with any
supplied references and report material differences.

## Choose the cheapest view that can expose the problem

For iterative work, start with a reduced frame for composition, silhouette
and readability. Use a render region at the intended pixel scale to examine
a local contact, seam or highlight. Keep enough surrounding context to judge
the change. Keep temporary crop settings out of the delivered camera.

For editable scenes, inspect the view a user gets on reopening the saved
file. Check the actual shading mode, camera and framing. For example, a
transparent film can obscure the subject in Solid shading even when Cycles
renders it correctly. A Workbench preview with matching settings can test
the obstruction. Distinguish that preview from an observed interactive
viewport and check the stored view settings separately.

After selecting a candidate, clean-reopen that exact file and inspect
full, uncropped renders at the intended resolution and delivery settings
for each affected camera. Confirm the local fix in the full composition.
Retain the smaller checks as diagnostic evidence. Before a long sequence,
include representative frames with the hardest lighting or movement.

Check the settings the render job actually applies. A script can override
the saved scene. Keep preview shortcuts separate from delivery. For example,
changing glass refraction to suppress noise changes the shot. Compare
sampling or denoising choices on the same frames. For motion, check a short
sequence for flicker and lost detail. Record consequential overrides in
the manifest. If only a preview is available, label it and state what remains.

## Verify the deliverable

For a changed `.blend`:

1. confirm the save command completed and the expected path exists;
2. hash the candidate;
3. reopen it in pinned background Blender with automatic file scripts
   disabled;
4. inspect required scenes, objects, links, modifiers, dependencies, and task
   postconditions;
5. render or export a minimal discriminating artifact when structure alone
   cannot establish the result; and
6. rehash protected inputs and confirm they remain unchanged.

For an export, verify the exact exported file and material request-dependent
properties, not merely the presence of an export operator result. For a
render, verify dimensions, nonempty meaningful pixels, expected camera, and
manifest hashes. Keep diagnostics separate from the user-facing presentation
artifact.

For a movie, play the export and compare representative moments with the
source renders. Check cuts, motion and any sound cues in context.
Report which views or intervals were inspected and any remaining uncertainty.

Promotion of a candidate into a tracked or protected path requires the user's
existing mutation authority and the owning project workflow. This safety
procedure grants no permission to replace canonical assets.
