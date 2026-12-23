#!/usr/bin/env bash
set -euo pipefail

output="${BUILD_WORKSPACE_DIRECTORY:?}/out/blender"
mkdir -p "$output"

podman run --rm --network=none "oci:$PWD/$1" sh -ec '
    test "$(command -v blender)" = /opt/blender/blender
    blender -b --factory-startup -E CYCLES --python-exit-code 1 --python-expr "
import bpy
scene = bpy.context.scene
scene.render.resolution_percentage = 5
scene.cycles.samples = 1
" -o /tmp/frame_#### -F PNG -f 1 -- --cycles-device CPU >&2
    test -s /tmp/frame_0001.png
    cat /tmp/frame_0001.png
' >"$output/frame.png"
printf "Rendered %s/frame.png\n" "$output"
