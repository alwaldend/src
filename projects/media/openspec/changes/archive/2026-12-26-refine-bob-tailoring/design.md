## Context

The initial character binds the stride into unequal limbs. An arm swing
exposes a hard boundary between sleeve weights.

## Goals / Non-Goals

Preserve the dry face and self-contained scene. Support both a neutral
stance and a studio pose. A finished animation is outside this asset.

## Decisions

Fit garment panels around a symmetric skeleton. Blend weights across
joints and give the legs room to extend with the feet planted. Keep
the garment coordinates in the mesh so moving a bone carries the weave.
Use Blender controls that work with automatic script execution disabled.

## Risks / Trade-offs

Cloth intersections can hide behind a silhouette. Check the actual
deformed meshes alongside close-ups, a rear view and a posed figure.
