"""Rig and key the Sunrise observer against the inside of the window."""

import math
import pathlib
import random

import blood
import bpy
import breach
import foley
import gesture
import mathutils
import tie

_HITS: tuple[int, ...] = (204, 276, 348, 420, 456, 528, 564, 600, 672, 708)
"""Selected downbeats at 24 fps, with shorter gaps at the ends of phrases."""


def _skin(
    obj: bpy.types.Object,
    rig: bpy.types.Object,
    lower: str,
    upper: str,
    start: float,
    end: float,
) -> None:
    """Blend rotations smoothly through cloth and the base of the neck."""
    groups: list[bpy.types.VertexGroup] = [
        obj.vertex_groups.new(name=name) for name in (lower, upper)
    ]
    transform: mathutils.Matrix = obj.matrix_basis
    for v in obj.data.vertices:
        z: float = (transform @ v.co).z
        t: float = min(1.0, max(0.0, (z - start) / (end - start)))
        weight: float = t * t * (3 - 2 * t)
        groups[0].add([v.index], 1 - weight, "REPLACE")
        groups[1].add([v.index], weight, "REPLACE")
    deform: bpy.types.ArmatureModifier = obj.modifiers.new("Pose", "ARMATURE")
    deform.object = rig
    deform.use_deform_preserve_volume = True
    obj.modifiers.move(len(obj.modifiers) - 1, 0)


def _rig(root: bpy.types.Object) -> bpy.types.Object:
    """Keep the feet fixed and articulate the spine, neck, skull and arms."""
    parts: tuple[bpy.types.Object, ...] = tuple(root.children)
    bones: bpy.types.Armature = bpy.data.armatures.new("Observer")
    rig: bpy.types.Object = bpy.data.objects.new("Performance", bones)
    root.users_collection[0].objects.link(rig)
    rig.parent = root
    bones.display_type = "STICK"
    bpy.context.view_layer.objects.active = rig
    rig.select_set(True)
    bpy.ops.object.mode_set(mode="EDIT")
    for name, parent, bottom, top, y in (
        ("Stance", "", 0.1, 0.50, 0),
        ("Hip", "Stance", 0.94, 1.24, 0),
        ("Chest", "Hip", 1.24, 1.54, 0),
        ("Nape", "Chest", 1.54, 1.635, 0.016),
        ("Skull", "Nape", 1.635, 1.81, 0.027),
    ):
        bone: bpy.types.EditBone = bones.edit_bones.new(name)
        bone.head = (0, y, bottom)
        bone.tail = (0, y, top)
        if parent:
            bone.parent = bones.edit_bones[parent]
    for side, sign in (("Left", -1), ("Right", 1)):
        foot_x: float = -0.144 if sign < 0 else 0.106
        foot_y: float = -0.036 if sign < 0 else 0.038
        for part, pivot in (
            ("thigh", (0.090 * sign, 0.002, 0.94)),
            ("shin", (foot_x - sign * 0.018, foot_y + 0.009, 0.5)),
            ("foot", (foot_x, foot_y, 0.1)),
        ):
            bone = bones.edit_bones.new(f"{side} {part}")
            bone.head = pivot
            bone.tail = bone.head + mathutils.Vector((0, 0, 0.08))
            bone.parent = bones.edit_bones["Stance"]
        parent = "Chest"
        for joint, point in (
            ("shoulder", (sign * 0.201, -0.005, 1.446)),
            ("elbow", (sign * 0.275, -0.182, 1.184)),
            ("wrist", gesture.WRISTS[side]),
        ):
            bone = bones.edit_bones.new(f"{side} {joint}")
            bone.head = point
            bone.tail = bone.head + mathutils.Vector((0, 0, 0.07))
            bone.parent = bones.edit_bones[parent]
            parent = bone.name
    bpy.ops.object.mode_set(mode="OBJECT")
    rig.select_set(False)
    for obj in parts:
        side = obj.name.split()[0]
        if obj.name.endswith("trouser leg"):
            _skin(obj, rig, side + " shin", side + " thigh", 0.395, 0.605)
        elif obj.name == "Jacket":
            _skin(obj, rig, "Hip", "Chest", 1.05, 1.4)
        elif obj.name == "Neck":
            _skin(obj, rig, "Chest", "Nape", 1.54, 1.618)
        elif obj.name.endswith("sleeve"):
            _skin(obj, rig, side + " elbow", side + " shoulder", 1.105, 1.28)
        else:
            if obj.name == "Head":
                name = "Skull"
            elif obj.name.endswith(("Oxford", "sole")):
                name = side + " foot"
            elif obj.name.endswith("collar"):
                name = "Chest"
            else:
                name = side + (
                    " wrist" if obj.name.endswith("hand") else " elbow"
                )
            obj.parent = rig
            obj.parent_type = "BONE"
            obj.parent_bone = name
            rest: bpy.types.Bone = bones.bones[name]
            inverse: mathutils.Matrix = rest.matrix_local.copy()
            inverse.translation = rest.tail_local
            obj.matrix_parent_inverse = inverse.inverted()
    return rig


def _arms(
    rig: bpy.types.Object,
    frame: int,
    swing: float,
    forearm: float,
    spread: float,
    release: float = 1,
    curl: float = 0,
    lag: float = 0,
) -> None:
    """Open the elbows, turn the palms in and let the wrists trail the shoulders."""
    bones: bpy.types.Armature = rig.data
    for side, sign in (("Left", -1), ("Right", 1)):
        if 39 < frame < 150 and side == "Right":
            continue  # The fingers control the right arm during the tie gesture.
        shoulder, elbow, wrist = (
            f"{side} {joint}" for joint in ("shoulder", "elbow", "wrist")
        )
        upper: mathutils.Vector = (
            bones.bones[elbow].head_local - bones.bones[shoulder].head_local
        )
        lower: mathutils.Vector = (
            bones.bones[wrist].head_local - bones.bones[elbow].head_local
        )
        angle: float = math.radians(swing + sign * (3 + lag))
        bend: float = math.radians(forearm + curl + sign * (lag - 2))
        arm_spread: float = spread
        if frame >= _HITS[-1] + 15:
            weight: float = min(1, (frame - _HITS[-1] - 15) / 22)
            arm_spread = spread + sign * 0.045 * weight
            bend += math.radians(sign * 8 * weight)
        arm: mathutils.Quaternion = upper.rotation_difference(
            mathutils.Vector(
                (sign * arm_spread, math.sin(angle), -math.cos(angle))
            )
        )
        sleeve: mathutils.Quaternion = lower.rotation_difference(
            mathutils.Vector((sign * 0.045, math.sin(bend), -math.cos(bend)))
        )
        hand: bpy.types.Object = bpy.data.objects[side + " hand"]
        palm: mathutils.Quaternion = (
            mathutils.Euler(
                (bend - 0.16 - 0.012 * curl, -sign * 0.08, sign * 1.27), "ZYX"
            ).to_quaternion()
            @ hand.rotation_euler.to_quaternion().inverted()
        )
        chest: mathutils.Euler = rig.pose.bones["Chest"].rotation_euler
        parent: mathutils.Quaternion = (
            rig.pose.bones["Hip"].rotation_euler.to_quaternion()
            @ chest.to_quaternion()
        )
        # After the tie adjustment let the loose elbows and wrists keep
        # turning for another frame or two as the upper arm changes course.
        for delay, (name, target) in enumerate(
            ((shoulder, arm), (elbow, sleeve), (wrist, palm))
        ):
            # Express absolute directions in the bone's rest coordinate system.
            axes: mathutils.Quaternion = bones.bones[
                name
            ].matrix_local.to_quaternion()
            goal: mathutils.Quaternion = axes.inverted() @ target @ axes
            amount: float = release - sign * 0.65 * release * (1 - release)
            q: mathutils.Quaternion = mathutils.Quaternion().slerp(
                parent.inverted() @ goal, amount
            )
            bone: bpy.types.PoseBone = rig.pose.bones[name]
            q.make_compatible(bone.rotation_quaternion)
            bone.rotation_quaternion = q
            bone.keyframe_insert(
                "rotation_quaternion",
                frame=frame + delay if frame >= 165 else frame,
                group=name,
            )
            parent = goal


def _legs(rig: bpy.types.Object, frame: int) -> None:
    """Solve knees between the mobile hips and planted ankles."""
    hip: bpy.types.PoseBone = rig.pose.bones["Hip"]
    base: mathutils.Vector = mathutils.Vector(
        (hip.location.x, -hip.location.z, 0.94 + hip.location.y)
    )
    axis: mathutils.Quaternion = rig.data.bones[
        "Hip"
    ].matrix_local.to_quaternion()
    rotation: mathutils.Quaternion = (
        axis @ hip.rotation_euler.to_quaternion() @ axis.inverted()
    )
    for side, sign in (("Left", -1), ("Right", 1)):
        thigh, shin, foot = (
            rig.pose.bones[side + " " + part]
            for part in ("thigh", "shin", "foot")
        )
        start: mathutils.Vector = thigh.bone.head_local
        knee: mathutils.Vector = shin.bone.head_local
        heel: mathutils.Vector = foot.bone.head_local
        socket: mathutils.Vector = base + rotation @ (
            start - hip.bone.head_local
        )
        line: mathutils.Vector = heel - socket
        unit: mathutils.Vector = line.normalized()
        pole: mathutils.Vector = mathutils.Vector((sign * 0.115, 1, 0))
        forward: mathutils.Vector = (pole - pole.dot(unit) * unit).normalized()
        a: float = (knee - start).length
        b: float = (heel - knee).length
        along: float = (line.length_squared + a * a - b * b) / (
            2 * line.length
        )
        reach: float = math.sqrt(max(0, a * a - along * along))
        bend: mathutils.Vector = socket + unit * along + forward * reach
        for bone, origin, orient in (
            (thigh, socket, (knee - start).rotation_difference(bend - socket)),
            (shin, bend, (heel - knee).rotation_difference(heel - bend)),
        ):
            q: mathutils.Quaternion = axis.inverted() @ orient @ axis
            q.make_compatible(bone.rotation_quaternion)
            bone.rotation_quaternion = q
            bone.location = axis.inverted() @ (origin - bone.bone.head_local)
            bone.keyframe_insert("location", frame=frame, group=bone.name)
            bone.keyframe_insert(
                "rotation_quaternion", frame=frame, group=bone.name
            )


def _pose(
    rig: bpy.types.Object,
    frame: int,
    waist: float,
    chest: float,
    neck: float,
    head: float,
    arms: float,
    sway: float = 0,
    turn: float = 0,
    *,
    lag: float = 0,
    sink: float = 0,
    pelvis: tuple[float, float, float] | None = None,
    anchor: mathutils.Vector | None = None,
    curl: float = 0,
    twist: float = 0,
) -> None:
    """Key relative flexion in degrees, with lateral drift and a soft knee bend."""
    for name, pitch in (
        ("Hip", waist),
        ("Chest", chest),
        ("Nape", neck),
        ("Skull", head),
    ):
        bone: bpy.types.PoseBone = rig.pose.bones[name]
        bone.rotation_mode = "XYZ"
        # Rest Y runs up each bone, Z points back towards the camera.
        yaw: float = (
            turn if name == "Skull" else twist if name == "Chest" else 0
        )
        roll: float = sway if name == "Chest" else 0
        bone.rotation_euler = tuple(map(math.radians, (-pitch, yaw, -roll)))
        bone.keyframe_insert("rotation_euler", frame=frame, group=name)
    if frame >= 165:
        _arms(
            rig,
            frame,
            arms,
            arms * 0.74 + 8,
            0.16 + abs(arms) * 0.003,
            curl=curl,
            lag=lag,
        )
    hip: bpy.types.PoseBone = rig.pose.bones["Hip"]
    drive: float = max(0, waist / 24)
    if anchor is not None:
        pelvis = tuple(anchor - _reach(rig))
    if pelvis is None:
        pelvis = (sway * 0.004, 0.042 * drive, 0.94 - 0.020 * drive - sink)
    x, y, z = pelvis
    hip.location = (x, z - 0.94, -y)
    _legs(rig, frame)
    hip.keyframe_insert("location", frame=frame, group="Hip")


def _reach(rig: bpy.types.Object) -> mathutils.Vector:
    """Find the posed skull pivot relative to the hip in rig space."""
    reach: mathutils.Vector = mathutils.Vector((0, 0, 0))
    rotation: mathutils.Quaternion = mathutils.Quaternion()
    for parent, child in (
        ("Hip", "Chest"),
        ("Chest", "Nape"),
        ("Nape", "Skull"),
    ):
        bone: bpy.types.PoseBone = rig.pose.bones[parent]
        basis: mathutils.Quaternion = bone.bone.matrix_local.to_quaternion()
        rotation = (
            rotation
            @ basis
            @ bone.rotation_euler.to_quaternion()
            @ basis.inverted()
        )
        reach += rotation @ (
            rig.data.bones[child].head_local - bone.bone.head_local
        )
    return reach


def _caught(rig: bpy.types.Object, last: int) -> None:
    """Arrest the head at the rim. Let the body load the neck and the arms swing out."""
    hip: bpy.types.PoseBone = rig.pose.bones["Hip"]
    pivot: mathutils.Vector = _reach(rig) + mathutils.Vector(
        (hip.location.x, -hip.location.z, 0.94 + hip.location.y)
    )
    # The wrists swing through before the knees soften. The left shoulder
    # then gives way, with one small rebound under the weight of the torso.
    #   frame  travel  drop   waist chest neck  swing lag curl roll
    for offset, advance, drop, waist, chest, neck, swing, lag, curl, roll in (
        (1, 0.103, 0.003, 23, 9, 10, -34, 3, 5, 1),
        (3, 0.184, 0.002, 22, 8, 14, -30, -5, 0, 6),
        (5, 0.178, 0.004, 22, 8, 13, -17, -8, -6, 5),
        (8, 0.184, 0.006, 22, 8, 12, -3, -5, -5, 2),
        (11, 0.18, 0.007, 22, 8, 9, 2, -2, -4, 1),
        (15, 0.18, 0.008, 21, 8, 8, 1, 1, -6, -2),
        (22, 0.18, 0.009, 20, 8, 6, -5, -10, -6, -4),
        (28, 0.18, 0.016, 16, 8, -2, -15, -16, -6, -14),
        (31, 0.18, 0.018, 15, 8, -3, -12, -14, -7, -15),
        (35, 0.18, 0.017, 16, 9, -1, -4, -4, -7, -13),
        (42, 0.18, 0.02042, 15, 9, -1, -2, -2, -8, -14),
        (49, 0.18, 0.02042, 15, 9, -1, -7, -4, -6, -14),
        (58, 0.18, 0.02042, 15, 9, -1, -4, -3, -7, -14),
        (67, 0.18, 0.02042, 15, 9, -1, -5, -8, -7, -14),
    ):
        # As the shoulders settle, the nape folds under the casing. Keep
        # the knot behind the pane while the helmet tips into the opening.
        # Round the back as the ribs give way, preserving head orientation.
        fold: float = min(11, max(0, offset - 22))
        waist -= fold
        chest += fold
        neck += min(30, offset * 1.5)
        tilt: float = 45 + min(13, offset * 2.6)
        _pose(
            rig,
            last + offset + (5 if 22 <= offset <= 49 else 0),
            waist,
            chest,
            neck,
            tilt - waist - chest - neck,
            swing,
            sway=roll * 1.38,
            turn=22,
            anchor=pivot
            + mathutils.Vector((0.0007 * max(-roll, 0), advance, -drop)),
            lag=lag,
            curl=curl,
        )


def _performance(scene: bpy.types.Scene, rig: bpy.types.Object) -> None:
    """Change the preparation, balance and recovery across the musical phrases."""
    scene.frame_start = 1
    scene.frame_end = 779
    _pose(rig, 1, 0, 0, 0, 0, 0)
    _pose(rig, 23, 0, 0, 0, 0, 0)
    _pose(rig, 40, 1, 0, 2, 4, 0, -1, -6, twist=-5)
    _pose(rig, 56, 1.8, 1, 8, 14, 0, -2.4, -7, twist=-12)
    _pose(rig, 67, 1, 1, 7, 9, 0, -2.7, -4, twist=-12)
    _pose(rig, 81, 0, -2, -2, -5, 0, -1.2, -2, twist=-10)
    _pose(rig, 101, 0, -1, 1, 2, 0, -0.5, 2, twist=-7)
    _pose(rig, 120, 0, -1, -2, -4, 0, 0, 6, twist=-3)
    _pose(rig, 144, 0, -1, -3, -3, 0, 0, 9)
    _pose(rig, 165, 1.4, 0.6, -1, -3, -2, 0.9, 12, lag=2, sink=0.006)
    scene.timeline_markers.new("Release", frame=28)
    scene.timeline_markers.new("Straighten", frame=79)
    # The shoulders lead the loose forearms. A positive lag brings the
    # right wrist forward and lets the left one trail. The last column
    # is knee compression in millimetres.
    #        frame   hip  chest neck head  swing sway turn lag drop
    for frame, hip, chest, neck, head, swing, sway, turn, lag, drop in (
        # Hold the silhouette until the pickup, then load the knees once.
        (180, 1.8, 1, -1, -3, -1, 1, 12, 1, 7),
        (189, 4, 2, 4, 4, -2, -2, 10, -3, 36),
        (196, -3, -3, -3, -4, 8, 0, 7, -3, 19),
        (199, 8, -3, -10, -14, 11, 2, 9, 1, 37),
        (202, 15, 3, -5, 0, -12, 2, 15, 3, 11),
        (203, 19, 6, 1, 4, -21, 1, 19, 4, 4),
        (205, 24, 8, 9, 3, -33, 0, 22, 3, 2),
        (208, 21, 8, -4, -16, -18, -2, 19, 0, 29),
        (215, 14, 6, -4, -12, 4, -6, 13, -11, 41),
        (227, 9, 3, 2, 1, 3, -8, 5, -6, 24),
        (234, 11, 8, 10, 8, -8, -4, 0, -3, 34),
        (249, 10, 7, 9, 12, -6, -1, -3, 1, 28),
        # Second, shorter throw. Hang on the pane, then roll off the left
        # shoulder with the right arm still swinging forward.
        (265, 6, 4, 2, 0, 2, -5, 4, -4, 14),
        (270, 1, -2, 0, -7, 4, -7, 10, -9, 11),
        (273, 15, 0, -5, -4, -3, -6, 13, -12, 23),
        (275, 22, 6, 1, -1, -14, -5, 16, -11, 13),
        (278, 24, 9, 2, 1, -24, -4, 19, -6, 19),
        (281, 22, 9, 5, 5, -13, -1, 22, 2, 27),
        (285, 19, 8, 6, 0, 0, 3, 26, 6, 35),
        (296, 15, 8, 12, 12, -7, 10, 25, 12, 60),
        (307, 17, 7, 11, 13, -8, 8, 17, 5, 51),
        (322, 12, 8, 9, 6, -4, 5, 13, 1, 27),
        # A long, off-axis throw to the right. The hips sink while the
        # chin whips up and the arms continue forward under their own weight.
        (332, 6, 4, 1, 0, 1, 0, 10, -5, 18),
        (340, -2, -6, -7, -9, 10, -6, 5, -8, 6),
        (344, 7, -2, -8, -4, 5, -4, 10, -6, 25),
        (346, 14, 3, 1, 3, -6, 0, 17, -1, 21),
        (347, 18, 6, 6, 6, -18, 2, 22, 4, 15),
        (349, 23, 8, 13, 7, -34, 5, 28, 8, 14),
        (352, 16, 5, 1, -14, -14, 8, 23, 11, 31),
        (358, 5, 2, -10, -16, 14, 13, 6, 9, 26),
        (370, 7, 4, 5, 3, 6, 8, -5, -7, 26),
        (379, 12, 7, 10, 11, -9, 0, 4, -8, 31),
        (399, 10, 7, 9, 8, -3, -3, 12, -5, 26),
        # The left shoulder yields. The answering blow comes from the
        # neck, with no reset of the body between the two.
        (412, 2, 1, -1, -5, 4, -7, 15, -2, 18),
        (417, 14, 4, -5, -8, -1, -8, 16, -7, 33),
        (419, 21, 5, 3, 0, -16, -7, 21, -11, 23),
        (422, 23, 9, 4, 2, -25, -5, 25, -9, 30),
        (427, 18, 9, 3, -8, -6, -3, 25, 3, 46),
        (435, 16, 8, 8, 3, 0, 1, 21, 9, 53),
        (440, 16, 10, 10, 9, -9, 3, 17, 5, 49),
        (450, 11, 6, 5, -3, -4, 1, 15, -1, 32),
        (453, 14, 6, 3, 1, -6, 0, 17, -5, 36),
        (455, 20, 7, 9, 5, -13, 2, 19, -4, 33),
        (457, 23, 9, 14, 9, -28, 4, 20, -3, 33),
        (462, 20, 6, -4, -13, -3, 7, 23, 5, 49),
        (471, 14, 7, 6, 8, -5, 12, 27, 16, 82),
        (484, 16, 10, 10, 11, -10, 8, 14, 7, 77),
        (496, 13, 12, 15, 16, -9, 6, 9, 5, 92),
        (509, 12, 10, 12, 11, -6, -4, 7, -6, 57),
        # Three syncopated blows. The knees buckle further as the
        # backswing shortens. The third sticks before he pulls free.
        (520, 4, 1, -4, -5, 7, -9, 6, -5, 23),
        (524, 9, 1, -5, -8, 4, -8, 11, -9, 38),
        (526, 15, 3, -2, -4, -9, -6, 15, -12, 34),
        (527, 19, 6, 0, -2, -18, -5, 18, -13, 27),
        (529, 24, 8, 3, 1, -31, -3, 20, -11, 28),
        (534, 15, 7, 2, -8, -5, 2, 17, -4, 52),
        (540, 9, 5, -2, -7, 9, 10, 9, 7, 56),
        (548, 14, 8, 9, 12, -6, 9, 13, 6, 54),
        (558, 7, 4, 5, -4, -1, 7, 9, 5, 41),
        (561, 12, 3, 0, -2, -6, 6, 12, 4, 50),
        (563, 20, 6, 7, 4, -16, 5, 15, 3, 41),
        (566, 23, 9, 10, 6, -24, 4, 17, 0, 44),
        (570, 19, 9, -1, -9, -4, 2, 17, -4, 58),
        (578, 15, 11, 7, 9, -9, -5, 10, -14, 86),
        (588, 17, 10, 10, 11, -10, -5, 12, -7, 73),
        (595, 12, 6, 7, 0, -6, -6, 15, -5, 61),
        (597, 16, 6, 5, 3, -8, -6, 16, -5, 57),
        (599, 21, 7, 11, 7, -14, -5, 18, -7, 54),
        (602, 23, 6, 16, 8, -21, -3, 21, -6, 61),
        (607, 22, 9, 13, 8, -13, -2, 22, -3, 76),
        (618, 19, 9, 10, 9, -11, -5, 22, -2, 94),
        (631, 16, 11, 14, 15, -12, -10, 12, -4, 112),
        # An effort to stand. A false start precedes the final pair.
        (649, 7, 3, 3, -3, 4, -11, 4, 6, 74),
        (656, 13, 7, 9, 8, -5, -3, 10, 4, 66),
        (665, 7, 2, -1, -7, 7, 2, 5, 7, 39),
        (669, 11, 2, -5, -8, 1, 5, 11, 8, 51),
        (671, 19, 6, 2, -2, -15, 4, 18, 6, 43),
        (673, 23, 9, 2, 2, -32, 3, 23, 4, 48),
        (678, 19, 9, -4, -12, -4, -1, 17, 0, 63),
        (684, 15, 7, 4, -5, 8, -5, 10, -8, 52),
        (691, 12, 9, 9, 8, -7, -5, 5, -10, 51),
        (699, -2, -4, -4, -10, 9, -3, 3, -6, 11),
        (703, 1, -5, -7, -9, 11, -5, 6, -3, 23),
        (706, 12, 1, -6, -6, -4, -3, 12, -1, 18),
        (707, 17, 4, -2, 1, -18, -1, 17, 1, 9),
    ):
        _pose(
            rig,
            frame,
            hip,
            chest,
            neck,
            head,
            swing,
            sway,
            turn,
            lag=lag,
            sink=drop / 1000,
            twist=-sway,
            curl=min(4, swing / 4),
        )

    # Let the shoulders turn and vary the split between hip, spine and
    # neck. The last two columns place the pelvis in mm so each differently
    # pitched helmet meets the same pane. Return to the first position for
    # the break, where the head becomes the fixed point of the performance.
    #    hip chest neck head turn lean swing lag advance drop
    contacts: tuple[tuple[int, ...], ...] = (
        (24, 9, 9, 3, 22, 0, -28, 4, 42, 0),
        (24, 10, 0, 0, 17, -4, -19, -11, 53, 14),
        (24, 9, 12, 7, 27, 4, -28, 6, 39, 12),
        (23, 10, 4, 3, 24, -6, -22, -10, 51, 24),
        (24, 9, 14, 8, 20, 3, -22, -5, 34, 30),
        (25, 9, 1, 2, 20, -4, -26, -13, 44, 27),
        (24, 9, 10, 6, 16, 5, -20, 3, 45, 37),
        (24, 10, 15, 9, 19, -4, -17, -6, 18, 55),
        (24, 9, 2, 2, 23, 3, -26, 5, 61, 43),
        (24, 9, 9, 3, 22, 0, -31, 2, 42, 0),
    )
    for index, (hit, pose) in enumerate(zip(_HITS, contacts, strict=True)):
        scene.timeline_markers.new(f"Impact {index + 1:02d}", frame=hit)
        hip, chest, neck, head, turn, sway, swing, lag, advance, drop = pose
        _pose(
            rig,
            hit,
            hip,
            chest,
            neck,
            head,
            swing,
            sway,
            turn,
            lag=lag,
            curl=swing / 4 if hit != _HITS[-1] else 0,
            pelvis=(sway * 0.002, advance / 1000, 0.92 - drop / 1000),
        )
    _caught(rig, _HITS[-1])
    scene.timeline_markers.new("Break", frame=_HITS[-1])
    scene.timeline_markers.new("Slack", frame=_HITS[-1] + 42)
    rig.animation_data.action.name = "Sunrise | Impacts and arrest"


def _fractures(scene: bpy.types.Scene, contact: mathutils.Vector) -> None:
    """Catch the blue sky along fine, branching stress lines on the inner pane."""
    rng: random.Random = random.Random(160)
    group: bpy.types.Collection = bpy.data.collections.new("06 | Stress lines")
    scene.collection.children.link(group)
    edge: bpy.types.Material = bpy.data.materials.new("Glass | broken edge")
    edge.diffuse_color = (0.32, 0.70, 0.94, 1)
    shader: bpy.types.Node = edge.node_tree.nodes["Principled BSDF"]
    shader.inputs["Base Color"].default_value = (0.009, 0.028, 0.106, 1)
    shader.inputs["Roughness"].default_value = 0.1
    shader.inputs["Metallic"].default_value = 0.8
    shader.inputs["Emission Color"].default_value = (0.52, 0.69, 0.82, 1)
    glow: bpy.types.NodeSocket = shader.inputs["Emission Strength"]
    for hit in _HITS:
        for delta, strength in ((-1, 0.22), (0, 0.58), (2, 0.32), (5, 0.22)):
            glow.default_value = strength
            glow.keyframe_insert("default_value", frame=hit + delta)
    glass: bpy.types.Object = scene.objects["Glass | 6 mm"]
    for index, frame in enumerate((_HITS[0], _HITS[2], _HITS[5], _HITS[8])):
        cracks: bpy.types.Curve = bpy.data.curves.new("Fracture", "CURVE")
        cracks.dimensions = "3D"
        cracks.bevel_depth = 0.0011
        cracks.bevel_resolution = 0
        cracks.materials.append(edge)
        obj: bpy.types.Object = bpy.data.objects.new(cracks.name, cracks)
        group.objects.link(obj)
        obj.parent = glass
        obj.location = (contact.x, -0.005, contact.z - glass.location.z)
        obj.visible_shadow = False
        obj.cycles.use_motion_blur = False
        for ray in range(5):
            angle: float = math.tau * (ray / 5 + index / 16) + rng.uniform(
                -0.44, 0.44
            )
            offset: mathutils.Vector = mathutils.Vector(
                (rng.gauss(0, 0.019), 0, rng.gauss(-0.005 * index, 0.017))
            )
            count: int = rng.randint(8, 15) + 2 * index
            for branch in range(2):
                spline: bpy.types.Spline = cracks.splines.new("POLY")
                spline.points.add(count)
                for k, point in enumerate(spline.points):
                    if k:
                        a: float = angle + rng.uniform(-0.48, 0.48)
                        offset += mathutils.Vector(
                            (math.cos(a), 0, math.sin(a))
                        ) * rng.uniform(0.008, 0.028)
                    point.co = (*offset, 1)
                    point.radius = (1 - 0.8 * k / count) * (
                        0.48 if branch else 1
                    )
                offset = spline.points[count // 2].co.xyz.copy()
                count //= 2
                angle += rng.choice((-0.81, 0.81))
        for delta, scale in ((-1, 0), (0, 0.88), (2, 1)):
            cracks.bevel_factor_end = scale
            cracks.keyframe_insert("bevel_factor_end", frame=frame + delta)


def _cameras(scene: bpy.types.Scene) -> None:
    """Follow the gesture in profile and keep the first contact and break in view."""
    rear: bpy.types.Object = scene.camera

    def track(
        name: str,
        keys: tuple[
            tuple[int, float, float, float, float, float, float, float], ...
        ],
    ) -> bpy.types.Object:
        """Aim a moving lens at the space between the observer and the pane."""
        cam: bpy.types.Object = rear.copy()
        cam.data = rear.data.copy()
        rear.users_collection[0].objects.link(cam)
        cam.name = "Glass | " + name + " camera"
        cam.data.name = name
        cam.data.shift_y = 0
        cam.data.dof.use_dof = True
        cam.data.dof.aperture_fstop = 2.4
        cam.data.dof.aperture_blades = 8
        for frame, x, y, z, ax, ay, az, mm in keys:
            cam.location = (x, y, z)
            direction: mathutils.Vector = (
                mathutils.Vector((ax, ay, az)) - cam.location
            )
            cam.rotation_euler = direction.to_track_quat("-Z", "Y").to_euler()
            cam.data.dof.focus_distance = direction.length
            cam.data.lens = mm
            cam.keyframe_insert("location", frame=frame)
            cam.keyframe_insert("rotation_euler", frame=frame)
            cam.data.dof.keyframe_insert("focus_distance", frame=frame)
            cam.data.keyframe_insert("lens", frame=frame)
        return cam

    # Match the lift across the insert and portrait. Keep the smoothing
    # hand and knot inside the insert, then let the face fill the frame.
    collar: bpy.types.Object = track(
        "Collar",
        (
            (41, -0.07, -0.038, 1.615, -0.19, -0.51, 1.648, 18.5),
            (54, -0.065, -0.038, 1.616, -0.19, -0.51, 1.648, 18.8),
            (110, -0.12, -0.04, 1.65, -0.19, -0.51, 1.671, 19.2),
            (141, -0.11, -0.04, 1.65, -0.19, -0.51, 1.671, 19.6),
        ),
    )
    collar.data.dof.aperture_fstop = 5.6
    insert: bpy.types.Object = track(
        "Silk",
        (
            (55, -0.035, -0.022, 1.486, -0.18, -0.447, 1.414, 26),
            (79, -0.045, -0.022, 1.48, -0.18, -0.447, 1.434, 25.5),
            (110, -0.065, -0.022, 1.45, -0.18, -0.447, 1.395, 24),
        ),
    )
    insert.data.dof.aperture_fstop = 9
    side: bpy.types.Object = track(
        "Profile",
        (
            (40, 1.67, -1.54, 1.41, -0.22, -0.37, 1.447, 43),
            (77, 1.60, -1.37, 1.47, -0.22, -0.38, 1.514, 44),
            (119, 1.62, -1.44, 1.53, -0.22, -0.34, 1.513, 45),
            (172, 1.75, -1.52, 1.58, -0.22, -0.269, 1.459, 46),
            (205, 1.83, -1.63, 1.58, -0.21, -0.269, 1.437, 46),
            (312, 1.52, -1.37, 1.62, -0.24, -0.27, 1.487, 45),
            (484, 1.42, -1.42, 1.48, -0.24, -0.24, 1.477, 52),
            (618, 1.67, -1.54, 1.57, -0.21, -0.29, 1.497, 49),
        ),
    )
    shoulder: bpy.types.Object = track(
        "Shoulder",
        (
            (302, 1.11, -2.29, 1.73, -0.14, -0.27, 1.527, 57),
            (475, 1.36, -1.93, 1.59, -0.15, -0.285, 1.499, 52),
            (620, 1.45, -1.72, 1.67, -0.15, -0.26, 1.527, 53),
            (695, 1.72, -1.58, 1.63, -0.21, -0.26, 1.462, 49),
        ),
    )
    # From the far side of the glass, see the smile through the spreading stains.
    reverse: bpy.types.Object = track(
        "Through glass",
        (
            (298, -0.742, 1.25, 1.22, -0.182, -0.12, 1.46, 46),
            (346, -0.651, 1.18, 1.29, -0.17, -0.11, 1.50, 45),
            (427, -0.492, 1.09, 1.32, -0.19, -0.09, 1.47, 44),
            (478, -0.39, 1.05, 1.35, -0.18, -0.075, 1.45, 42),
        ),
    )
    # Place the near plane between the city card and the outer glass.
    reverse.data.clip_start = 0.88
    reverse.data.dof.aperture_fstop = 16
    # From the street side the broken lip occludes the shoulders but
    # the face clears the reflecting surface as the glass gives way.
    outside: bpy.types.Object = track(
        "Breakthrough",
        (
            (698, -0.785, 0.755, 1.355, -0.185, -0.155, 1.39, 20.7),
            (708, -0.785, 0.755, 1.355, -0.185, -0.155, 1.38, 20.7),
            (715, -0.785, 0.755, 1.355, -0.185, -0.155, 1.347, 20),
            (742, -0.54, 0.755, 1.27, -0.157, -0.20, 1.213, 14.25),
            (779, -0.54, 0.755, 1.27, -0.157, -0.20, 1.213, 14.25),
        ),
    )
    outside.data.clip_start = 0.04
    outside.data.dof.aperture_fstop = 13
    for frame, mm in ((1, 64), (40, 69), (294, 65), (423, 71), (620, 62)):
        rear.data.lens = mm
        rear.data.keyframe_insert("lens", frame=frame)
    for frame, camera in (
        (1, rear),
        (41, collar),
        (55, insert),
        (110, collar),
        (141, side),
        (305, reverse),
        (478, rear),
        (545, side),
        (625, shoulder),
        (698, outside),
    ):
        scene.timeline_markers.new(
            camera.data.name, frame=frame
        ).camera = camera
    for hit, kick in zip(
        _HITS,
        (0.8, -0.35, 0.62, -0.51, 0.27, 0.65, -0.43, 0.22, -0.72, 1.25),
        strict=True,
    ):
        for cam in (rear, side, shoulder, reverse, outside):
            lens: bpy.types.Camera = cam.data
            for delta, amount in ((-1, 0), (0, 1), (2, -0.35), (5, 0)):
                lens.shift_x = kick * amount * 0.003
                lens.shift_y = (0.096 if cam == rear else 0) + abs(
                    kick
                ) * amount * 0.006
                lens.keyframe_insert("shift_x", frame=hit + delta)
                lens.keyframe_insert("shift_y", frame=hit + delta)


def animate(
    scene: bpy.types.Scene,
    cue: pathlib.Path | None,
    recording: pathlib.Path | None = None,
) -> None:
    """Set the stance from the posed helmet and optionally pack the local music."""
    root: bpy.types.Object = scene.objects["Observer"]
    rig: bpy.types.Object = _rig(root)
    _performance(scene, rig)
    scene.frame_set(_HITS[0])
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    obj: bpy.types.Object = scene.objects["Bob | Hard hat"].evaluated_get(
        graph
    )
    transform: mathutils.Matrix = obj.matrix_world
    contact: mathutils.Vector = max(
        (transform @ v.co for v in obj.data.vertices), key=lambda p: p.y
    )
    pane: bpy.types.Object = scene.objects["Glass | 6 mm"]
    root.location.y += (
        pane.location.y - pane.dimensions.y / 2 - 0.0038 - contact.y
    )
    # Each pitch presents a different point of the helmet to the pane.
    # Solve the final few millimetres with the knees, keeping both feet planted.
    for beat in _HITS[1:-1]:
        scene.frame_set(beat)
        shell: bpy.types.Object = scene.objects[
            "Bob | Hard hat"
        ].evaluated_get(graph)
        depth: float = max(
            (shell.matrix_world @ v.co).y for v in shell.data.vertices
        )
        hip: bpy.types.PoseBone = rig.pose.bones["Hip"]
        hip.location.z += (
            depth - pane.location.y + pane.dimensions.y / 2 + 0.0038
        ) / math.cos(root.rotation_euler.z)
        hip.keyframe_insert("location", frame=beat, group="Hip")
        _legs(rig, beat)
    scene.frame_set(_HITS[0])
    _fractures(scene, contact)
    blood.stain(scene, _HITS, contact)
    breach.break_pane(scene, _HITS[-1], contact)
    _cameras(scene)
    tie.prepare(scene, rig, _arms)
    scene.render.use_motion_blur = True
    scene.render.motion_blur_shutter = 0.27
    foley.add_sound(scene, _HITS, cue, recording)
    scene.frame_set(1)
