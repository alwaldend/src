"""Animate blood adhering to the window and suit and spraying into the room."""

import collections.abc
import math
import random

import bpy
import mathutils
import mathutils.bvhtree

_Point = tuple[float, float, float, float]
"""Horizontal offset, depth, height and strand radius in millimetres."""


def _blood(name: str, red: float, transmission: float) -> bpy.types.Material:
    """Let more sky through the fine spray than the thick, dark clots."""
    material: bpy.types.Material = bpy.data.materials.new(name)
    color: tuple[float, float, float, float] = (
        red,
        red * 0.013,
        red * 0.067,
        1,
    )
    material.diffuse_color = color
    surface: bpy.types.Node = material.node_tree.nodes["Principled BSDF"]
    surface.inputs["Base Color"].default_value = color
    surface.inputs["Roughness"].default_value = 0.22
    surface.inputs["Coat Weight"].default_value = 0.38
    surface.inputs["Emission Color"].default_value = color
    surface.inputs["Emission Strength"].default_value = 0.42
    if transmission:
        # Filter skylight through the thin stain without stochastic alpha cutouts.
        tree: bpy.types.NodeTree = material.node_tree
        light: bpy.types.Node = tree.nodes.new("ShaderNodeBsdfTransparent")
        light.location = (10, 390)
        light.inputs[0].default_value = (transmission, 0.035, 0.065, 1)
        blend: bpy.types.Node = tree.nodes.new("ShaderNodeAddShader")
        blend.location = (310, 120)
        output: bpy.types.Node = tree.nodes["Material Output"]
        output.location = (560, 100)
        tree.links.new(light.outputs[0], blend.inputs[0])
        tree.links.new(surface.outputs[0], blend.inputs[1])
        tree.links.new(blend.outputs[0], output.inputs["Surface"])
    return material


def _stroke(layer: bpy.types.Curve, material: int, path: list[_Point]) -> None:
    """Form a rounded rivulet with a variable cross section."""
    stroke: bpy.types.Spline = layer.splines.new("POLY")
    stroke.material_index = material
    stroke.points.add(len(path) - 1)
    stroke.use_smooth = True
    for point, (x, y, z, width) in zip(stroke.points, path, strict=True):
        point.co = (x, y, z, 1)
        point.radius = width


def _smear(
    layer: bpy.types.Curve, rng: random.Random, pressure: float
) -> tuple[float, float]:
    """Draw parallel tracks where the helmet drags the deposit down the pane."""
    # The film breaks up at the edges. A few denser folds gather along
    # one side of the wipe and feed a run below the point of contact.
    lean: float = rng.uniform(-57, 57) * pressure
    drop: float = rng.uniform(62, 150) * pressure * max(1, 1.65 * pressure)
    start: float = rng.uniform(19, 50) * pressure
    offset: float = rng.uniform(-15, 15) * pressure
    for strand in range(-9, 10):
        edge: float = abs(strand / 10)
        x: float = offset + strand * 5.3 * pressure
        phase: float = rng.uniform(-0.3, 0.3)
        end: float = rng.uniform(0.7, 1.2) * (1 - 0.55 * edge)
        width: float = rng.uniform(5, 15) * pressure * (1 - edge**2)
        material: int = rng.choice((0, 0, 2)) if edge < 0.5 else 2
        path: list[_Point] = []
        for j in range(23):
            t: float = j / 22
            slide: float = end * t
            px: float = x + lean * slide + 6 * math.sin(5 * slide + phase)
            pz: float = start * (1 - edge) - drop * slide
            thick: float = (0.03 + math.sin(math.pi * t) ** 0.6) * (
                1 - 0.6 * t
            )
            path.append(
                (
                    px + rng.uniform(-0.7, 0.7),
                    -0.5 * strand,
                    pz,
                    width * thick * rng.uniform(0.64, 1.29),
                )
            )
        _stroke(layer, material, path)
    return (offset + lean * 0.54 + 2.5, start - drop * 0.54)


def _spray(
    layer: bpy.types.Curve,
    rng: random.Random,
    index: int,
    breach: bool,
    pressure: float,
) -> list[tuple[float, float]]:
    """Throw uneven fans of flecks from the edge of each fresh smear."""
    u: collections.abc.Callable[[float, float], float] = rng.uniform
    origins: list[tuple[float, float]] = []
    if not breach:
        origins.append(_smear(layer, rng, pressure))
    heavy: int = -1 if index % 2 == 0 else 1
    for sign in (-1, 1):
        dominant: bool = breach or heavy == sign
        reach: float = pressure * (u(237, 343) if dominant else u(98, 208))
        angle: float = u(-0.69, 1.28)
        count: int = rng.randint(4, 7) if dominant else rng.randint(1, 3)
        if breach:
            angle, count = (-0.07 if sign < 0 else 0.87), 9
        for jet in range(count):
            a: float = rng.gauss(angle, 0.33)
            dx, dz = sign * math.cos(a), math.sin(a)
            x: float = sign * u(13, 47) * pressure
            z: float = u(-42, 37)
            length: float = reach * u(0.23, 0.83)
            thickness: float = u(1.3, 7.5) * pressure
            bow: float = u(-0.19, 0.16) * length
            path: list[_Point] = []
            # On glancing strikes the liquid breaks away from the contact
            # patch before it strikes the pane again, leaving a gap.
            skipped: int = 4 if not breach and (jet + index) % 3 else 0
            for j in range(15):
                t: float = j / 14
                drift: float = bow * math.sin(math.pi * t)
                width: float = thickness * (1 - t) ** 2 * u(0.73, 1.25)
                px: float = x + dx * length * t + dz * drift
                pz: float = z + dz * length * t - dx * drift - 17 * t * t
                if j >= skipped:
                    path.append((px, 0, pz, width + 0.68))
                if j == 8 and jet == 0 and dominant and rng.random() < 0.5:
                    origins.append((px, pz))
            _stroke(layer, rng.choice((0, 1, 1, 2)), path)
            # Ligaments thin and detach into larger beads surrounded by mist.
            for _ in range(rng.randint(9, 23) if dominant else 7):
                r: float = reach * u(0.24, 1.18)
                bx: float = x + dx * r + rng.gauss(0, 23)
                bz: float = (
                    z + dz * r + rng.gauss(0, 23) - 53 * (r / reach) ** 2
                )
                size: float = 0.8 + 7.6 * rng.random() ** 3.3
                width = size * u(0.94, 1.98)
                _stroke(
                    layer,
                    rng.randrange(3),
                    [
                        (bx + dx * width * t, 0, bz + dz * width * t, size * f)
                        for t, f in (
                            (-1.6, 0.05),
                            (-0.6, 0.66),
                            (-0.12, 1),
                            (0.46, 0.91),
                            (0.77, 0.62),
                            (0.93, 0.08),
                        )
                    ],
                )
                if size > 5.6 and r > 165 and jet < 3 and bz < 126:
                    origins.append((bx, bz))
    return origins


def _runs(
    layer: bpy.types.Curve,
    rng: random.Random,
    origins: list[tuple[float, float]],
) -> None:
    """Pool along the irregular lip of the stain before trailing downward."""
    for x, z in origins:
        # Isolated beads at the edge have less liquid to feed a long run.
        supply: float = min(1, 79 / max(1, abs(x)))
        length: float = (43 + 419 * rng.random() ** 1.65) * supply
        width: float = rng.uniform(1.6, 5.2) * math.sqrt(supply)
        bend: float = math.sin(x) * 1.75
        path: list[_Point] = []
        for i in range(32):
            x += bend * math.sin(i / 3) + rng.uniform(-0.84, 0.84)
            radius: float = (
                width * rng.uniform(0.7, 1.1) * (1 + 1.8 * math.exp(-i / 3))
            )
            path.append((x, 0, z - length * i / 32, radius))
        path.extend(
            [
                (x, 0, z - length + width * 2, width * 1.65),
                (x, 0, z - length, width * 2.0),
                (x, 0, z - length - width * 2, 0.2),
            ]
        )
        _stroke(layer, rng.randrange(2), path)


def _burst(
    obj: bpy.types.Object, rng: random.Random, first: int, breach: bool
) -> None:
    """Expand a fan of droplets along ballistic paths at the scene's 24 fps."""
    layer: bpy.types.Curve = obj.data
    u: collections.abc.Callable[[float, float], float] = rng.uniform
    # Position at one tenth of a second. Expanding this volume gives each
    # fragment its own velocity. All fragments share the same acceleration.
    for _ in range(136 if breach else 42):
        x: float = rng.choice((-1, 1)) * u(85, 317)
        y: float = -u(50, 312)
        z: float = u(-108, 228)
        width: float = 1.2 + (10 if breach else 4) * rng.random() ** 3
        strand: list[_Point] = []
        for i in range(6):
            t: float = 1 - i * width * 0.00094
            strand.append(
                (
                    t * x + u(-0.12, 0.12) * width,
                    t * y,
                    t * z + u(-0.15, 0.15) * width,
                    width * (u(0.5, 1.18) if 0 < i < 5 else 0.08),
                )
            )
        _stroke(layer, rng.choice((0, 1, 1, 2)), strand)
    origin: float = obj.location.z
    for offset in (0, 1, 3, 6, 9, 12, 16, 19, 21):
        seconds: float = offset / 24
        expansion: float = 0.23 + 10 * seconds
        obj.scale = (expansion * 0.001,) * 3
        obj.location.z = origin - 4.905 * seconds**2
        obj.keyframe_insert("scale", frame=first + offset)
        obj.keyframe_insert("location", frame=first + offset)
        layer.bevel_depth = min(1, (21 - offset) / 4) / max(1, expansion)
        layer.keyframe_insert("bevel_depth", frame=first + offset)


def _shoulder(
    scene: bpy.types.Scene,
    obj: bpy.types.Object,
    rng: random.Random,
    sign: int,
) -> None:
    """Project small, clumped spatters onto the coat and bind them to the chest."""
    jacket: bpy.types.Object = scene.objects["Jacket"]
    collar: bpy.types.Object = scene.objects["Jacket collar"]
    cloth: mathutils.bvhtree.BVHTree = mathutils.bvhtree.BVHTree.FromPolygons(
        [jacket.matrix_basis @ v.co for v in jacket.data.vertices],
        [face.vertices[:] for face in jacket.data.polygons],
    )
    obj.parent = collar
    obj.matrix_parent_inverse = collar.matrix_basis.inverted()
    obj.location = (0, 0, 0)
    for _ in range(134):
        x: float = sign * rng.gauss(99, 55)
        z: float = rng.gauss(1480, 33)
        radius: float = 1 + 7 * rng.random() ** 3
        path: list[_Point] = []
        for i in range(5):
            p: mathutils.Vector | None = cloth.ray_cast(
                (x / 1000, -0.4, z / 1000), (0, 1, 0)
            )[0]
            if p is None or z < 1400:
                break
            path.append(
                (x, p.y * 1000 - 0.45, z, radius * (0.1 if i in (0, 4) else 1))
            )
            z -= radius * 0.9
            x += sign * radius * 0.33
        if len(path) == 5:
            _stroke(obj.data, rng.choice((0, 1)), path)


def _transfer(
    scene: bpy.types.Scene, obj: bpy.types.Object, frame: int, load: float
) -> None:
    """Carry the wet transfer away on the leading surface of the helmet."""
    hat: bpy.types.Object = scene.objects["Bob | Hard hat"]
    surface: mathutils.bvhtree.BVHTree = (
        mathutils.bvhtree.BVHTree.FromPolygons(
            [v.co * 1000 for v in hat.data.vertices],
            [face.vertices[:] for face in hat.data.polygons],
        )
    )
    obj.parent = hat
    obj.location = (0, 0, 0)
    rng: random.Random = random.Random(frame)
    # Transfer a pressure patch with a few descending runs. The direction
    # of the wipe follows the side of the crown that struck the pane.
    centre: float = rng.uniform(-57, 44)
    slope: float = rng.uniform(-0.74, 0.68)
    for i in range(64):
        x: float = rng.gauss(centre, 15 if i < 36 else 59)
        z: float = rng.gauss(126, 14) if i < 36 else rng.uniform(75, 171)
        length: float = rng.uniform(37, 80) if i < 2 else rng.uniform(1, 12)
        width: float = rng.uniform(1.0, 7.5 if i < 36 else 3.4) * load
        drift: float = slope if i < 2 else rng.uniform(-1.6, 1.6)
        path: list[_Point] = []
        for j in range(17):
            t: float = j / 16
            px: float = x + drift * length * t + 1.5 * math.sin(math.pi * t)
            point: mathutils.Vector | None = surface.ray_cast(
                (px, 240, z - t * length * load), (0, -1, 0)
            )[0]
            if point is None:
                break
            radius: float = (
                width * rng.uniform(0.76, 1.14) * (0.12 if j in (0, 16) else 1)
            )
            path.append((px, point.y - radius * 0.20, point.z, radius))
        if len(path) > 1:
            _stroke(obj.data, rng.choice((0, 1)), path)
    for key, amount in ((frame, 0.15), (frame + 19, 0.76), (frame + 44, 1)):
        obj.data.bevel_factor_end = amount
        obj.data.keyframe_insert("bevel_factor_end", frame=key)


def stain(
    scene: bpy.types.Scene, hits: tuple[int, ...], contact: mathutils.Vector
) -> None:
    """Bind the layers to the room side of the glass, leaving earlier frames clean."""
    glass: bpy.types.Object = scene.objects["Glass | 6 mm"]
    group: bpy.types.Collection = bpy.data.collections.new(
        "07 | Blood on glass"
    )
    scene.collection.children.link(group)
    colors: tuple[bpy.types.Material, ...] = (
        _blood("Clot", 0.044, 0),
        _blood("Fresh blood", 0.225, 0),
        _blood("Thin film", 0.14, 0.6),
    )
    rng: random.Random = random.Random(217)
    point: mathutils.Vector = contact

    def layer(name: str, first: int, depth: float) -> bpy.types.Object:
        """Keep each impact editable and clear of preceding layers."""
        data: bpy.types.Curve = bpy.data.curves.new(name, "CURVE")
        data.dimensions = "3D"
        data.bevel_depth = 1
        data.bevel_resolution = 0
        data.use_fill_caps = True
        data.bevel_factor_mapping_end = "SPLINE"
        for material in colors:
            data.materials.append(material)
        obj: bpy.types.Object = bpy.data.objects.new(data.name, data)
        group.objects.link(obj)
        obj.parent = glass
        obj.location = (
            point.x,
            -0.006 - 0.00015 * len(group.objects),
            point.z - glass.location.z,
        )
        obj.visible_shadow = False
        obj.visible_diffuse = False
        obj.cycles.use_motion_blur = False
        for frame, scale in ((first - 1, 0.0), (first, 0.001)):
            obj.scale = (scale, scale * depth, scale)
            obj.keyframe_insert("scale", frame=frame)
        return obj

    # Register intermediate splashes to each posed helmet. The first
    # strike and final opening already share the calibrated contact.
    start: int = scene.frame_current
    for index, frame in enumerate(hits):
        if frame in (hits[0], hits[-1]):
            point = contact
        else:
            scene.frame_set(frame)
            head: bpy.types.Object = scene.objects[
                "Bob | Hard hat"
            ].evaluated_get(bpy.context.evaluated_depsgraph_get())
            transform: mathutils.Matrix = head.matrix_world
            point = max(
                (transform @ v.co for v in head.data.vertices),
                key=lambda p: p.y,
            )
        breach: bool = frame == hits[-1]
        film_depth: float = 0.095
        spray: bpy.types.Object = layer("Impact spray", frame, film_depth)
        pressure: float = (
            1.65
            if breach
            else (0.53, 0.75, 0.95, 0.81, 0.68, 1.12, 0.92, 1.24, 1.17)[index]
        )
        origins: list[tuple[float, float]] = _spray(
            spray.data, rng, index, breach, pressure
        )
        # Pressure pushes the film out from the contact and drags it down
        # slightly as the head recoils. Subsequent rivulets stay registered.
        drag: float = rng.uniform(0.012, 0.038)
        rest: float = spray.location.z
        for offset, extent, fall in (
            (0, 0.46 if breach else 0.38, 0),
            (1, 0.84, 0.18),
            (3, 1, 0.79),
            (6, 1, 1),
        ):
            spray.scale = (extent * 0.001, 0.001 * film_depth, extent * 0.001)
            spray.location.z = rest - fall * drag
            spray.keyframe_insert("scale", frame=frame + offset)
            spray.keyframe_insert("location", frame=frame + offset)
        trail: bpy.types.Object = layer("Drips", frame + 5, 0.34)
        trail.location.z = rest - drag
        drip: bpy.types.Curve = trail.data
        _runs(drip, rng, origins)
        for f, amount in ((frame + 5, 0), (frame + rng.randint(65, 138), 1)):
            drip.bevel_factor_end = amount
            drip.keyframe_insert("bevel_factor_end", frame=f)
        if breach:
            # Leave wet folds across the two lower flanks of the cut. The
            # surviving-glass mask trims each stroke to the jagged contour.
            residue: bpy.types.Object = layer("Drips at rim", frame + 1, 0.48)
            residue.location.y = -0.007
            pools: list[tuple[float, float]] = []
            for side in (-1, 1):
                for _ in range(31 if side < 0 else 18):
                    x: float = side * rng.gauss(146, 29)
                    z: float = rng.uniform(-182, 67)
                    width: float = rng.uniform(3, 13)
                    length: float = rng.uniform(11, 104)
                    path: list[_Point] = []
                    for j in range(13):
                        t: float = j / 12
                        x += rng.uniform(-2.2, 2.2)
                        path.append(
                            (
                                x,
                                0,
                                z - length * t,
                                width
                                * math.sin(math.pi * t)
                                * rng.uniform(0.52, 1.18),
                            )
                        )
                    _stroke(residue.data, rng.choice((0, 1, 1)), path)
                    if z < -110:
                        pools.append((x, z - length * 0.66))
            runoff: bpy.types.Object = layer(
                "Drips below rim", frame + 4, 0.45
            )
            _runs(runoff.data, rng, pools)
            for key, amount in (
                (frame + 4, 0),
                (frame + 19, 0.58),
                (scene.frame_end, 1),
            ):
                runoff.data.bevel_factor_end = amount
                runoff.data.keyframe_insert("bevel_factor_end", frame=key)
            # Three drops stretch free of the wet edge at different times.
            for delay, start_x, start_z in (
                (19, -125, -211),
                (38, 84, -232),
                (57, -78, -219),
            ):
                bead: bpy.types.Object = layer(
                    "Falling drop", frame + delay, 1
                )
                _stroke(
                    bead.data,
                    1,
                    [
                        (start_x, 0, start_z + height, radius)
                        for height, radius in (
                            (9, 0.2),
                            (3, 3.6),
                            (0, 4.5),
                            (-3, 3.7),
                            (-5, 0.2),
                        )
                    ],
                )
                for step in (0, 1, 3, 6, 9, 12, 14):
                    elapsed: float = step / scene.render.fps
                    bead.location.y = 0.01 + 0.12 * elapsed
                    bead.location.z = rest + drag - 4.905 * elapsed**2
                    bead.keyframe_insert(
                        "location", frame=frame + delay + step
                    )
        _burst(layer("Backspray", frame, 1), rng, frame, breach)
        if index in (0, 2, 4, 6, 8, 9):
            _transfer(
                scene,
                layer("Blood on helmet", frame + 1, 1),
                frame + 1,
                0.49 + 0.075 * index,
            )
        if breach or index == len(hits) // 2:
            _shoulder(
                scene,
                layer("Stained wool", frame + 3, 1),
                rng,
                1 if breach else -1,
            )
    scene.frame_set(start)
