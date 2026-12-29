# Cheek lock and woven band, study 137

## Checkpoint zero

Local writer `loom137` and clean reader `loom137-check` used the pinned
Blender 5.3.1 build `6dba84d904e6` in the PR 28 task worktree. Separate
background processes (4 and 86 within the sandbox) used factory settings,
disabled auto-execution, four threads and Python exit code 2. Both used the
native mesh API with no listener or add-on. In object mode on a selected
60 mm cube, moving one corner by 13 mm preserved all seven controls.
Restoring the original coordinates recovered the exact float32 digest.
Reapplying the edit, saving and clean-opening reproduced both digests. The
96 pixel Cycles view showed the displaced corner. No setup repair was used.

| Check                            | SHA-256                                                            |
| -------------------------------- | ------------------------------------------------------------------ |
| Initial and restored coordinates | `65d73193b407f713fa7c04f89dbb06a604155e740e378864554b8e2cf9d199d6` |
| Edited and reopened coordinates  | `ec8028a37f7826e4de2e2f97e25193dbf999e4907f118740445349efb34edfe8` |
| Saved fixture                    | `9379829f8188ae9fa12c462f0a02c01f55b3181991651a6154fa0d0dcbeae4aa` |
| Smoke render                     | `d3e9fabbc04fdeca139264dd10c0682c1ae6bcd8687d5c296df7569932787f68` |

## Plan for study 137

Bind the checks above and `out/reimu_fumo_finish/preflight/loom137/receipt.json`
(`757127f76e74f0e7717d2059c3349d84e1a295a903ea9f7e7574bbd7638a7c07`)
to the unchanged head and fringe in the repaired 136 file
(`fd6e960501fe1b5ee65031fd413433e7079ad568235581652c4be64d9cd0e43e`).
Use a copy. Only loom137 writes new models. The reference contract and
cameras remain fixed. All older assemblies remain rejected.

Test the right cheek lock alone. The failed projected white strips in 136
miss their supports by about 24 mm. Use a single closed, tapered, padded
section with a compressed neck. Give the red wrap and woven white line
their own raised rows in the same mesh so the trim cannot miss the fabric.
Fit the attachment seam to the support. Test for closed manifold topology,
positive face area, zero self and support crossings, no missing band samples,
a root seam within 0.5 mm and a tip within 0.05 head widths of the canonical
level. Stop on native failure. Inspect front, side and three-quarter views
for attachment, fullness, soft taper and clean trim. The side view most
readily reveals floating trim or a thin sheet. Require independent visual
confirmation before retaining this component. Two setup repairs are allowed
only for diagnosed execution faults recorded before repair. A failed
construction needs a new plan. This study cannot pass a whole-model stage.

## Start

Opened 137 on 2026-12-27 with plan and checkpoint evidence
`e2e04007b5df4497152f1963f365a90c47d0d05c77bbf70fea6dc68e600e8606`.
The local writer verified the receipt and frozen fixture before opening.

## Setup checkpoint 1

The support guard also queried free-hanging rows down to 132 mm. There
the outside edge already extends past the temple and a ray can hit the
back of the cap. No model was saved. Limit fitting to supported rows from
137 mm and ease to full contact at 142 mm, where the measured front
surface spans the entire seam. Keep the band and its trim on the same
rings, with the original contact and crossing checks.

## 137 result and 138 plan

**Reset 137.** The original trim measured 24.366 mm off its receiver.
The replacement `da606eb35864e2410c55c682f766dff74bd7a479f90efc724d8198ef1d965fe4`
closed the band and seated the seam within 0.139 mm, but an independent
triangle scan found 94 non-adjacent crossing pairs. All touch the 76.5 mm
tip. The last ring is smaller than the surface displacement, so its closure
fan folds back into the side wall. No visual or stage pass.

Plan 138 uses the same workspace, writer, receipt, frozen support, gates,
views and stop conditions. Collapse the end into a single lower pole and
scale the panel displacement to local width, making the tip star-shaped
at every section. Expect zero crossing pairs at the tip and no change to
the band or its coverage. Reject on any native or visual failure.

Opened 138 against the preceding plan and evidence
`266241e67dc1a0bf4df42f5ad3bd48cb610925b1647f1705b16179e62b60e95a`.

## 138 result and 139 plan

**Refine 138.** Candidate
`37b0bcf39c9e5568f77a9e0a33089918d26b90e87a2fb89a7a8921cc49fb1565`
reopened with no boundary, self or support crossings. All 72 trim faces
share the lock surface. Maximum tested attachment distance was 0.139 mm,
tip error 0.00282 head widths. Blind reviewer `temple-138` confirmed
front taper and placement but saw a shelf at the root and insufficient
depth and bend below the band. The abrupt transition from the support
to the free section takes only 5 mm. The physical example shows two
white edges, while the controlling frontal image shows a single stripe.

Plan 139 keeps the binding, fixture, writer, receipt, tests, views and
stop conditions above. Replace the short linear release with a curved
continuation of the fitted shoulder through the binding. Deepen the
stuffed lower section and sweep its tip back in depth. Require the shelf
to disappear in profile without widening the front outline or detaching
the stripe. Keep the controlling single stripe.

Opened 139 against the preceding plan and evidence
`d532d1fb0e415c15a419012c83ddd6152e9414d4bb975984b653467f422d04e1`.

## 139 result and 140 plan

**Refine attachment only.** Reopened 139
`381f0aed5e88be23d3249d84f284e1e38acf50c7e8c9a7fa0da57c7dcf77020a`
passed the same native tests. Its volume increased from 6.92 to 8.92 cm³.
Reviewer `temple-139` confirmed the lower bend, taper and single stripe,
but the rounded root still reads as an applied pad in side and oblique views.

Three trials isolate the remaining defect above the band. The trim now
follows the mesh, the fan fault is gone and the root's surface relief is
visible even with the support distance held fixed. Plan 140 changes only
the upper attachment. Replace the bulb with a low-profile fabric seam that
eases from the neck onto the temple. Keep the 139 section below the band,
the single stripe, fixture, preflight, writer and native and visual gates.
Check that the raised oval disappears without losing root contact.

Opened 140 against the preceding plan and evidence
`0cc5cea5d45091986567a41ceebff1e86de904325a0a6ac710b2e21f23f6fec5`.

## 140 result and 141 plan

**Reset 140.** Candidate
`3d98f915324367458c6e984a2233f3498c7ec354fb0284607a54d621484ef53d`
kept a 0.045 mm seam gap but failed with 332 non-adjacent triangle
crossings. All fell between 138 and 140 mm. The across-thickness skew
put the two sides at different heights over the rapidly turning surface.
Plan 141 replaces the skewed root rings with paired front and back vertices
at identical horizontal and vertical coordinates. Keep a positive depth
allowance at the thin seam. Test the same fixture, writer and preflight,
with the same native and three-view gates. Stop if the paired attachment
crosses, lifts or still reads as a separate pad.

Opened 141 against the preceding plan and evidence
`13af3b18f27e7e6d226f695a82199de07eb207366f1e6e57fd4af8244ced147c`.

## 141 result

**Retain the cheek lock for integration.** Blender 5.3.1 reopened
`e78bb02cec7798a9be93cff3dc7893a3b5aadd1bfcf986c282c97599a6c6e960`.
The closed mesh has 8.37 cm³ positive volume, no zero-area faces, no
self-intersections and no crossings with the cap or cushion. The measured
seam gap is at most 0.045 mm. All 72 white stripe faces share edges with
the surrounding band, with no uncovered samples. The tip is 142.198 mm
below the crown at 129.175 mm head width, 0.00282 head widths from target.

Blind image reviewer `temple-141` accepted the component for clay integration.
The upper edge now reads as a soft fold, the band sits snugly and the
lower taper matches the reference. The side view retains a slight shoulder.
The complete character remains unaccepted.

| Fixed view    | SHA-256                                                            |
| ------------- | ------------------------------------------------------------------ |
| Front         | `a5527d46307373fdd182fd0ec96de525d0a3b9d37b256cb01b570ccc1e0beab6` |
| Side          | `0e98dc4598465cfc2f5850d7f3ce3979017cfe06575ad14f6cc3d777b474beef` |
| Three-quarter | `3c76289fef90f1d915ab2bf3236a3f70ea5f0a16484a9bff2e40909a72269ba1` |
