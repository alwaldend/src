"""Dress the observer and animate a tie adjustment before the first downbeat."""

import collections.abc
import math

import bpy
import gesture
import mathutils
import observer


def _sew(obj: bpy.types.Object, rig: bpy.types.Object) -> None:
    """Keep the collar and silk in the chest bone's rest coordinates."""
    chest: bpy.types.Bone = rig.data.bones["Chest"]
    bind: mathutils.Matrix = chest.matrix_local.copy()
    bind.translation = chest.tail_local
    obj.parent = rig
    obj.parent_type = "BONE"
    obj.parent_bone = "Chest"
    obj.matrix_parent_inverse = bind.inverted()


def _panel(
    rig: bpy.types.Object,
    name: str,
    mat: bpy.types.Material,
    rows: list[tuple[int, int, int, int, int]],
    side: int = 1,
) -> None:
    """Stitch a curved strip of fabric between two lines of tailoring in mm."""
    verts: list[tuple[float, float, float]] = []
    faces: list[tuple[int, int, int, int]] = []
    for z, a, b, c, d in rows:
        for i in range(9):
            t: float = i / 8
            x: float = side * (a * (1 - t) + c * t)
            y: float = (
                b * (1 - t) + d * t + t * (1 - t) * min(27, (c - a) * 0.17)
            )
            k: int = len(verts)
            if k >= 9 and i:
                faces.append((k - 10, k - 1, k, k - 9))
            verts.append((x / 1000, y / 1000, z / 1000))
    mesh: bpy.types.Mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(verts, [], faces)
    mesh.materials.append(mat)
    mesh.polygons.foreach_set("use_smooth", [True] * len(faces))
    obj: bpy.types.Object = bpy.data.objects.new(name, mesh)
    rig.users_collection[0].objects.link(obj)
    _sew(obj, rig)
    hem: bpy.types.SolidifyModifier = obj.modifiers.new("Hem", "SOLIDIFY")
    hem.thickness = 0.003
    hem.offset = 0
    edge: bpy.types.BevelModifier = obj.modifiers.new("Turned edge", "BEVEL")
    edge.width = 0.0014
    edge.segments = 3

    if name != "Shirt front":
        # A raised roll at the pressed edge catches the grazing light.
        piping: bpy.types.Curve = bpy.data.curves.new("Folded seam", "CURVE")
        piping.dimensions = "3D"
        piping.bevel_depth = 0.00062
        piping.bevel_resolution = 2
        piping.materials.append(mat)
        for column in (0, 8):
            line: bpy.types.Spline = piping.splines.new("POLY")
            line.points.add(len(rows) - 1)
            for point, co in zip(line.points, verts[column::9], strict=True):
                point.co = (co[0], co[1] + 0.0014, co[2], 1)
        seam: bpy.types.Object = bpy.data.objects.new(piping.name, piping)
        rig.users_collection[0].objects.link(seam)
        seam.parent = obj


def _silk() -> bpy.types.Material:
    """Cut the black silk on the bias with a shallow diagonal rib."""
    silk: bpy.types.Material = bpy.data.materials.new("Black silk")
    silk.diffuse_color = (0.007, 0.008, 0.014, 1)
    tree: bpy.types.NodeTree = silk.node_tree
    shader: bpy.types.Node = tree.nodes["Principled BSDF"]
    shader.inputs["Roughness"].default_value = 0.39
    shader.inputs["Sheen Weight"].default_value = 0.17
    coord: bpy.types.Node = tree.nodes.new("ShaderNodeTexCoord")
    across: bpy.types.Node = tree.nodes.new("ShaderNodeVectorMath")
    across.operation = "DOT_PRODUCT"
    # Project onto the fabric face so stripes stay straight around the fold.
    across.inputs[1].default_value = (90, 0, 155)
    tree.links.new(coord.outputs["Object"], across.inputs[0])
    repeat: bpy.types.Node = tree.nodes.new("ShaderNodeMath")
    repeat.operation = "FRACT"
    tree.links.new(across.outputs["Value"], repeat.inputs[0])
    bands: bpy.types.Node = tree.nodes.new("ShaderNodeValToRGB")
    ramp: bpy.types.ColorRamp = bands.color_ramp
    ramp.elements[0].color = (0.002, 0.002, 0.005, 1)
    ramp.elements[1].color = (0.009, 0.011, 0.019, 1)
    tree.links.new(repeat.outputs[0], bands.inputs[0])
    tree.links.new(bands.outputs[0], shader.inputs["Base Color"])
    grain: bpy.types.Node = tree.nodes.new("ShaderNodeTexNoise")
    grain.inputs["Scale"].default_value = 780
    grain.inputs["Detail"].default_value = 1.5
    bump: bpy.types.Node = tree.nodes.new("ShaderNodeBump")
    bump.inputs["Strength"].default_value = 0.32
    bump.inputs["Distance"].default_value = 0.00042
    tree.links.new(coord.outputs["Object"], grain.inputs["Vector"])
    tree.links.new(grain.outputs["Fac"], bump.inputs["Height"])
    tree.links.new(bump.outputs["Normal"], shader.inputs["Normal"])
    return silk


def _pinch(hand: bpy.types.Object, thumb_vertices: set[int]) -> None:
    """Uncurl the fingers on the approach and wrap them around the silk."""
    hand.shape_key_add(name="Rest")
    for name in ("Reach", "Grip", "Opposition"):
        hand.shape_key_add(name=name, from_mix=False)
    reach, hold, thumb_pad = hand.data.shape_keys.key_blocks[1:]
    for vertex, out, grip, pad in zip(
        hand.data.vertices, reach.data, hold.data, thumb_pad.data, strict=True
    ):
        x, y, z = vertex.co * 1000
        # Continue the wrist into the cuff even at the sharpest bend.
        if z > 0:
            cuff: float = min(z / 14, 1)
            for key, delta in (
                (out, (-0.009, 0.026, 0.014)),
                (grip, (-0.022, 0.016, 0.013)),
            ):
                key.co.x *= 1 - 0.25 * cuff
                key.co.y *= 1 - 0.18 * cuff
                key.co += mathutils.Vector(delta) * cuff
            continue
        if -115 < z < -8 and y < 0:
            # Tendons rise as the hand closes. Fade the ridges before the first joint.
            along: float = math.sin(math.pi * (-z - 8) / 107)
            knuckle: float = math.exp(-(((z + 94) / 12) ** 2))
            ridge: float = math.cos(0.30 * (x - 11 - (z + 90) * 0.12))
            relief: float = (
                (0.0016 * along + 0.0028 * knuckle) * (1 + ridge) / 2
            )
            grip.co.y -= relief * min(1, -y / 7)
            out.co.y -= relief * 0.35
        if vertex.index in thumb_vertices:
            thumb: float = min(1.0, max(0, (y + 2) / 26)) * min(
                1.0, max(0.0, (-z - 43) / 60)
            )
            out.co.x += 0.004 * thumb
            grip.co += thumb * mathutils.Vector((-0.018, 0.053, -0.013))
            pad.co.z -= 0.0075 * thumb
            pad.co.x += 0.0015 * thumb
        elif z < -90:
            # Little and ring fingers close farther than the index finger.
            t: float = min(1.0, (-z - 90) / 72)
            flex: float = max(0, min(1, (36 - x) / 54))
            out.co += t * mathutils.Vector((0.00018 * x, -0.022, -0.008))
            grip.co.y += t * (0.012 * flex - 0.003)
            grip.co.z += t * (0.014 * flex)
            out.co.x += t * (0.009 * (1 - 2 * flex))
    # Open around the edge of the knot on the approach and release.
    thumb_pad.slider_min = -2
    for frame, pressure in (
        (56, 0),
        (59, -1.8),
        (60, -1.4),
        (61, -0.65),
        (62, 0),
        (66, 0),
        (72, 0.28),
        (79, 0.92),
        (91, 1),
        (94, 0.94),
        (95, 0.54),
        (96, -0.78),
        (97, -1.65),
        (98, -1.5),
        (102, 0),
    ):
        thumb_pad.value = pressure
        thumb_pad.keyframe_insert("value", frame=frame)
    for frame, opened, closed in (
        (39, 0, 0),
        (49, 1, 0),
        (55, 0.64, 0.36),
        (61, 0, 1),
        (70, 0, 1),
        (79, 0, 1),
        (95, 0, 1),
        (100, 0.60, 0.40),
        (109, 0.75, 0),
        (136, 0, 0),
    ):
        for key, amount in ((reach, opened), (hold, closed)):
            key.value = amount
            key.keyframe_insert("value", frame=frame)


def _loop(
    rig: bpy.types.Object, knot: bpy.types.Object, silk: bpy.types.Material
) -> None:
    """Fold a continuous ribbon under the collar and carry both ends with the wrap."""
    vertices: list[tuple[float, float, float]] = []
    faces: list[tuple[int, int, int, int]] = []
    weights: list[float] = []
    # Each cross section runs from the lower hem to the upper hem.
    front: list[tuple[int, int, int, int, int, int, float]] = [
        (4, 140, 1508, 4, 135, 1522, 1),
        (5, 110, 1514, 6, 106, 1524, 1),
        (15, 97, 1527, 18, 95, 1540, 0.57),
        (37, 92, 1527, 42, 86, 1549, 0.15),
        (53, 65, 1535, 54, 64, 1556, 0),
        (64, 37, 1537, 64, 37, 1558, 0),
        (66, -6, 1537, 66, -6, 1558, 0),
        (48, -32, 1537, 48, -32, 1558, 0),
        (0, -51, 1537, 0, -51, 1558, 0),
    ]
    for side in (-1, 1):
        for x, y, z, u, v, h, weight in front if side < 0 else front[-2::-1]:
            for j in range(5):
                t: float = j / 4
                k: int = len(vertices)
                vertices.append(
                    (
                        side * (x + (u - x) * t) / 1000,
                        (y + (v - y) * t + 4 * t * (1 - t)) / 1000,
                        (z + (h - z) * t) / 1000,
                    )
                )
                weights.append(weight)
                if j and k >= 5:
                    faces.append((k - 6, k - 5, k, k - 1))
    mesh: bpy.types.Mesh = bpy.data.meshes.new("Bias fold")
    mesh.from_pydata(vertices, [], faces)
    mesh.materials.append(silk)
    mesh.polygons.foreach_set("use_smooth", [True] * len(faces))
    band: bpy.types.Object = bpy.data.objects.new("Tie | loop", mesh)
    rig.users_collection[0].objects.link(band)
    _sew(band, rig)
    pinch: bpy.types.VertexGroup = band.vertex_groups.new(name="Wrap")
    for index, influence in enumerate(weights):
        pinch.add([index], influence, "REPLACE")
    hook: bpy.types.HookModifier = band.modifiers.new(
        "Draw through collar", "HOOK"
    )
    hook.object = knot
    hook.vertex_group = pinch.name
    hook.matrix_inverse = mathutils.Matrix.Translation((0, -0.145, -1.491))
    hem: bpy.types.SolidifyModifier = band.modifiers.new(
        "Silk edge", "SOLIDIFY"
    )
    hem.thickness = 0.0016


def _dress(rig: bpy.types.Object) -> bpy.types.Object:
    """Make a white shirt front, two notch lapels and a black silk tie."""
    cotton: bpy.types.Material = bpy.data.materials["Cotton"]
    wool: bpy.types.Material = bpy.data.materials["Midnight wool"]
    _panel(
        rig,
        "Shirt front",
        cotton,
        [
            (1185, -4, 133, 4, 133),
            (1340, -51, 137, 51, 137),
            (1410, -74, 135, 74, 135),
            (1470, -80, 120, 80, 120),
            (1510, -75, 120, 75, 120),
            (1558, -47, 99, 47, 99),
        ],
    )
    facing: bpy.types.Material = cotton.copy()
    facing.name = "Pressed collar"
    facing.node_tree.nodes["Principled BSDF"].inputs[
        "Base Color"
    ].default_value = (0.54, 0.56, 0.59, 1)
    lapel: bpy.types.Material = wool.copy()
    lapel.name = "Pressed wool"
    lapel.node_tree.nodes["Principled BSDF"].inputs[
        "Sheen Weight"
    ].default_value = 0.32
    for side in (-1, 1):
        _panel(
            rig,
            "Notch lapel",
            lapel,
            [
                (1190, 0, 143, 3, 144),
                (1300, 21, 153, 66, 143),
                (1410, 45, 154, 136, 119),
                (1469, 49, 153, 182, 91),
                (1487, 51, 151, 104, 132),
                (1501, 53, 148, 162, 108),
                (1534, 65, 123, 119, 90),
                (1569, 69, 92, 82, 90),
            ],
            side,
        )
        _panel(
            rig,
            "Collar point",
            facing,
            [
                (1468, 44, 156, 45, 156),
                (1514, 21, 152, 49, 146),
                (1535, 11, 143, 59, 135),
                (1547, 0, 138, 63, 130),
                (1566, 5, 126, 68, 112),
                (1590, 42, 102, 65, 92),
            ],
            side,
        )
    # A narrow breast welt and a pressed fold of pocket linen.
    _panel(
        rig,
        "Pocket linen",
        cotton,
        [
            (1352, 114, 125, 172, 87),
            (1360, 114, 124, 172, 87),
            (1368, 118, 122, 172, 87),
            (1374, 167, 91, 171, 87),
        ],
        -1,
    )
    _panel(
        rig,
        "Breast welt",
        wool,
        [
            (1339, 107, 130, 178, 80),
            (1349, 107, 131, 178, 87),
            (1359, 107, 132, 178, 89),
            (1363, 154, 104, 178, 89),
        ],
        -1,
    )
    silk: bpy.types.Material = _silk()

    def fold(z: float, x: float, y: float) -> tuple[float, float, float]:
        """Pinch the blade below the knot and soften the fold toward the tip."""
        amount: float = math.exp(-(((z - 1466) / 43) ** 2))
        return (0, -6.3 * amount * max(0, y) * math.exp(-((x / 0.31) ** 2)), 0)

    blade: bpy.types.Object = observer._part(
        rig,
        "Tie | blade",
        silk,
        [
            (0, 129, 1140, 7, 3),
            (0, 143, 1200, 12, 4),
            (0, 155, 1310, 24, 5),
            (0, 155, 1400, 18, 5),
            (0, 151, 1460, 12, 5),
            (0, 144, 1501, 9, 5),
        ],
        drape=fold,
    )
    _sew(blade, rig)
    knot: bpy.types.Object = observer._part(
        rig,
        "Tie | knot",
        silk,
        [
            (0, 145, 1491, 8, 7),
            (0, 146, 1494, 9, 10),
            (0, 148, 1504, 12, 15),
            (0, 145, 1525, 17, 16),
            (0, 139, 1536, 16, 12),
            (0, 136, 1541, 14, 9),
        ],
    )
    # Press the crossing fold diagonally over the front of the wrap.
    for vertex in knot.data.vertices:
        x, y, z = vertex.co
        if y > 0:
            vertex.co.y -= 0.002 * math.exp(
                -(((z - 0.034 - x * 0.37) / 0.006) ** 2)
            )
        vertex.co.z += 0.09 * x
    _sew(knot, rig)
    _loop(rig, knot, silk)
    return knot


def _reach(
    rig: bpy.types.Object,
    frame: int,
    goal: tuple[float, float, float],
    lift: float,
    twist: float,
    side: str = "Right",
) -> None:
    """Solve the arm triangle with an outward elbow and inward-facing palm."""
    sign: int = 1 if side == "Right" else -1
    shoulder, elbow, wrist = (
        rig.pose.bones[side + " " + joint]
        for joint in ("shoulder", "elbow", "wrist")
    )
    start: mathutils.Vector = shoulder.bone.head_local
    upper: mathutils.Vector = elbow.bone.head_local - start
    lower: mathutils.Vector = wrist.bone.head_local - elbow.bone.head_local
    line: mathutils.Vector = mathutils.Vector(goal) / 1000 - start
    unit: mathutils.Vector = line.normalized()
    pole: mathutils.Vector = mathutils.Vector((sign * 0.42, 0.26, -1))
    direction: mathutils.Vector = (pole - pole.dot(unit) * unit).normalized()
    along: float = (
        line.length_squared + upper.length_squared - lower.length_squared
    ) / (2 * line.length)
    bend: mathutils.Vector = unit * along + direction * math.sqrt(
        max(0, upper.length_squared - along * along)
    )
    hand: bpy.types.Object = bpy.data.objects[side + " hand"]
    palm: mathutils.Quaternion = (
        mathutils.Euler(
            (0, math.radians(lift), math.radians(twist)), "XYZ"
        ).to_quaternion()
        @ mathutils.Euler((0, 0, math.pi)).to_quaternion()
    )
    parent: mathutils.Quaternion = mathutils.Quaternion()
    for bone, orient in (
        (shoulder, upper.rotation_difference(bend)),
        (elbow, lower.rotation_difference(line - bend)),
        (wrist, palm @ hand.rotation_euler.to_quaternion().inverted()),
    ):
        rest: mathutils.Quaternion = bone.bone.matrix_local.to_quaternion()
        q: mathutils.Quaternion = (
            rest.inverted() @ parent.inverted() @ orient @ rest
        )
        q.make_compatible(bone.rotation_quaternion)
        bone.rotation_quaternion = q
        bone.keyframe_insert(
            "rotation_quaternion", frame=frame, group=bone.name
        )
        parent = orient


def prepare(
    scene: bpy.types.Scene,
    rig: bpy.types.Object,
    arms: collections.abc.Callable[
        [bpy.types.Object, int, float, float, float, float], None
    ],
) -> None:
    """Tighten the knot with the right hand and smooth the blade with the left."""
    hits: list[int] = sorted(
        marker.frame
        for marker in scene.timeline_markers
        if marker.name.startswith("Impact")
    )
    gesture.articulate(scene.objects["Left hand"], False, hits)
    right: bpy.types.Object = scene.objects["Right hand"]
    _pinch(right, gesture.articulate(right, True, hits))
    knot: bpy.types.Object = _dress(rig)
    blade: bpy.types.Object = scene.objects["Tie | blade"]
    # Hold the tip against the jacket and draw the upper fold off the shirt.
    blade.shape_key_add(name="Rest")
    tension: bpy.types.ShapeKey = blade.shape_key_add(name="Tension")
    for v in tension.data:
        t: float = min(1.0, v.co.z / 0.32)
        v.co.y += 0.010 * t**3 + 0.003 * math.sin(math.tau * t)
        v.co.x *= 1 - 0.14 * t
    # Slide the pleated end through the knot while the tip stays tucked.
    slack: bpy.types.ShapeKey = blade.shape_key_add(
        name="Slip", from_mix=False
    )
    for vertex in slack.data:
        weight: float = min(1.0, vertex.co.z / 0.36) ** 4
        vertex.co.z -= 0.036 * weight
        vertex.co.y += 0.015 * weight
    blade.location.z += 0.010
    grip: dict[int, mathutils.Vector] = {}
    for frame, dx, dz, lift, angle in (
        (1, 24, -27, 0.83, 7),
        (62, 24, -27, 0.83, 7),
        (67, 26, -34, 1, 11),
        (72, 13, -16, 1, 3),
        (79, -2, 2, 1, -4),
        (87, 0, -3, 1, 2),
        (95, 0, 0, 1, 0),
        (102, -2, -2, 0.15, -3),
        (111, 1, -1, 0.36, 1),
        (125, 0, -1, 0, 0),
    ):
        slack.value = max(0, -dz / 36)
        slack.keyframe_insert("value", frame=frame)
        tension.value = lift
        tension.keyframe_insert("value", frame=frame)
        blade.rotation_euler.y = dx / 352
        blade.keyframe_insert("rotation_euler", frame=frame)
        knot.location = (
            dx / 1000,
            0.140
            - dz / 2400
            + (0.014 + 0.004 * max(0, (dz + 36) / 38)) * lift,
            1.501 + dz / 1000,
        )
        grip[frame] = knot.location.copy() * 1000
        knot.rotation_euler.y = math.radians(angle)
        knot.keyframe_insert("location", frame=frame)
        knot.keyframe_insert("rotation_euler", frame=frame)
    for frame, swing, bend, spread, amount in (
        (1, -9, -12, 0.28, 0),
        (22, -9, -12, 0.28, 0),
        (30, -12, -16, 0.38, 0.41),
        (39, -7, 9, 0.22, 0.96),
        (51, 4, 21, 0.13, 1),
        (135, 3, 13, 0.14, 1),
        (150, 1, 8, 0.12, 1),
    ):
        scene.frame_set(frame)
        arms(rig, frame, swing, bend, spread, amount)
    # Keep one grip path. From contact to release solve the wrist from
    # the pinch position and the changing angle of the palm (millimetres).
    for frame, x, y, z, lift, twist in (
        (44, 271, 198, 913, 70, 32),
        (51, 217, 353, 1207, 127, 14),
        (56, 158, 284, 1384, 117, 6),
        (62, 117, 49.5, -67, 116, -10),
        (67, 118, 49, -67, 116, -10),
        (72, 116, 47, -68, 116, -11),
        (79, 114, 45, -69, 116, -12),
        (87, 114, 46, -69, 115, -11),
        (95, 113, 46, -70, 116, -11),
        (103, 141, 239, 1400, 112, 5),
        (114, 151, 226, 1319, 107, 6),
        (123, 160, 227, 1298, 103, 4),
        (135, 220, 244, 1098, 67, 3),
        (143, 251, 191, 922, 48, -5),
    ):
        if frame in grip:
            x, y, z = grip[frame] + mathutils.Vector((x, y, z))
        _reach(
            rig,
            frame,
            (x, y, z + (10 if 56 <= frame <= 123 else 0)),
            lift,
            twist,
        )

    # Counter the upward tug with the other palm, then brush down the silk.
    for frame, x, y, z, lift, twist in (
        (61, -254, 260, 1000, -72, -28),
        (70, -191, 301, 1180, -113, -10),
        (79, -146, 209, 1285, -109, 4),
        (87, -137, 202, 1310, -106, 6),
        (96, -139, 201, 1270, -101, 6),
        (109, -156, 212, 1170, -94, 1),
        (121, -227, 247, 1010, -58, -9),
    ):
        _reach(rig, frame, (x, y, z), lift, twist, "Left")
