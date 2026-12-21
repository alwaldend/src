"""Pose Blender Studio's realistic hands for the Sunrise observer."""

import collections
import math
import pathlib

import bpy
import mathutils

WRISTS: dict[str, tuple[float, float, float]] = {
    "Left": (-0.078, -0.246, 1.055),
    "Right": (0.070, -0.180, 1.015),
}
"""Hand origins in metres shared with the shirt cuffs."""


def _weight(distance: float) -> float:
    """Blend rotations across a joint to preserve the skin contour."""
    t: float = min(1.0, max(0.0, distance))
    return t * t * (3 - 2 * t)


def _relax(hand: bpy.types.Object, left: bool) -> None:
    """Tuck the thumb and curl the fingers inward, working in millimetres."""
    # The source mesh points down, with the little finger on the left.
    gather: tuple[float, ...] = (
        (0.52, 0.115, -0.078, -0.286) if left else (0.576, 0.143, -0.1, -0.306)
    )
    curl: tuple[int, ...] = (30, 18, 15, 19) if left else (25, 23, 21, 16)
    for vertex in hand.data.vertices:
        x, y, z = vertex.co * 1000
        thumb: float = _weight((x - 40) / 36) * _weight((-z - 15) / 45)
        if z > -120 and thumb:
            x -= thumb * (17 if left else 24)
            y += thumb * (10 if left else 18)
            z -= thumb * 8
        elif z < -90:
            index: int = sum(x > edge for edge in (-25, -2, 27))
            base: float = (100, 106, 109, 106)[index]
            x += gather[index] * max(0, -z - base - 3)
            # Bend the middle joint before rotating the whole finger.
            for depth, angle in ((base + 36, 14), (base, curl[index])):
                weight: float = _weight((-z - depth + 10) / 20)
                bend: float = math.radians(angle) * weight
                c, s = math.cos(bend), math.sin(bend)
                y, z = c * y - s * (z + depth), c * (z + depth) + s * y - depth
        # The forearm continues inside the shirt cuff.
        taper: float = 1 - 0.15 * _weight((z + 18) / 28)
        vertex.co = (
            mathutils.Vector((x * taper, y * taper, min(z, z * 0.19))) / 1000
        )


def _finish(mesh: bpy.types.Mesh, gloves: bpy.types.Material) -> None:
    """Wrap the entire hand in the same satin finish as the articulated neck."""
    mesh.materials.clear()
    mesh.materials.append(gloves)
    for face in mesh.polygons:
        face.use_smooth = True
        face.material_index = 0


def add_hands(
    root: bpy.types.Object, library: pathlib.Path, gloves: bpy.types.Material
) -> None:
    """Rest the left hand over the right at the observer's lower back."""
    with bpy.data.libraries.load(str(library)) as (_, assets):
        assets.objects = ["Hand  - Realistic"]
    # Keep the sculpt's modifiers, but leave its temporary library path behind.
    template: bpy.types.Object = assets.objects[0]
    right: bpy.types.Object = template.copy()
    right.data = template.data.copy()
    bpy.data.objects.remove(template, do_unlink=True)
    _finish(right.data, gloves)
    left: bpy.types.Object = right.copy()
    left.data = right.data.copy()
    for hand, side, pitch, yaw, roll in (
        (left, "Left", -3.5, -57, -3.2),
        (right, "Right", -13.5, 42, 11),
    ):
        root.users_collection[0].objects.link(hand)
        hand.parent = root
        hand.name = side + " hand"
        hand.location = WRISTS[side]
        hand.rotation_mode = "ZXY"
        hand.rotation_euler = tuple(map(math.radians, (pitch, yaw, roll)))
        hand.scale = (-0.94 if hand == left else 0.94, 0.94, 0.94)
        _relax(hand, hand == left)
        smooth: bpy.types.SubsurfModifier = hand.modifiers.new(
            "Contours", "SUBSURF"
        )
        smooth.levels = 1
        smooth.render_levels = 1


def _digits(mesh: bpy.types.Mesh) -> dict[int, int]:
    """Grow each nail bed along connected edges up to its knuckle web."""
    links: list[list[int]] = [[] for _ in mesh.vertices]
    for edge in mesh.edges:
        i, j = edge.vertices
        links[i].append(j)
        links[j].append(i)
    digit: dict[int, int] = {
        index: face.index // 4
        for face in mesh.polygons[:20]
        for index in face.vertices
    }
    queue: collections.deque[int] = collections.deque(digit)
    while queue:
        vertex: int = queue.popleft()
        for neighbor in links[vertex]:
            if neighbor not in digit:
                digit[neighbor] = digit[vertex]
                queue.append(neighbor)
    return digit


def articulate(
    hand: bpy.types.Object, right: bool, hits: list[int]
) -> set[int]:
    """Add the editable joints and return the thumb vertices for corrective poses."""
    side: str = "Right" if right else "Left"
    data: bpy.types.Armature = bpy.data.armatures.new(side + " fingers")
    arm: bpy.types.Object = bpy.data.objects.new(data.name, data)
    hand.users_collection[0].objects.link(arm)
    arm.parent = hand.parent
    arm.parent_type = hand.parent_type
    arm.parent_bone = hand.parent_bone
    arm.matrix_parent_inverse = hand.matrix_parent_inverse
    arm.matrix_basis = hand.matrix_basis
    data.display_type = "STICK"
    bpy.context.view_layer.objects.active = arm
    arm.select_set(True)
    bpy.ops.object.mode_set(mode="EDIT")
    palm: bpy.types.EditBone = data.edit_bones.new("Palm")
    palm.tail = (0, 0, -0.07)
    # Knuckles and tips in millimetres on the curled hand sculpt.
    joints: tuple[tuple[str, tuple[tuple[int, int, int], ...]], ...] = (
        (
            "Little",
            ((-32, 8, 98), (-26, 22, 122), (-20, 36, 133), (-16, 46, 145)),
        ),
        ("Ring", ((-9, 2, 103), (-7, 18, 139), (-3, 41, 154), (0, 56, 167))),
        ("Middle", ((11, 0, 106), (10, 15, 145), (10, 38, 166), (9, 55, 184))),
        ("Index", ((34, 0, 104), (34, 12, 144), (33, 25, 160), (30, 40, 175))),
        ("Thumb", ((28, 12, 42), (44, 28, 78), (55, 39, 101), (64, 42, 121))),
    )
    for name, points in joints:
        start: mathutils.Vector = palm.tail.copy()
        parent: bpy.types.EditBone = palm
        for i, (x, y, depth) in enumerate(points):
            position: mathutils.Vector = (
                mathutils.Vector((x, y, -depth)) / 1000
            )
            if i:
                bone: bpy.types.EditBone = data.edit_bones.new(f"{name} {i}")
                bone.parent = parent
                bone.head = start
                bone.tail = position
                parent = bone
            start = position
    bpy.ops.object.mode_set(mode="OBJECT")
    arm.select_set(False)
    groups: dict[str, bpy.types.VertexGroup] = {
        joint.name: hand.vertex_groups.new(name=joint.name)
        for joint in data.bones
    }
    digits: dict[int, int] = _digits(hand.data)
    for vertex in hand.data.vertices:
        name, points = joints[digits[vertex.index]]
        distance: float = -vertex.co.z * 1000
        # The thumb shares the first web with the index. Keep that skin
        # anchored in the palm as the thumb opens.
        distal: float = 1.0
        if name == "Thumb":
            distal = _weight((vertex.co.y + 0.002) / 0.026)
        for i in (3, 2, 1):
            t: float = _weight((distance - points[i - 1][2] + 10) / 20)
            if t:
                groups[f"{name} {i}"].add(
                    [vertex.index], distal * t, "REPLACE"
                )
                distal *= 1 - t
        remainder: float = 1 - sum(g.weight for g in vertex.groups)
        if remainder > 0:
            groups["Palm"].add([vertex.index], remainder, "REPLACE")
    skin: bpy.types.ArmatureModifier = hand.modifiers.new(
        "Fingers", "ARMATURE"
    )
    skin.object = arm
    skin.use_deform_preserve_volume = True
    _curl(arm, right, hits)
    return {i for i, digit in digits.items() if digit == 4}


def _curl(arm: bpy.types.Object, right: bool, hits: list[int]) -> None:
    """Relax the clasp, pinch the silk and let the joints release in sequence."""
    for digit, delay, close in (
        ("Little", 5, 18),
        ("Ring", 3, 8),
        ("Middle", 1, 5),
        ("Index", 0, 20),
        ("Thumb", 0, 0),
    ):
        for index, gain in enumerate((0.42, 0.85, 0.38), 1):
            joint: bpy.types.PoseBone = arm.pose.bones[f"{digit} {index}"]
            axis: mathutils.Vector = (
                joint.bone.matrix_local.to_quaternion().inverted()
                @ mathutils.Vector((1, 0, 0))
            )
            keys: list[tuple[int, float]] = [
                (22, 0),
                (33 + delay, -8),
                (42 + delay, 0),
            ]
            if right:
                keys.extend(
                    [
                        (51 + delay, -5),
                        (61 + delay, close),
                        (79, close),
                        (94 if digit == "Thumb" else 91 + delay, close),
                        (105 if digit == "Thumb" else 100 + delay, -6),
                        (114, 0),
                        (124, 0),
                        (143 + delay, 8),
                        (154 + delay, 0),
                    ]
                )
            # Follow the recoil with staggered tension in the free fingers.
            for strike, hit in enumerate(hits[:-1]):
                strength: int = (
                    max(4, 13 - strike) if right else 5 + strike % 4
                )
                keys.extend(
                    (
                        (hit - 12, 3 + delay),
                        (hit + 3 + delay, strength),
                        (hit + 19 + delay, 1),
                    )
                )
            last: int = hits[-1]
            keys.extend(
                (
                    (last - 3, 12),
                    (last + 9 + delay, 26 if right else 18),
                    (last + 25 + delay, 17 if right else 6),
                    (last + (44 if right else 35) + delay, -12),
                    (last + 59 + delay, -8),
                )
            )
            for frame, flex in keys:
                joint.rotation_quaternion = mathutils.Quaternion(
                    axis, math.radians(gain * flex)
                )
                joint.keyframe_insert(
                    "rotation_quaternion", frame=frame, group=digit
                )
