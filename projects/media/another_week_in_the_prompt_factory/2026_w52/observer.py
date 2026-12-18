"""Model the standing observer for the Sunrise window builder."""

import collections.abc
import math
import pathlib

import bpy
import gesture
import mathutils
import portrait

_Section = tuple[float, float, float, float, float]
"""Centre XYZ and two radii in millimetres, relative to the stance."""


_Drape = collections.abc.Callable[
    [float, float, float], tuple[float, float, float]
]
"""Offset the section in width, depth and height for local cloth folds."""


def _part(
    root: bpy.types.Object,
    name: str,
    material: bpy.types.Material,
    rings: list[_Section],
    *,
    bend: bool = False,
    drape: _Drape | None = None,
) -> bpy.types.Object:
    """Loft cloth or leather around a vertical axis or the path of a sleeve."""
    if drape:
        # Round the path before sampling folds so the weave flows through bends.
        for _ in range(3):
            rings = [
                rings[0],
                *(
                    tuple(
                        (1 - t) * a + t * b
                        for a, b in zip(start, end, strict=True)
                    )
                    for start, end in zip(rings, rings[1:], strict=False)
                    for t in (0.25, 0.75)
                ),
                rings[-1],
            ]
        # Sample long panels finely enough to resolve creases between fittings.
        sections: list[_Section] = []
        for start, end in zip(rings, rings[1:], strict=False):
            steps: int = max(1, math.ceil(abs(end[2] - start[2]) / 7))
            for step in range(steps):
                sections.append(
                    tuple(
                        a + (b - a) * step / steps
                        for a, b in zip(start, end, strict=True)
                    )
                )
        rings = [*sections, rings[-1]]
    points: list[mathutils.Vector] = [mathutils.Vector(r[:3]) for r in rings]
    verts: list[mathutils.Vector] = []
    faces: list[tuple[int, ...]] = []
    n: int = 80 if drape else 24
    for i, (_, _, _, width, depth) in enumerate(rings):
        across: mathutils.Vector = mathutils.Vector((1, 0, 0))
        back: mathutils.Vector = mathutils.Vector((0, 1, 0))
        if bend:
            tangent: mathutils.Vector = (
                points[min(i + 2, len(points) - 1)] - points[max(i - 2, 0)]
            )
            across = back.cross(tangent).normalized()
            back = tangent.cross(across).normalized()
        for j in range(n):
            angle: float = math.tau * j / n
            a1: float = math.cos(angle)
            a2: float = math.sin(angle)
            dx, dy, dz = drape(points[i].z, a1, a2) if drape else (0, 0, 0)
            verts.append(
                (
                    points[i]
                    - points[0]
                    + (width * a1 + dx) * across
                    + (depth * a2 + dy) * back
                    + mathutils.Vector((0, 0, dz))
                )
                / 1000
            )
            if i:
                a: int = i * n + j
                b: int = i * n + (j + 1) % n
                faces.append((a - n, b - n, b, a))
    faces.extend(
        (tuple(reversed(range(n))), tuple(range(len(verts) - n, len(verts))))
    )
    mesh: bpy.types.Mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(verts, [], faces)
    if drape:
        # Wrap chalk stripes around the cloth so they bend with the sleeve.
        uv: bpy.types.MeshUVLoopLayer = mesh.uv_layers.new()
        count: int = 80 if drape is _coat else 32 if bend else 40
        for i in range(len(faces) - 2):
            start_u: float = (i % n) * count / n
            end_u: float = (i % n + 1) * count / n
            for j, u in enumerate((start_u, end_u, end_u, start_u)):
                uv.data[4 * i + j].uv = (u, 0)
    mesh.materials.append(material)
    mesh.polygons.foreach_set("use_smooth", [True] * len(faces))
    obj: bpy.types.Object = bpy.data.objects.new(name, mesh)
    root.users_collection[0].objects.link(obj)
    obj.parent = root
    obj.location = points[0] / 1000
    smooth: bpy.types.SubsurfModifier = obj.modifiers.new("Contour", "SUBSURF")
    smooth.levels = 1
    smooth.render_levels = 1 if drape else 2
    return obj


def _ridge(t: float) -> float:
    """Round a single ridge with a narrow, soft falloff to either side."""
    return math.exp(-t * t)


def _coat(z: float, x: float, y: float) -> tuple[float, float, float]:
    """Shape the back seam, shoulder blades, waist drag lines and double vents."""
    side: float = abs(x)
    back: float = max(0, -y)
    seam: float = 4.5 * _ridge(x / 0.042)
    blade: float = 10 * _ridge((side - 0.47) / 0.31) * _ridge((z - 1375) / 106)
    vent: float = _ridge((side - 0.555) / 0.05) * min(9, max(0, (998 - z) / 9))
    fold: float = (
        4.8 * math.sin(13 * side + 0.009 * z) * _ridge((z - 916) / 139)
    )
    fold += (
        6
        * math.sin(17 * side - 0.009 * z)
        * _ridge((side - 0.66) / 0.27)
        * _ridge((z - 1307) / 156)
    )
    fold += (
        5.5
        * math.sin(0.089 * z + 5 * side + 2.3 * x)
        * _ridge((z - 1132 + 52 * side) / 72)
    )
    shoulder: float = _ridge((z - 1444) / 96)
    return (
        x * (13 * shoulder + fold * 0.69),
        back * (seam + vent - blade - fold - (35 + 26 * shoulder) * x * x),
        -side * side * (3 * shoulder + 2) + 8 * x + 3 * math.sin(6 * x),
    )


def _suit(
    root: bpy.types.Object, wool: bpy.types.Material, shirt: bpy.types.Material
) -> None:
    """Fit the coat across the shoulders and fold the collar over the stand."""
    _part(
        root,
        "Jacket",
        wool,
        [
            (0, 0, 803, 199, 139),
            (0, 0, 805, 202, 142),
            (0, 0, 810, 202, 141),
            (0, -2, 845, 200, 141),
            (0, -2, 922, 196, 137),
            (2, -2, 984, 190, 133),
            (3, 1, 1024, 180, 131),
            (4, 1, 1074, 169, 123),
            (4, 2, 1092, 168, 122),
            (4, 3, 1115, 168, 121),
            (5, 4, 1135, 168, 122),
            (5, 4, 1152, 169, 123),
            (5, 4, 1171, 170, 123),
            (5, 4, 1192, 173, 124),
            (4, 4, 1211, 176, 125),
            (4, 3, 1240, 182, 128),
            (3, 2, 1280, 190, 131),
            (2, 0, 1320, 198, 134),
            (2, 1, 1360, 202, 136),
            (1, 3, 1392, 205, 136),
            (0, 4, 1431, 208, 129),
            (0, 7, 1463, 213, 122),
            (0, 8, 1485, 214, 106),
            (0, 10, 1499, 222, 96),
            (0, 11, 1511, 222, 88),
            (0, 13, 1519, 209, 86),
            (0, 13, 1528, 121, 81),
            (0, 14, 1541, 82, 73),
        ],
        drape=_coat,
    )
    shirt_band: bpy.types.Object = _part(
        root,
        "Shirt collar",
        shirt,
        [
            (0, 16, 1527, 81, 79),
            (0, 16, 1599, 76, 74),
            (0, 16, 1600, 76, 74),
            (0, 16, 1601, 74, 72),
            (0, 16, 1599, 72, 70),
            (0, 16, 1558, 73, 71),
        ],
    )
    collar: bpy.types.Object = _part(
        root,
        "Jacket collar",
        wool,
        [
            (0, 13, 1510, 123, 107),
            (0, 13, 1512, 127, 108),
            (0, 13, 1518, 122, 105),
            (0, 15, 1551, 90, 84),
            (0, 15, 1559, 87, 83),
            (0, 15, 1560, 85, 81),
            (0, 15, 1559, 80, 78),
            (0, 15, 1540, 79, 77),
        ],
    )
    for band in (shirt_band, collar):
        band.rotation_euler = (-0.1, -0.052, 0)


def _trouser(z: float, x: float, y: float) -> tuple[float, float, float]:
    """Press each leg and bunch excess fabric across the knee and the instep."""
    ankle: float = _ridge((z - 145) / 63)
    knee: float = _ridge((z - 505) / 78)
    ripple: float = math.sin(0.093 * z + 2.2 * x - 1.6 * y)
    crease: float = 7 * _ridge(x / 0.095)
    fold: float = (ripple * 5 + 2.6 * math.sin(7 * x + y)) * ankle
    fold += (3.2 * math.sin(0.084 * z - 4.1 * x + y) + 1.2 * ripple) * knee
    fold += 2.4 * math.cos(10 * x + z * 0.004) * _ridge((z - 704) / 109)
    return (
        x * fold,
        y * (crease + fold),
        10 * (ankle + knee) * x + 10 * y * ankle,
    )


def _legs(
    root: bpy.types.Object,
    wool: bpy.types.Material,
    leather: bpy.types.Material,
) -> None:
    """Set one foot slightly back and break each trouser hem over the shoe."""
    for side, s in (("Left", -1), ("Right", 1)):
        x: int = -144 if s < 0 else 106
        y: int = -36 if s < 0 else 38
        sole: bpy.types.Object = _part(
            root,
            side + " sole",
            leather,
            [
                (x + s * 14, y + 60, 0, 64, 158),
                (x + s * 14, y + 60, 1, 66, 159),
                (x + s * 14, y + 60, 19, 66, 159),
                (x + s * 14, y + 60, 23, 64, 156),
            ],
        )
        shoe: bpy.types.Object = _part(
            root,
            side + " Oxford",
            leather,
            [
                (x + s * 14, y + 60, 17, 64, 156),
                (x + s * 14, y + 60, 48, 64, 154),
                (x + s * 14, y + 54, 65, 63, 146),
                (x + s * 7, y + 13, 87, 52, 86),
                (x, y, 108, 48, 62),
                (x, y, 125, 45, 54),
            ],
        )
        sole.rotation_euler.z = shoe.rotation_euler.z = -s * 0.21
        _part(
            root,
            side + " trouser leg",
            wool,
            [
                (x, y, 73, 65, 87),
                (x, y, 79, 69, 89),
                (x + s * 5, y, 109, 72, 89),
                (x + s * 7, y + 8, 137, 64, 77),
                (x + s * 2, y + 5, 158, 70, 81),
                (x - s * 2, y, 178, 62, 78),
                (x - s * 5, y, 228, 63, 81),
                (x - s * 13, y + 1, 388, 71, 84),
                (x - s * 16, y + 5, 446, 69, 82),
                (x - s * 17, y + 6, 474, 67, 81),
                (x - s * 18, y + 8, 488, 69, 82),
                (x - s * 18, y + 9, 511, 71, 82),
                (x - s * 18, y + 10, 530, 72, 83),
                (s * 106, y * 0.6 + 10, 568, 73, 85),
                (s * 103, y * 0.5 + 7, 636, 80, 96),
                (s * 96, 2, 752, 88, 103),
                (s * 91, 5, 827, 91, 104),
                (s * 90, 2, 974, 89, 96),
            ],
            drape=_trouser,
        )


def _sleeve(z: float, x: float, y: float) -> tuple[float, float, float]:
    """Fan folds out from the inside of a bent elbow and soften the sleeve head."""
    elbow: float = _ridge((z - 1218) / 84)
    sleeve: float = _ridge((z - 1316) / 172)
    crease: float = (
        4.1
        * elbow
        * math.sin(0.126 * z + 3.6 * x - 2.2 * y + math.sin(3 * x + z * 0.017))
    )
    crease += 3.1 * sleeve * math.sin(8 * x + y + z * 0.014)
    return (x * crease, y * crease, 6 * elbow * x)


def _arms(
    root: bpy.types.Object,
    wool: bpy.types.Material,
    shirt: bpy.types.Material,
    leather: bpy.types.Material,
) -> None:
    """Follow the folded forearms and expose a narrow band of white cuff."""
    for side, s in (("Left", -1), ("Right", 1)):
        wrist: mathutils.Vector = mathutils.Vector(gesture.WRISTS[side]) * 1000
        elbow: mathutils.Vector = mathutils.Vector((s * 275, -182, 1184))
        up: mathutils.Vector = (elbow - wrist).normalized()
        rings: list[_Section] = [
            (s * 193, 3, 1472, 23, 44),
            (s * 196, 2, 1468, 36, 55),
            (s * 201, -3, 1458, 46, 67),
            (s * 202, -7, 1444, 51, 72),
            (s * 205, -15, 1420, 54, 76),
            (s * 210, -30, 1391, 57, 78),
            (s * 217, -45, 1352, 57, 76),
            (s * 229, -67, 1315, 56, 73),
        ]
        # A continuous turn keeps the cloth from folding through the inner elbow.
        upper: mathutils.Vector = mathutils.Vector(rings[-1][:3])
        lower: mathutils.Vector = wrist + up * 142
        for i in range(1, 13):
            t: float = i / 12
            center: mathutils.Vector = (
                (1 - t) ** 2 * upper + 2 * t * (1 - t) * elbow + t * t * lower
            )
            rings.append((*tuple(center), 55 - 2 * t, 73 - 22 * t))
        for distance, radius in ((87, 47), (26, 45), (17, 45), (16, 44)):
            rings.append((*tuple(wrist + up * distance), radius, radius - 3))
        _part(
            root,
            side + " sleeve",
            wool,
            [
                (x, y, z + s * 8 * _ridge((z - 1460) / 120), w, d)
                for x, y, z, w, d in rings
            ],
            bend=True,
            drape=_sleeve,
        )
        _part(
            root,
            side + " cuff",
            shirt,
            [(*tuple(wrist + up * d), 40, 34) for d in (51, 18, 2, 0)],
            bend=True,
        )
        for i in range(4):
            center = wrist + up * (32 + 14 * i)
            x, y, z = center + mathutils.Vector((s * 13, -41 - i * 0.64, -11))
            _part(
                root,
                side + " horn button",
                leather,
                [
                    (x, y - 2, z - 6, 1, 1),
                    (x, y - 2, z - 5, 6, 2.4),
                    (x, y - 2, z + 5, 6, 2.4),
                    (x, y - 2, z + 6, 1, 1),
                ],
            )


def _weave(wool: bpy.types.Material) -> None:
    """Keep the textile grain at the same scale on trousers and coat."""
    tree: bpy.types.NodeTree = wool.node_tree
    shader: bpy.types.ShaderNodeBsdfPrincipled = tree.nodes["Principled BSDF"]
    shader.inputs["Sheen Weight"].default_value = 0.054
    shader.inputs["Specular IOR Level"].default_value = 0.13
    coord: bpy.types.ShaderNodeTexCoord = tree.nodes.new("ShaderNodeTexCoord")
    coord.location = (-1100, 0)
    yarn: bpy.types.ShaderNodeTexNoise = tree.nodes.new("ShaderNodeTexNoise")
    yarn.location = (-880, -170)
    yarn.inputs["Scale"].default_value = 430
    yarn.inputs["Detail"].default_value = 2
    bump: bpy.types.ShaderNodeBump = tree.nodes.new("ShaderNodeBump")
    bump.location = (-535, -240)
    bump.inputs["Strength"].default_value = 0.24
    bump.inputs["Distance"].default_value = 0.00055
    tree.links.new(coord.outputs["Object"], yarn.inputs["Vector"])
    tree.links.new(yarn.outputs["Fac"], bump.inputs["Height"])
    tree.links.new(bump.outputs["Normal"], shader.inputs["Normal"])
    wave: bpy.types.Node = tree.nodes.new("ShaderNodeTexWave")
    wave.location = (-880, 270)
    wave.inputs["Scale"].default_value = math.tau / 20
    thread: bpy.types.Node = tree.nodes.new("ShaderNodeValToRGB")
    thread.location = (-630, 260)
    base: bpy.types.NodeSocketColor = shader.inputs["Base Color"]
    for stop, tone, fraction in zip(
        thread.color_ramp.elements, (1, 1.88), (0.938, 0.999), strict=True
    ):
        stop.position = fraction
        stop.color = (*(c * tone for c in base.default_value[:3]), 1)
    tree.links.new(coord.outputs["UV"], wave.inputs["Vector"])
    tree.links.new(wave.outputs["Fac"], thread.inputs[0])
    tree.links.new(thread.outputs[0], shader.inputs["Base Color"])


def add_observer(
    group: bpy.types.Collection,
    library: pathlib.Path,
    wool: bpy.types.Material,
    shirt: bpy.types.Material,
    gloves: bpy.types.Material,
    leather: bpy.types.Material,
) -> None:
    """Give the window builder a single control at floor level for the whole pose."""
    root: bpy.types.Object = bpy.data.objects.new("Observer", None)
    group.objects.link(root)
    root.location = (-0.222, -0.84, 0)
    root.rotation_euler.z = math.radians(-7)
    root.empty_display_size = 0.3
    _part(
        root,
        "Neck",
        gloves,
        [
            (0, 17, 1530, 57, 57),
            (0, 18, 1560, 57, 57),
            (0, 25, 1614, 55, 55),
            (0, 28, 1650, 52, 52),
        ],
    )
    _weave(wool)
    _suit(root, wool, shirt)
    _legs(root, wool, leather)
    _arms(root, wool, shirt, leather)
    gesture.add_hands(root, library, gloves)
    portrait.add_head(root)
