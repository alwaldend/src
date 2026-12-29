## 1. Prepare the capture

- [x] 1.1 Inspect the cut and pin the three video tracks and audio.
- [x] 1.2 Add a regression test that checks the rendered video, recorded panes and soundtrack.

## 2. Compose and verify

- [x] 2.1 Build the themed HyperFrames composition and document its render target.
- [x] 2.2 Verify the decoded video and inspect each step of the Firefox lifecycle.
- [x] 2.3 Verify that each chapter label takes over on its first frame.

## Verification

The four bucket downloads matched the inspected footage and excerpt
byte for byte. HyperFrames checked the layout, contrast, runtime and
audio. The composition keeps all six chapters on a single timeline
so their positions stay aligned with the uninterrupted recordings.

The render test decoded 1,250 frames at 2688 × 1512 and 25 fps. It
compared the guest and both terminals with their source frames and
checked for audio in every second. Substituting the earlier running
pod list for the final one failed the comparison.

Inspected the boot, empty catalog, new launcher, browser pod, page at
example.com and final listing. The template and GNOME remain after
the Firefox window closes.

The first transition test exposed two frames with a second active
chapter. Selecting the last chapter that has started keeps one label
active. Checked the frames before, at and after both transitions.
