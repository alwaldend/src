"""IBM Bob's enamel face and rain-beaded construction helmet, in millimetres."""

import math
import random

import bpy
import mathutils
import mathutils.bvhtree

_Point = tuple[float, float, float]
_Face = tuple[int, ...]


def _part(
    parent: bpy.types.Object,
    name: str,
    finish: bpy.types.Material,
    points: list[_Point],
    faces: list[_Face],
) -> bpy.types.Object:
    """Keep local dimensions metric so that children follow the entire shell rigidly."""
    mesh: bpy.types.Mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(
        [(x / 1000, y / 1000, z / 1000) for x, y, z in points], [], faces
    )
    mesh.materials.append(finish)
    mesh.polygons.foreach_set("use_smooth", [True] * len(faces))
    obj: bpy.types.Object = bpy.data.objects.new(name, mesh)
    parent.users_collection[0].objects.link(obj)
    obj.parent = parent
    return obj


def _loft(
    parent: bpy.types.Object,
    name: str,
    finish: bpy.types.Material,
    profile: list[_Point],
    power: float = 2,
) -> bpy.types.Object:
    """Join horizontal superellipses. Each section gives height and two radii."""
    steps: int = 96
    points: list[_Point] = []
    faces: list[_Face] = [tuple(reversed(range(steps)))]
    for z, rx, ry in profile:
        for i in range(steps):
            a: float = math.tau * i / steps
            x, y = math.sin(a), -math.cos(a)
            scale: float = (abs(x) ** power + abs(y) ** power) ** (-1 / power)
            k: int = len(points)
            points.append((rx * x * scale, ry * y * scale, z))
            if k >= steps:
                j: int = k + 1 if i + 1 < steps else k + 1 - steps
                faces.append((k - steps, j - steps, j, k))
    faces.append(tuple(range(len(points) - steps, len(points))))
    return _part(parent, name, finish, points, faces)


def _trim(
    parent: bpy.types.Object,
    name: str,
    finish: bpy.types.Material,
    path: list[_Point],
    radius: float,
) -> None:
    """Sweep a round bead with hemispherical ends along the molded detail."""
    curve: bpy.types.Curve = bpy.data.curves.new(name, "CURVE")
    curve.dimensions = "3D"
    curve.bevel_resolution = 4
    curve.bevel_depth = radius / 1000
    curve.use_fill_caps = True
    line: bpy.types.Spline = curve.splines.new("POLY")
    line.points.add(len(path) + 9)
    points: list[mathutils.Vector] = [mathutils.Vector(p) for p in path]
    ends: list[tuple[mathutils.Vector, float]] = []
    for i, adjacent in ((0, 1), (-1, -2)):
        axis: mathutils.Vector = (points[i] - points[adjacent]).normalized()
        for step in range(1, 6):
            a: float = step * math.pi / 10
            ends.append(
                (points[i] + axis * (radius * math.sin(a)), math.cos(a))
            )
    for point, (pos, weight) in zip(
        line.points,
        [*reversed(ends[:5]), *((p, 1) for p in points), *ends[5:]],
        strict=True,
    ):
        point.co = (*(pos / 1000), 1)
        point.radius = weight
    curve.materials.append(finish)
    obj: bpy.types.Object = bpy.data.objects.new(name, curve)
    parent.users_collection[0].objects.link(obj)
    obj.parent = parent


def _lacquer(
    name: str, color: _Point, roughness: float, coat: float
) -> bpy.types.Material:
    material: bpy.types.Material = bpy.data.materials.new(name)
    material.diffuse_color = (*color, 1)
    shader: bpy.types.Node = material.node_tree.nodes["Principled BSDF"]
    shader.inputs["Base Color"].default_value = material.diffuse_color
    shader.inputs["Roughness"].default_value = roughness
    shader.inputs["Coat Weight"].default_value = coat
    shader.inputs["Coat Roughness"].default_value = 0.11
    return material


def _rain(
    shell: bpy.types.Object, water: bpy.types.Material, count: int
) -> None:
    """Seat small convex droplets on the moulding, with a few large beads."""
    surface: mathutils.bvhtree.BVHTree = (
        mathutils.bvhtree.BVHTree.FromPolygons(
            [v.co * 1000 for v in shell.data.vertices],
            [p.vertices[:] for p in shell.data.polygons],
        )
    )
    rng: random.Random = random.Random(count)
    points: list[_Point] = []
    faces: list[_Face] = []
    for _ in range(count):
        a: float = rng.random() * math.tau
        height: float = (
            rng.uniform(0.39, 1.56)
            if shell.name != "Head"
            else rng.uniform(-0.88, 0.42)
        )
        ray: mathutils.Vector = mathutils.Vector(
            (math.sin(a), math.cos(a), height)
        ).normalized()
        pos, normal, _, _ = surface.ray_cast(350 * ray, -ray)
        if pos is None or normal.dot(ray) < 0.32:
            continue
        r: float = 0.33 + 1.62 * rng.random() ** 5
        u: mathutils.Vector = normal.orthogonal().normalized() * r
        v: mathutils.Vector = normal.cross(u)
        base: int = len(points)
        for t, h in ((1.05, -0.17), (0.96, 0.31), (0.61, 0.70)):
            for i in range(8):
                angle: float = i * math.tau / 8
                points.append(
                    tuple(
                        pos
                        + h * r * normal
                        + t * (math.sin(angle) * v + math.cos(angle) * u)
                    )
                )
                k: int = len(points) - 1
                j: int = k + 1 if i < 7 else k - 7
                if k >= base + 8:
                    faces.append((k - 8, j - 8, j, k))
        faces.append(tuple(range(base + 16, base + 24)))
    _part(shell, "Bob | Rain", water, points, faces)


def add_head(root: bpy.types.Object) -> None:
    """Build the characteristic hard hat, button eyes, earpieces and smile."""
    ivory: bpy.types.Material = _lacquer(
        "Porcelain white", (0.79, 0.76, 0.68), 0.29, 0.2
    )
    black: bpy.types.Material = _lacquer(
        "Obsidian", (0.001, 0.0013, 0.0026), 0.12, 0.14
    )
    black.node_tree.nodes["Principled BSDF"].inputs[
        "Specular IOR Level"
    ].default_value = 0.62
    blue: bpy.types.Material = _lacquer(
        "Cobalt enamel", (0.002, 0.016, 0.105), 0.36, 0.18
    )
    enamel: bpy.types.NodeTree = blue.node_tree
    flecks: bpy.types.Node = enamel.nodes.new("ShaderNodeTexNoise")
    flecks.inputs["Scale"].default_value = 66
    flecks.inputs["Detail"].default_value = 3
    grain: bpy.types.Node = enamel.nodes.new("ShaderNodeBump")
    grain.inputs["Strength"].default_value = 0.39
    grain.inputs["Distance"].default_value = 0.0012
    enamel.links.new(flecks.outputs["Fac"], grain.inputs["Height"])
    enamel.links.new(
        grain.outputs["Normal"],
        enamel.nodes["Principled BSDF"].inputs["Normal"],
    )
    porcelain: bpy.types.NodeTree = ivory.node_tree
    pores: bpy.types.Node = porcelain.nodes.new("ShaderNodeTexNoise")
    pores.inputs["Scale"].default_value = 120
    relief: bpy.types.Node = porcelain.nodes.new("ShaderNodeBump")
    relief.inputs["Strength"].default_value = 0.2
    relief.inputs["Distance"].default_value = 0.00045
    porcelain.links.new(pores.outputs["Fac"], relief.inputs["Height"])
    porcelain.links.new(
        relief.outputs["Normal"],
        porcelain.nodes["Principled BSDF"].inputs["Normal"],
    )
    gasket: bpy.types.Material = _lacquer(
        "Charcoal rubber", (0.002, 0.005, 0.011), 0.46, 0.0
    )
    water: bpy.types.Material = _lacquer("Rain", (0.66, 0.85, 1), 0.075, 0)
    inputs: bpy.types.NodeInputs = water.node_tree.nodes[
        "Principled BSDF"
    ].inputs
    inputs["IOR"].default_value = 1.333
    inputs["Transmission Weight"].default_value = 0.92
    head: bpy.types.Object = _loft(
        root,
        "Head",
        ivory,
        [
            (-95, 63, 53),
            (-94, 78, 68),
            (-91, 89, 79),
            (-86, 97, 86),
            (-78, 103, 92),
            (-66, 107, 96),
            (-52, 110, 98),
            (-26, 112, 100),
            (12, 113, 100),
            (46, 112, 99),
            (60, 110, 97),
            (71, 103, 92),
            (78, 91, 79),
            (81, 75, 63),
        ],
        3.12,
    )
    head.location = (0, 0.031, 1.707)
    _loft(
        head,
        "Bob | Collar seal",
        gasket,
        [(-100, 51, 51), (-99, 61, 61), (-95, 63, 63), (-92, 63, 63)],
    )
    for side, sign in (("Left", -1), ("Right", 1)):
        pad: bpy.types.Object = _loft(
            head,
            f"Bob | {side} earpiece",
            ivory,
            [
                (-26, 5, 10),
                (-25, 8, 14),
                (-23, 10, 16),
                (-18, 10, 17),
                (19, 10, 17),
                (23, 9, 16),
                (25, 7, 14),
                (26, 4, 10),
            ],
            4,
        )
        pad.location = (sign * 0.121, 0, -0.015)
        eye: bpy.types.Object = _loft(
            head,
            f"Bob | {side} eye",
            black,
            [
                (-12, 23, 23),
                (-3, 26, 26),
                (0, 26, 26),
                (3, 25.4, 25.4),
                (6, 23, 23),
                (8.6, 18, 18),
                (10.2, 12, 12),
                (11.3, 6, 6),
                (11.6, 1, 1),
            ],
        )
        eye.location = (sign * 0.053, 0.096, 0.001)
        eye.rotation_euler = (-math.pi / 2, 0, -sign * 0.19)
    _trim(
        head,
        "Bob | Smile",
        black,
        [
            (i, 99.9 + 0.006 * i * i / 9, -51 + 0.0068 * i * i)
            for i in range(-30, 31, 2)
        ],
        5.4,
    )
    _loft(
        head,
        "Bob | Liner",
        gasket,
        [
            (38, 114, 106),
            (39, 127, 123),
            (41, 132, 132),
            (46, 133, 132),
            (49, 129, 129),
        ],
        2.3,
    )
    # The projecting lip rolls back into the dome. Its actual surface sets
    # the distance of each strike to the window.
    hat: bpy.types.Object = _loft(
        head,
        "Bob | Hard hat",
        blue,
        [
            (42, 132, 132),
            (43, 137, 139),
            (45, 140, 142),
            (48, 140, 142),
            (51, 138, 140),
            (54, 133, 134),
            (58, 130, 131),
            (60, 130, 131),
            (62, 128, 129),
            (63, 124, 125),
            (70, 124, 125),
            *(
                (
                    70 + 119 * math.sin(i * math.pi / 64),
                    124 * math.cos(i * math.pi / 64),
                    125 * math.cos(i * math.pi / 64),
                )
                for i in range(1, 32)
            ),
        ],
    )
    _loft(
        head,
        "Bob | Hard hat band",
        gasket,
        [(60, 124, 125), (62, 125, 126), (67, 125, 126), (69, 124.5, 125.5)],
    )
    for side, sign in (("Left", -1), ("Right", 1)):
        _trim(
            head,
            f"Bob | {side} helmet channel",
            gasket,
            [
                (
                    sign * 34,
                    119.7 * math.cos(i * math.pi / 80),
                    70 + 113.9 * math.sin(i * math.pi / 80),
                )
                for i in range(5, 76)
            ],
            3.9,
        )
    _rain(hat, water, 740)
    _rain(head, water, 380)
