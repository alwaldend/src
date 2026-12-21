"""Build a self-contained Sunrise shot from a local city illustration."""

import math
import pathlib
import sys
import tempfile
import zipfile

import bpy
import mathutils

_Vector = tuple[float, float, float]
"""XYZ coordinates in metres, or linear RGB channels."""

_SILL: float = 0.13
"""Height of the clear opening above the floor."""

_CENTER: float = 1.38
"""Height of the centre of the glazing."""

_HALF_WIDTH: float = 1.54
"""Distance from the window axis to the jamb."""

_CAMERA: _Vector = (0, -5.40, 1.06)
"""Shared eye point for the observer and room cameras."""


def _collection(name: str) -> bpy.types.Collection:
    """Group pieces by the part of the shot they control."""
    group: bpy.types.Collection = bpy.data.collections.new(name)
    bpy.context.scene.collection.children.link(group)
    return group


def _city_light() -> bpy.types.ShaderNodeTree:
    """Translate the skyline's ink shadows and blue edge light into three dimensions."""
    tree: bpy.types.ShaderNodeTree = bpy.data.node_groups.new(
        "City light", "ShaderNodeTree"
    )
    tree.interface.new_socket(
        name="Blue hour", in_out="OUTPUT", socket_type="NodeSocketColor"
    )
    geom: bpy.types.Node = tree.nodes.new("ShaderNodeNewGeometry")
    geom.location = (-800, 0)
    angle: bpy.types.Node = tree.nodes.new("ShaderNodeVectorMath")
    angle.location = (-575, 0)
    angle.operation = "DOT_PRODUCT"
    angle.inputs[1].default_value = (0.24, 0.90, 0.445)
    bias: bpy.types.Node = tree.nodes.new("ShaderNodeMath")
    bias.location = (-360, 0)
    bias.operation = "ADD"
    bias.inputs[1].default_value = 0.29
    light: bpy.types.Node = tree.nodes.new("ShaderNodeValToRGB")
    light.location = (-140, 0)
    tones: bpy.types.ColorRampElements = light.color_ramp.elements
    light.color_ramp.interpolation = "EASE"
    tones[0].color = (0.002, 0.004, 0.045, 1)
    tones[1].color = (0.27, 0.75, 1, 1)
    for position, rgb in (
        (0.13, (0.003, 0.005, 0.052)),
        (0.37, (0.011, 0.026, 0.13)),
        (0.54, (0.012, 0.029, 0.145)),
        (0.80, (0.045, 0.127, 0.37)),
        (0.91, (0.054, 0.14, 0.40)),
        (0.94, (0.126, 0.54, 0.93)),
    ):
        tones.new(position).color = (*rgb, 1)
    output: bpy.types.Node = tree.nodes.new("NodeGroupOutput")
    output.location = (180, 0)
    tree.links.new(geom.outputs["Normal"], angle.inputs[0])
    tree.links.new(angle.outputs["Value"], bias.inputs[0])
    tree.links.new(bias.outputs[0], light.inputs[0])
    tree.links.new(light.outputs[0], output.inputs[0])
    return tree


def _finish(
    name: str,
    color: _Vector,
    metallic: float = 0,
    roughness: float = 0.35,
    glow: float = 0,
    city_light: float = 0.60,
) -> bpy.types.Material:
    """Shade interior materials with the shared blue ramp and leave the glass clear."""
    material: bpy.types.Material = bpy.data.materials.new(name)
    if city_light and not glow:
        # Solid view has no lighting, so tint its swatches with the sky.
        material.diffuse_color = (
            color[0] * 0.26,
            color[1] * 0.52,
            color[2],
            1,
        )
    else:
        material.diffuse_color = (*color, 1)
    inputs: bpy.types.NodeInputs = material.node_tree.nodes.get(
        "Principled BSDF"
    ).inputs
    inputs["Base Color"].default_value = (*color, 1)
    inputs["Metallic"].default_value = metallic
    inputs["Roughness"].default_value = roughness
    if glow:
        inputs["Emission Color"].default_value = (*color, 1)
        inputs["Emission Strength"].default_value = glow
    elif city_light:
        tree: bpy.types.NodeTree = material.node_tree
        light: bpy.types.ShaderNodeGroup = tree.nodes.new("ShaderNodeGroup")
        light.node_tree = (
            bpy.data.node_groups.get("City light") or _city_light()
        )
        light.location = (-290, -480)
        tree.links.new(light.outputs[0], inputs["Emission Color"])
        inputs["Emission Strength"].default_value = city_light
    return material


def _mesh(
    group: bpy.types.Collection,
    name: str,
    material: bpy.types.Material,
    vertices: list[_Vector],
    faces: list[tuple[int, ...]],
    bevel: float = 0,
) -> bpy.types.Object:
    """Keep hard-surface edge radii adjustable in the modifier stack."""
    data: bpy.types.Mesh = bpy.data.meshes.new(name)
    data.from_pydata(vertices, [], faces)
    data.materials.append(material)
    obj: bpy.types.Object = bpy.data.objects.new(name, data)
    group.objects.link(obj)
    if bevel:
        edge: bpy.types.BevelModifier = obj.modifiers.new(
            "Edge radius", "BEVEL"
        )
        edge.width = bevel
        edge.segments = 3
        edge.harden_normals = True
    return obj


def _block(
    group: bpy.types.Collection,
    name: str,
    material: bpy.types.Material,
    center: _Vector,
    size: _Vector,
    bevel: float = 0.004,
) -> bpy.types.Object:
    """Make a solid panel with its origin at the centre."""
    x, y, z = (s / 2 for s in size)
    vertices: list[_Vector] = [
        (a, b, h)
        for h in (-z, z)
        for a, b in ((-x, -y), (x, -y), (x, y), (-x, y))
    ]
    faces: list[tuple[int, ...]] = [(3, 2, 1, 0), (4, 5, 6, 7)]
    for i in range(4):
        j: int = (i + 1) % 4
        faces.append((i, j, j + 4, i + 4))
    obj: bpy.types.Object = _mesh(
        group, name, material, vertices, faces, bevel
    )
    obj.location = center
    return obj


def _texture(
    name: str,
    color: _Vector,
    axes: _Vector,
    roughness: float = 0.43,
    *,
    city_light: float = 0.0,
) -> bpy.types.Material:
    """Stretch the grain along a board or scatter it evenly for plaster."""
    mat: bpy.types.Material = _finish(
        name, color, roughness=roughness, city_light=city_light
    )
    tree: bpy.types.NodeTree = mat.node_tree
    shader: bpy.types.Node = tree.nodes["Principled BSDF"]
    coords: bpy.types.Node = tree.nodes.new("ShaderNodeTexCoord")
    coords.location = (-1320, 0)
    stretch: bpy.types.Node = tree.nodes.new("ShaderNodeVectorMath")
    stretch.location = (-1100, 0)
    stretch.operation = "MULTIPLY"
    stretch.inputs[1].default_value = axes
    grain: bpy.types.Node = tree.nodes.new("ShaderNodeTexNoise")
    grain.location = (-870, 0)
    grain.inputs["Scale"].default_value = 1
    grain.inputs["Detail"].default_value = 5
    grain.inputs["Roughness"].default_value = 0.64
    grain.inputs["Distortion"].default_value = 0.24
    ramp: bpy.types.Node = tree.nodes.new("ShaderNodeValToRGB")
    ramp.location = (-610, 190)
    for stop, tone, fraction in zip(
        ramp.color_ramp.elements,
        (0.87, 1.13) if roughness > 0.8 else (0.32, 1.5),
        (0.22, 0.76),
        strict=True,
    ):
        stop.position = fraction
        stop.color = (*(c * tone for c in color), 1)
    bump: bpy.types.Node = tree.nodes.new("ShaderNodeBump")
    bump.location = (-540, -90)
    bump.inputs["Strength"].default_value = 0.34
    bump.inputs["Distance"].default_value = 0.0015
    tree.links.new(coords.outputs["Object"], stretch.inputs[0])
    tree.links.new(stretch.outputs[0], grain.inputs["Vector"])
    tree.links.new(grain.outputs["Fac"], ramp.inputs[0])
    tree.links.new(ramp.outputs[0], shader.inputs["Base Color"])
    tree.links.new(grain.outputs["Fac"], bump.inputs["Height"])
    tree.links.new(bump.outputs["Normal"], shader.inputs["Normal"])
    return mat


def _turned(
    group: bpy.types.Collection,
    name: str,
    material: bpy.types.Material,
    center: _Vector,
    profile: list[tuple[float, float]],
    pleats: int = 0,
) -> bpy.types.Object:
    """Turn a radial profile about Z, optionally fluting the lampshade."""
    n: int = 2 * pleats if pleats else 64
    vertices: list[_Vector] = []
    faces: list[tuple[int, ...]] = []
    for row, (z, radius) in enumerate(profile):
        for i in range(n):
            angle: float = math.tau * i / n
            r: float = radius + (0.007 if pleats and i % 2 else 0)
            vertices.append((r * math.cos(angle), r * math.sin(angle), z))
            if row:
                a: int = row * n + i
                b: int = row * n + (i + 1) % n
                faces.append((a - n, b - n, b, a))
    obj: bpy.types.Object = _mesh(group, name, material, vertices, faces)
    obj.location = center
    if not pleats:
        obj.data.polygons.foreach_set("use_smooth", [True] * len(faces))
    return obj


def _curtains(group: bpy.types.Collection) -> None:
    """Gather the drapes at either side of the glass."""
    cloth: bpy.types.Material = _texture(
        "Washed linen",
        (0.21, 0.30, 0.48),
        (380, 380, 330),
        0.86,
        city_light=0.29,
    )
    cloth.node_tree.nodes["Principled BSDF"].inputs[
        "Sheen Weight"
    ].default_value = 0.26
    for side in (-1, 1):
        vertices: list[_Vector] = []
        faces: list[tuple[int, ...]] = []
        n: int = 144
        for row in range(61):
            t: float = row / 60
            for i in range(n + 1):
                u: float = i / n
                phase: float = 14 * math.pi * u + 0.68 * math.sin(
                    19 * u + t * 2 + side
                )
                fold: float = math.cos(phase) + 0.1 * math.sin(2 * phase + t)
                fall: float = math.sin(3 * t) * (1 - u)
                x: float = (
                    1.244
                    + 0.68 * u
                    + 0.047 * fall
                    + 0.012 * math.sin(11 * u + 7 * t)
                )
                y: float = (
                    -0.417
                    + (0.086 - 0.027 * t) * fold
                    + 0.035 * math.sin(8 * u - 4 * t)
                )
                z: float = (
                    0.018 + 2.64 * t + 0.011 * (1 - t) * math.sin(phase + 2)
                )
                vertices.append((side * x, y, z))
                if i and row:
                    j: int = len(vertices) - 1
                    faces.append((j - n - 2, j - n - 1, j, j - 1))
        obj: bpy.types.Object = _mesh(
            group, "Linen curtain", cloth, vertices, faces
        )
        obj.data.polygons.foreach_set("use_smooth", [True] * len(faces))
        obj.modifiers.new("Hem", "SOLIDIFY").thickness = 0.002


def _apartment() -> None:
    """Frame three fixed bays of glass in a floor-to-ceiling aluminium system."""
    trim: bpy.types.Collection = _collection("02 | Window frame")
    room: bpy.types.Collection = _collection("03 | Apartment")
    metal: bpy.types.Material = _finish(
        "Anodised charcoal", (0.045, 0.073, 0.19), 0.74, 0.29, city_light=0.29
    )
    seal: bpy.types.Material = _finish(
        "Glazing gasket",
        (0.005, 0.009, 0.045),
        roughness=0.56,
        city_light=0.10,
    )
    wall: bpy.types.Material = _texture(
        "Lime plaster",
        (0.161, 0.25, 0.43),
        (71, 71, 71),
        0.86,
        city_light=0.60,
    )
    h: float = _CENTER - _SILL
    for sign in (-1, 1):
        _block(
            room,
            "Pier",
            wall,
            (sign * (_HALF_WIDTH + 1.05), -0.076, 1.48),
            (2, 0.32, 3.3),
            0.001,
        )
        _block(
            room,
            "Wall",
            wall,
            (0, -0.076, _CENTER + sign * (h + 0.55)),
            (2 * _HALF_WIDTH + 0.10, 0.32, 1),
            0.001,
        )
        _block(
            trim,
            "Perimeter rail",
            metal,
            (0, -0.055, _CENTER + sign * (h + 0.025)),
            (2 * _HALF_WIDTH + 0.1, 0.18, 0.05),
            0.002,
        )
        _block(
            trim,
            "Jamb",
            metal,
            (sign * (_HALF_WIDTH + 0.025), -0.055, _CENTER),
            (0.05, 0.18, 2 * h),
            0.002,
        )
        x: float = sign * 0.878
        for name, material, width, depth, y in (
            ("Gasket", seal, 0.062, 0.018, -0.012),
            ("Mullion", metal, 0.046, 0.104, -0.070),
            ("Shadow gap", seal, 0.041, 0.005, -0.124),
            ("Cover", metal, 0.046, 0.012, -0.132),
        ):
            _block(
                trim,
                name,
                material,
                (x, y, _CENTER),
                (width, depth, 2 * h),
                0.0015,
            )
    _block(
        trim,
        "Base track",
        metal,
        (0, -0.085, 0.041),
        (2 * _HALF_WIDTH + 0.10, 0.312, 0.082),
        0.002,
    )
    floor: bpy.types.Material = _texture(
        "Oiled boards", (0.04, 0.062, 0.131), (103, 3, 44), 0.31
    )
    for i in range(-16, 17):
        _block(
            room,
            "Floorboard",
            floor,
            (i * 0.16, -3.3 + 0.13 * (i * 3 % 7), -0.026),
            (0.159, 7, 0.052),
            0.001,
        )
    # Continue the blue side wall into the grazing angle of the profile shot.
    _block(
        room,
        "Window return",
        wall,
        (-2.06, -3.2, 1.60),
        (0.12, 6.42, 4.7),
        0.01,
    )
    # The reverse shot looks into the apartment past the observer. Continue
    # the return into fluted panels and a recessed opening in the back wall.
    panel: bpy.types.Material = _texture(
        "Smoked oak",
        (0.025, 0.032, 0.052),
        (109, 4, 3),
        0.52,
        city_light=0.035,
    )
    _block(room, "Hall", panel, (0.28, -6.10, 1.6), (5, 0.14, 4.7))
    _block(room, "Ceiling", wall, (0, -3.15, 3.0), (6, 6.35, 0.16))
    # A quiet wall of smoked oak with a recessed stone picture rail.
    stone: bpy.types.Material = _texture(
        "Limestone", (0.16, 0.17, 0.21), (11, 32, 93), 0.72, city_light=0.07
    )
    for bay in range(-4, 5):
        _block(
            room,
            "Quarter cut oak",
            panel,
            (bay * 0.73, -5.84, 1.49),
            (0.72, 0.14, 2.95),
            0.003,
        )
    _block(room, "Skirting", metal, (0, -5.75, 0.061), (5.9, 0.07, 0.12))
    _block(room, "Stone ledge", stone, (0, -5.63, 0.82), (5.9, 0.37, 0.06))
    for sign in (-1, 1):
        _block(
            room,
            "Recessed base",
            panel,
            (sign * 1.35, -5.65, 0.43),
            (2.68, 0.3, 0.72),
        )
    _block(
        room, "Framed print", metal, (0.73, -5.73, 1.78), (1.54, 0.08, 1.03)
    )
    _block(room, "Mat", stone, (0.73, -5.68, 1.78), (1.50, 0.04, 0.99))
    _block(room, "Horizon", panel, (0.73, -5.65, 1.68), (1.24, 0.025, 0.42))
    _curtains(room)
    wood: bpy.types.Material = _texture(
        "Oak", (0.058, 0.085, 0.177), (4, 65, 136)
    )
    nickel: bpy.types.Material = _finish(
        "Brushed nickel", (0.25, 0.32, 0.43), 0.87, 0.27
    )
    _lamp(room, wood, nickel)


def _lamp(
    room: bpy.types.Collection,
    wood: bpy.types.Material,
    nickel: bpy.types.Material,
) -> None:
    """Place a shaded reading lamp on a turned side table."""
    x: float = 2.48
    y: float = -0.886
    _turned(
        room,
        "Table",
        wood,
        (x, y, 0),
        [
            (0, 0.241),
            (0.019, 0.243),
            (0.048, 0.221),
            (0.067, 0.108),
            (0.093, 0.072),
            (0.165, 0.048),
            (0.184, 0.064),
            (0.201, 0.042),
            (0.532, 0.041),
            (0.551, 0.064),
            (0.572, 0.044),
            (0.626, 0.112),
            (0.627, 0.301),
            (0.633, 0.315),
            (0.664, 0.315),
            (0.672, 0.302),
            (0.672, 0),
        ],
    )
    _turned(
        room,
        "Lamp foot",
        nickel,
        (x, y, 0.672),
        [
            (0, 0.118),
            (0.018, 0.119),
            (0.024, 0.115),
            (0.029, 0.102),
            (0.042, 0.083),
            (0.048, 0.045),
            (0.065, 0.022),
            (0.096, 0.014),
            (0.362, 0.014),
            (0.379, 0.035),
            (0.405, 0.031),
        ],
    )
    shade: bpy.types.Material = _finish("Opal", (0.38, 0.75, 1), glow=0.75)
    _turned(
        room,
        "Pleated shade",
        shade,
        (x, y, 1.033),
        [(0, 0.211), (0.258, 0.125)],
        88,
    )
    for z, r in ((1.033, 0.211), (1.291, 0.125)):
        _turned(
            room,
            "Binding",
            wood,
            (x, y, z),
            [(-0.005, r + 0.009), (0.005, r + 0.009)],
        )
    lamp: bpy.types.PointLight = bpy.data.lights.new("Reading light", "POINT")
    lamp.color = (0.29, 0.63, 1)
    lamp.energy = 8
    lamp.shadow_soft_size = 0.079
    bulb: bpy.types.Object = bpy.data.objects.new(lamp.name, lamp)
    room.objects.link(bulb)
    bulb.location = (x, y, 1.143)
    bulb.visible_glossy = False


def _lighting() -> None:
    """Light the room with the same blue sky and cyan signs visible outside."""
    group: bpy.types.Collection = _collection("04 | Lighting")
    for name, pos, aim, color, watts, width, height in (
        (
            "Catchlight",
            (0.18, -0.045, 1.84),
            (-0.2, -0.45, 1.6),
            (0.8, 0.88, 1.0),
            1.25,
            0.14,
            0.08,
        ),
        (
            "Window light",
            (-0.74, 0.14, 1.85),
            (0, -2, 0.83),
            (0.67, 0.79, 1),
            29,
            2 * _HALF_WIDTH,
            2 * (_CENTER - _SILL),
        ),
        (
            "Glass edge",
            (0.33, -0.07, 1.68),
            (-0.23, -0.49, 1.52),
            (0.65, 0.83, 1),
            6.4,
            0.12,
            0.91,
        ),
        (
            "Skyline rim",
            (-0.91, -0.36, 1.72),
            (-0.16, -0.61, 1.38),
            (0.39, 0.67, 1.0),
            13,
            0.12,
            1.14,
        ),
        (
            "Skylight",
            (-0.13, -0.78, 2.35),
            (-0.3, -1.12, 1.52),
            (0.50, 0.75, 1),
            4.3,
            0.28,
            0.41,
        ),
        (
            "Sky",
            (-0.74, -0.46, 2.2),
            (-0.24, -0.9, 1.35),
            (0.055, 0.66, 1),
            14,
            0.48,
            0.81,
        ),
        (
            "City bounce",
            (1.42, -1.48, 1.53),
            (-0.24, -0.89, 1.09),
            (0.42, 0.51, 1),
            3.8,
            0.71,
            1.09,
        ),
        (
            "Soft return",
            (-1.68, -1.45, 2.1),
            (0, -0.97, 1.15),
            (0.13, 0.37, 1),
            11,
            0.4,
            1.35,
        ),
    ):
        data: bpy.types.AreaLight = bpy.data.lights.new(name, "AREA")
        data.shape = "RECTANGLE"
        data.size = width
        data.size_y = height
        data.color = color
        data.energy = watts
        obj: bpy.types.Object = bpy.data.objects.new(name, data)
        group.objects.link(obj)
        obj.location = pos
        obj.rotation_euler = (
            (mathutils.Vector(aim) - obj.location)
            .to_track_quat("-Z", "Y")
            .to_euler()
        )
        obj.visible_glossy = name in ("Skylight", "Catchlight")
        obj.visible_transmission = False


def _view(group: bpy.types.Collection, source: pathlib.Path) -> None:
    """Pack the original at native aspect and cover the aperture with slight overscan."""
    image: bpy.types.Image = bpy.data.images.load(str(source))
    image.name = "City at dawn"
    image.pack()
    image.filepath_raw = "//city.png"
    image.packed_files[0].filepath = image.filepath_raw
    surface: bpy.types.Material = bpy.data.materials.new("City | backlight")
    tree: bpy.types.NodeTree = surface.node_tree
    texture: bpy.types.ShaderNodeTexImage = tree.nodes.new(
        "ShaderNodeTexImage"
    )
    texture.image = image
    texture.location = (-600, 0)
    texture.select = True
    tree.nodes.active = texture
    emission: bpy.types.ShaderNodeEmission = tree.nodes.new(
        "ShaderNodeEmission"
    )
    emission.location = (-220, 0)
    emission.inputs["Strength"].default_value = 1.19
    tree.links.new(texture.outputs["Color"], emission.inputs["Color"])
    tree.links.new(
        emission.outputs[0],
        tree.nodes.get("Material Output").inputs["Surface"],
    )
    tree.nodes.remove(tree.nodes.get("Principled BSDF"))
    # Expand the backdrop in perspective to cover the full height of the glass.
    distance: float = 0.81
    scale: float = 1 + distance / abs(_CAMERA[1])
    height: float = (_CENTER - _SILL + 0.18) * scale
    width: float = height * image.size[0] / image.size[1]
    art: bpy.types.Object = _mesh(
        group,
        "City | artwork",
        surface,
        [
            (-width, 0, -height),
            (width, 0, -height),
            (width, 0, height),
            (-width, 0, height),
        ],
        [(0, 1, 2, 3)],
    )
    art.location = (
        -0.12,
        distance,
        _CAMERA[2] + (_CENTER - _CAMERA[2]) * scale - 0.155,
    )
    uv: bpy.types.MeshUVLoopLayer = art.data.uv_layers.new()
    for loop, point in zip(
        uv.data, ((0, 0), (1, 0), (1, 1), (0, 1)), strict=True
    ):
        loop.uv = point

    glass: bpy.types.Material = _finish(
        "Low-iron glass", (0.985, 0.999, 1), roughness=0, city_light=0
    )
    shader: bpy.types.ShaderNodeBsdfPrincipled = glass.node_tree.nodes.get(
        "Principled BSDF"
    )
    shader.inputs["Transmission Weight"].default_value = 1
    shader.inputs["IOR"].default_value = 1.29
    # Faint raking light reflected by the double glazing. Keep the bands
    # on the surface so the fracture removes the reflection with the pane.
    glass_tree: bpy.types.NodeTree = glass.node_tree
    position: bpy.types.Node = glass_tree.nodes.new("ShaderNodeTexCoord")
    projection: bpy.types.Node = glass_tree.nodes.new("ShaderNodeVectorMath")
    projection.operation = "DOT_PRODUCT"
    projection.inputs[1].default_value = (1, 0, -0.18)
    glass_tree.links.new(position.outputs["Generated"], projection.inputs[0])
    bands: bpy.types.Node = glass_tree.nodes.new("ShaderNodeValToRGB")
    tint: bpy.types.ColorRamp = bands.color_ramp
    tint.elements[0].color = tint.elements[1].color = (0, 0, 0, 1)
    for u, weight in (
        (0.11, 0),
        (0.19, 0.012),
        (0.191, 0),
        (0.244, 0),
        (0.245, 0.023),
        (0.27, 0.003),
        (0.40, 0.001),
        (0.571, 0.006),
        (0.572, 0.022),
        (0.601, 0),
        (0.73, 0),
        (0.734, 0.016),
        (0.85, 0),
    ):
        tint.elements.new(u).color = (0.31 * weight, 0.76 * weight, weight, 1)
    glass_tree.links.new(projection.outputs["Value"], bands.inputs[0])
    glass_tree.links.new(bands.outputs[0], shader.inputs["Emission Color"])
    shader.inputs["Emission Strength"].default_value = 1
    # Reduce the reflected city on the street side. Keep the inner face
    # reflective for the profile shots looking out of the apartment.
    geometry: bpy.types.Node = glass_tree.nodes.new("ShaderNodeNewGeometry")
    incidence: bpy.types.Node = glass_tree.nodes.new("ShaderNodeVectorMath")
    incidence.operation = "DOT_PRODUCT"
    incidence.inputs[1].default_value = (0, 0.87, 0)
    glass_tree.links.new(geometry.outputs["Incoming"], incidence.inputs[0])
    coating: bpy.types.Node = glass_tree.nodes.new("ShaderNodeMapRange")
    coating.inputs["From Min"].default_value = 0.0
    coating.inputs["From Max"].default_value = 0.4
    coating.inputs["To Min"].default_value = 1.29
    coating.inputs["To Max"].default_value = 1.055
    glass_tree.links.new(incidence.outputs["Value"], coating.inputs["Value"])
    glass_tree.links.new(coating.outputs["Result"], shader.inputs["IOR"])
    pane: bpy.types.Object = _block(
        group,
        "Glass | 6 mm",
        glass,
        (0, 0, _CENTER),
        (2 * _HALF_WIDTH + 0.024, 0.006, 2 * (_CENTER - _SILL) + 0.024),
        0.001,
    )
    pane.display_type = "WIRE"
    pane.visible_shadow = False


def _bloom(scene: bpy.types.Scene) -> None:
    """Soften only the brightest practical lights."""
    tree: bpy.types.CompositorNodeTree = bpy.data.node_groups.new(
        "Light diffusion", "CompositorNodeTree"
    )
    scene.compositor_effects.new("Light diffusion").node_group = tree
    tree.interface.new_socket(
        name="Image", in_out="OUTPUT", socket_type="NodeSocketColor"
    )
    source: bpy.types.CompositorNodeRLayers = tree.nodes.new(
        "CompositorNodeRLayers"
    )
    source.location.x = -350
    glare: bpy.types.CompositorNodeGlare = tree.nodes.new(
        "CompositorNodeGlare"
    )
    glare.inputs["Type"].default_value = "Fog Glow"
    glare.inputs["Strength"].default_value = 0.36
    glare.inputs["Size"].default_value = 0.34
    result: bpy.types.NodeGroupOutput = tree.nodes.new("NodeGroupOutput")
    result.location.x = 280
    tree.links.new(source.outputs["Image"], glare.inputs["Image"])
    tree.links.new(glare.outputs["Image"], result.inputs["Image"])


def _build(
    bundle: pathlib.Path,
    source: pathlib.Path,
    output: pathlib.Path,
    cue: pathlib.Path | None = None,
    recording: pathlib.Path | None = None,
) -> None:
    """Save an editable camera view with the input embedded and no sidecars."""
    import motion
    import observer

    if not source.is_absolute() or not output.is_absolute():
        raise ValueError("Use absolute image and output paths")
    if output.suffix != ".blend" or output.exists():
        raise ValueError("Choose a new .blend output path")
    bpy.ops.wm.read_factory_settings(use_empty=True)
    scene: bpy.types.Scene = bpy.context.scene
    scene.name = "Sunrise | High-rise"
    scene.world = bpy.data.worlds.new("Blue hour")
    scene.world.node_tree.nodes["Background"].inputs["Color"].default_value = (
        0.002,
        0.006,
        0.034,
        1,
    )
    scene.render.engine = "CYCLES"
    scene.cycles.samples = 8
    scene.cycles.adaptive_min_samples = 2
    scene.cycles.diffuse_bounces = 1
    scene.cycles.glossy_bounces = 2
    scene.cycles.caustics_reflective = False
    scene.cycles.caustics_refractive = False
    scene.cycles.use_denoising = True
    scene.cycles.denoising_prefilter = "ACCURATE"
    scene.cycles.denoising_quality = "HIGH"
    scene.cycles.max_bounces = 6
    scene.cycles.sample_clamp_indirect = 4
    scene.render.resolution_x = 1920
    scene.render.resolution_y = 1080
    scene.render.resolution_percentage = 100
    scene.cycles.adaptive_threshold = 0.09
    scene.render.image_settings.file_format = "PNG"
    scene.render.filepath = "//frames/window-"
    scene.render.fps = 24
    scene.view_settings.view_transform = "Standard"
    group: bpy.types.Collection = _collection("01 | View")
    _view(group, source)
    _apartment()
    _lighting()
    with (
        tempfile.TemporaryDirectory() as folder,
        zipfile.ZipFile(bundle) as archive,
    ):
        member: str = next(
            p
            for p in archive.namelist()
            if p.endswith("/human_base_meshes_bundle.blend")
        )
        library: pathlib.Path = pathlib.Path(archive.extract(member, folder))
        observer.add_observer(
            _collection("05 | Observer"),
            library,
            _finish(
                "Midnight wool",
                (0.004, 0.006, 0.012),
                roughness=0.63,
                city_light=0.019,
            ),
            _finish(
                "Cotton", (0.49, 0.52, 0.55), roughness=0.68, city_light=0.085
            ),
            _finish(
                "Pearl", (0.50, 0.54, 0.57), roughness=0.39, city_light=0.036
            ),
            _finish(
                "Black calfskin",
                (0.008, 0.012, 0.029),
                roughness=0.30,
                city_light=0.02,
            ),
        )
    _bloom(scene)
    lens: bpy.types.Camera = bpy.data.cameras.new("Apartment")
    lens.lens = 38
    lens.passepartout_alpha = 1
    camera: bpy.types.Object = bpy.data.objects.new("Window | camera", lens)
    group.objects.link(camera)
    camera.location = _CAMERA
    camera.rotation_euler.x = math.pi / 2
    portrait: bpy.types.Object = camera.copy()
    portrait.name = "Observer | detail camera"
    portrait.data = lens.copy()
    portrait.data.name = "Observer"
    portrait.data.lens = 64
    portrait.data.shift_y = 0.096
    group.objects.link(portrait)
    scene.camera = portrait
    motion.animate(scene, cue, recording)
    bpy.context.view_layer.objects.active = portrait
    for area in bpy.context.screen.areas:
        if area.type == "VIEW_3D":
            space: bpy.types.SpaceView3D = area.spaces.active
            space.region_3d.view_perspective = "CAMERA"
            space.region_3d.view_camera_zoom = 16
            space.overlay.show_overlays = False
            space.shading.type = "SOLID"
            space.shading.color_type = "TEXTURE"
            space.shading.light = "FLAT"
            space.shading.show_cavity = True
    output.parent.mkdir(exist_ok=True, parents=True)
    bpy.ops.wm.save_as_mainfile(
        filepath=str(output), compress=True, relative_remap=False
    )


if __name__ == "__main__":
    # Blender does not put the script directory on its import path.
    sys.path.insert(0, str(pathlib.Path(__file__).parent))
    _build(*map(pathlib.Path, sys.argv[sys.argv.index("--") + 1 :]))
