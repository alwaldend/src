## Context

The capture shows QEMU and two terminals on one clock. The VM switches
display modes while GNOME starts.

## Goals / Non-Goals

Preserve the recorded commands and their results. Keep boot and browser
setup waits out of the demonstration. Leave the VM and its images alone.

## Decisions

Cut all three views at the same frames, crop the guest at each resolution
and keep the original frame order. Play the selected 20 fps footage at
25 fps. Pin the three silent WebM tracks separately so the layout and
chapter text can change without encoding the source again. Generate the
composition stylesheet from the shared site tokens.

Keep the desktop at 1720 × 1032 within a 16:9 frame. Show the current
command at reading size and follow the six chapters in the header.
Enlarge short terminal lines, restore the full width for long output
and highlight the latest result. Older lines can still mention Firefox
after the browser has closed.

Use 50 seconds of the supplied recording starting at 0.65 seconds. Lower
the gain by 6 dB for headroom and fade out over the last 2.2 seconds.
Store just the edited excerpt as stereo PCM so each export encodes it
once.

## Risks / Trade-offs

A successful encode can hide a missing or frozen video layer. Compare
decoded samples with each input and inspect the transitions, window
content and terminal output.
