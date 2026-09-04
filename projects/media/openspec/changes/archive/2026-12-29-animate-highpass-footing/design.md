## Context

The earlier climb let both boots slide while the boulder turned.
The approved shot needs a visibly planted foot, a moving camera and a
repeatable cut that includes the full song.

## Decisions

Keep the glacier fixed. Move the camera, Reimu and the boulder up one
repeat of the snowfield. Check contact against the visible evaluated
meshes. The horizon travels with the camera. Measure the join relative
to the camera and foot slip relative to the glacier.

Store the packed scene with the existing music. Render the 1,440 frames
once and pass them through HyperFrames as a silent loop. Take the still
from that loop. Repeat the encoded picture 24 times and adjust its clock
to fit the original audio. Keep all generated cuts local.

## Risks

A loop can close in camera space while the feet still slide. Check every
stride during the plant. A rounded duration per repeat can accumulate
drift. Derive each presentation time from the absolute frame number.
