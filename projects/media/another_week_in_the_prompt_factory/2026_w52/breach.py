"""Open a jagged hole in the pane and scatter glass on the last strike."""

import math
import random

import bpy
import mathutils


def _prism(
    group: bpy.types.Collection,
    name: str,
    outline: list[mathutils.Vector],
    depth: float,
) -> bpy.types.Object:
    """Extrude a counterclockwise front silhouette through the glass."""
    size: int = len(outline)
    faces: list[tuple[int, ...]] = [
        tuple(range(size)),
        tuple(reversed(range(size, size * 2))),
    ]
    for i in range(size):
        j: int = (i + 1) % size
        faces.append((j, i, i + size, j + size))
    mesh: bpy.types.Mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(
        [(v.x, y, v.z) for y in (-depth / 2, depth / 2) for v in outline],
        [],
        faces,
    )
    obj: bpy.types.Object = bpy.data.objects.new(name, mesh)
    group.objects.link(obj)
    obj.visible_shadow = False
    return obj


def _cracks(
    group: bpy.types.Collection,
    rim: list[mathutils.Vector],
    edge: bpy.types.Material,
    rng: random.Random,
) -> bpy.types.Object:
    """Connect long radial splits with incomplete, offset rings of fine cracks."""
    lines: bpy.types.Curve = bpy.data.curves.new("Break lines", "CURVE")
    lines.dimensions = "3D"
    lines.bevel_depth = 0.0025
    lines.bevel_resolution = 0
    lines.materials.append(edge)
    obj: bpy.types.Object = bpy.data.objects.new(lines.name, lines)
    group.objects.link(obj)
    obj.visible_shadow = False
    obj.cycles.use_motion_blur = False

    def trace(points: list[mathutils.Vector], width: float) -> None:
        """Taper a glass edge away from the contact point."""
        spline: bpy.types.Spline = lines.splines.new("POLY")
        spline.points.add(len(points) - 1)
        for i, v in enumerate(points):
            spline.points[i].co = (v.x, -0.0036, v.z, 1)
            spline.points[i].radius = (
                width * rng.uniform(0.72, 1.3) * (1 - i / len(points))
            )

    rays: list[list[mathutils.Vector]] = []
    for i in range(0, len(rim), 3):
        trace([*rim[i : i + 3], rim[(i + 3) % len(rim)]], 1.65)
        path: list[mathutils.Vector] = [rim[i]]
        direction: mathutils.Vector = rim[i].normalized()
        across: mathutils.Vector = mathutils.Vector(
            (-direction.z, 0, direction.x)
        )
        for _ in range(rng.randint(9, 18)):
            step: mathutils.Vector = direction * rng.uniform(0.018, 0.049)
            path.append(path[-1] + step + across * rng.uniform(-0.015, 0.015))
        trace(path, rng.uniform(0.58, 1.21))
        rays.append(path)
        for k in (3, 7):
            trace(
                [
                    path[k],
                    path[k + 1] + across * 0.023,
                    path[k + 2] + across * rng.uniform(0.028, 0.075),
                ],
                0.54,
            )
    for i, ray in enumerate(rays):
        neighbor: list[mathutils.Vector] = rays[i - 1]
        for k in (1, 3, 6):
            if rng.random() < 0.72:
                a: mathutils.Vector = ray[k]
                b: mathutils.Vector = neighbor[k + rng.randint(-1, 1)]
                trace([a, a.lerp(b, 0.44) * rng.uniform(0.89, 1.05), b], 0.65)
    return obj


def _shards(
    group: bpy.types.Collection,
    pane: bpy.types.Object,
    origin: mathutils.Vector,
    rim: list[mathutils.Vector],
    edge: bpy.types.Material,
    frame: int,
    fps: float,
    rng: random.Random,
) -> None:
    """Spin bright-edged slivers ballistically until they leave the shot."""
    face: bpy.types.Material = pane.active_material.copy()
    face.name = "Glass | splinter"
    shader: bpy.types.Node = face.node_tree.nodes["Principled BSDF"]
    shader.inputs["Base Color"].default_value = (0.31, 0.71, 1, 1)
    shader.inputs["Transmission Weight"].default_value = 0.66
    # Tile the missing section exactly. Each radial cell has an inner
    # triangle and an outer flake sharing the same two fracture vertices.
    centre: mathutils.Vector = mathutils.Vector((0, 0, 0.038))
    inner: list[mathutils.Vector] = [
        centre.lerp(v, rng.uniform(0.31, 0.63)) for v in rim
    ]
    for i, point in enumerate(rim):
        j: int = (i + 1) % len(rim)
        for core, outline in (
            (True, [centre, inner[i], inner[j]]),
            (False, [inner[i], point, rim[j], inner[j]]),
        ):
            pivot: mathutils.Vector = sum(outline, mathutils.Vector()) / len(
                outline
            )
            shard: bpy.types.Object = _prism(
                group,
                "Core fragment" if core else "Rim fragment",
                [v - pivot for v in outline],
                pane.dimensions.y,
            )
            shard.data.materials.append(face)
            shard.data.materials.append(edge)
            for side in shard.data.polygons[2:]:
                side.material_index = 1
            shard.parent = pane
            # The crown punches the centre out first. The perimeter peels
            # away with a lower radial speed and a wider spread of angles.
            velocity: mathutils.Vector = (
                pivot - centre
            ).normalized() * rng.uniform(1.1, 3.8)
            velocity.y = (
                rng.uniform(3.2, 5.2) if core else rng.uniform(2.6, 4.0)
            )
            spin: mathutils.Vector = mathutils.Vector(
                [rng.uniform(-20, 20) for _ in range(3)]
            )
            for delta, hidden in ((0, True), (1, False), (24, True)):
                shard.hide_render = hidden
                shard.hide_viewport = hidden
                shard.keyframe_insert("hide_render", frame=frame + delta)
                shard.keyframe_insert("hide_viewport", frame=frame + delta)
            for step in (0, 1, 2, 3, 5, 8, 12, 17, 24):
                # The outer teeth resist the impulse longer than the centre.
                # A few chips cling to the upper edge before falling loose.
                delay: float = 0 if core else (i % 5) * 0.35
                if not core and pivot.z > 0.10 and i % 4 == 0:
                    delay = 5 + i % 8
                t: float = max(0, step - delay) / fps
                shard.location = origin + pivot + velocity * t
                if delay >= 5:
                    shard.location = origin + pivot + velocity * (0.25 * t)
                shard.location.z -= 4.905 * t * t
                shard.rotation_euler = spin * t
                shard.keyframe_insert("location", frame=frame + step)
                shard.keyframe_insert("rotation_euler", frame=frame + step)


def _clip_marks(pane: bpy.types.Object, frame: int) -> None:
    """Keep only the parts of each stroke that still have glass beneath them."""
    # The marks run along the inner face of the glass, in local XZ planes.
    # Sample the actual pane after the cut so a changed opening, a growing
    # rivulet or an expanding splash cannot leave a stroke over empty space.
    tree: bpy.types.GeometryNodeTree = bpy.data.node_groups.new(
        "Surviving glass", "GeometryNodeTree"
    )
    for direction in ("INPUT", "OUTPUT"):
        tree.interface.new_socket(
            name="Geometry", in_out=direction, socket_type="NodeSocketGeometry"
        )
    source: bpy.types.Node = tree.nodes.new("NodeGroupInput")
    source.location = (-250, 140)
    glass: bpy.types.Node = tree.nodes.new("GeometryNodeObjectInfo")
    glass.location = (-500, -40)
    glass.transform_space = "RELATIVE"
    glass.inputs["Object"].default_value = pane
    ray: bpy.types.Node = tree.nodes.new("GeometryNodeRaycast")
    ray.location = (-250, -40)
    ray.inputs["Ray Direction"].default_value = (0, 1, 0)
    missing: bpy.types.Node = tree.nodes.new("FunctionNodeBooleanMath")
    missing.location = (-10, -40)
    missing.operation = "NOT"
    clip: bpy.types.Node = tree.nodes.new("GeometryNodeDeleteGeometry")
    clip.location = (190, 140)
    clip.domain = "POINT"
    out: bpy.types.Node = tree.nodes.new("NodeGroupOutput")
    out.location = (420, 140)
    tree.links.new(glass.outputs["Geometry"], ray.inputs["Target Geometry"])
    tree.links.new(ray.outputs["Is Hit"], missing.inputs[0])
    tree.links.new(missing.outputs[0], clip.inputs["Selection"])
    tree.links.new(source.outputs[0], clip.inputs["Geometry"])
    tree.links.new(clip.outputs["Geometry"], out.inputs[0])
    for obj in pane.children:
        if not obj.name.startswith(("Fracture", "Drips", "Impact spray")):
            continue
        modifier: bpy.types.NodesModifier = obj.modifiers.new(
            tree.name, "NODES"
        )
        modifier.node_group = tree
        for key, active in ((frame - 1, False), (frame, True)):
            modifier.show_viewport = active
            modifier.show_render = active
            modifier.keyframe_insert("show_viewport", frame=key)
            modifier.keyframe_insert("show_render", frame=key)


def break_pane(
    scene: bpy.types.Scene, last: int, contact: mathutils.Vector
) -> None:
    """Cut through the existing glass on impact, retaining its earlier surface."""
    pane: bpy.types.Object = scene.objects["Glass | 6 mm"]
    group: bpy.types.Collection = bpy.data.collections.new(
        "08 | Shattered glass"
    )
    scene.collection.children.link(group)
    origin: mathutils.Vector = (
        mathutils.Vector((contact.x, 0, contact.z - 0.038)) - pane.location
    )
    rng: random.Random = random.Random(168)
    rim: list[mathutils.Vector] = []
    for i in range(60):
        angle: float = math.tau * (i + rng.uniform(-0.38, 0.38)) / 60
        # Leave clearance along the path of the turned brim and right
        # ear cap. Preserve the lower tooth that catches the casing.
        sweep: float = max(0, math.cos(angle)) ** 4 * min(
            1, max(0, 2 + 3 * math.sin(angle))
        )
        rim.append(
            mathutils.Vector(
                (
                    (0.16 + 0.014 * sweep) * math.cos(angle),
                    0,
                    0.18 * math.sin(angle),
                )
            )
            * rng.uniform(0.93, 1.29)
        )
    cutter: bpy.types.Object = _prism(group, "Impact opening", rim, 0.04)
    cutter.parent = pane
    cutter.location = origin
    cutter.hide_render = True
    cutter.hide_set(True)
    cut: bpy.types.BooleanModifier = pane.modifiers.new(
        "Impact opening", "BOOLEAN"
    )
    cut.object = cutter
    cut.operation = "DIFFERENCE"
    pane.cycles.use_motion_blur = False
    edge: bpy.types.Material = bpy.data.materials["Glass | broken edge"].copy()
    edge.name = "Glass | fractured facets"
    edge.node_tree.animation_data_clear()
    shader: bpy.types.Node = edge.node_tree.nodes["Principled BSDF"]
    glow: bpy.types.NodeSocket = shader.inputs["Emission Strength"]
    shade: bpy.types.Material = edge.copy()
    shade.name = "Glass | reverse edges"
    shade.node_tree.nodes["Principled BSDF"].inputs[
        "Emission Strength"
    ].default_value = 0
    for delta, strength in ((0, 0.38), (1, 0.84), (4, 0.36), (11, 0.19)):
        glow.default_value = strength
        glow.keyframe_insert("default_value", frame=last + delta)
    lines: bpy.types.Object = _cracks(group, rim, edge, rng)
    lines.parent = pane
    lines.location = origin
    # A thin dark lip keeps the reflective cut legible over the bright sky.
    lip: bpy.types.Object = bpy.data.objects.new("Reverse edges", lines.data)
    group.objects.link(lip)
    lip.material_slots[0].link = "OBJECT"
    lip.material_slots[0].material = shade
    lip.parent = lines
    lip.location = (0.0025, 0.0007, -0.0025)
    lip.visible_shadow = False
    lip.cycles.use_motion_blur = False
    for frame, active in ((last, False), (last + 1, True)):
        cut.show_viewport = active
        cut.show_render = active
        cut.keyframe_insert("show_viewport", frame=frame)
        cut.keyframe_insert("show_render", frame=frame)
    for delta, extent in ((-1, 0), (0, 0.22), (1, 0.51), (3, 0.93), (5, 1)):
        lines.data.bevel_factor_end = extent
        lines.data.keyframe_insert("bevel_factor_end", frame=last + delta)
    # Dent the shell above the rolled edge. The brim remains the contact
    # surface. A shallow crease stays visible after the initial compression.
    hat: bpy.types.Object = scene.objects["Bob | Hard hat"]
    hat.shape_key_add(name="Undamaged")
    dent: bpy.types.ShapeKey = hat.shape_key_add(name="Crushed crown")
    for vertex in dent.data:
        x, y, z = vertex.co
        depth: float = math.exp(
            -(((x - 0.067) / 0.034) ** 2 + ((z - 0.145) / 0.021) ** 2)
        )
        if y > 0:
            vertex.co.z -= 0.016 * depth
            vertex.co.y -= 0.014 * depth
    for delta, amount in ((0, 0), (2, 1), (6, 0.72)):
        dent.value = amount
        dent.keyframe_insert("value", frame=last + delta)
    _clip_marks(pane, last + 1)
    _shards(group, pane, origin, rim, edge, last, scene.render.fps, rng)
