"""Check the landscape Sisyphus stage and the rolling marble sphere."""

import math

import bpy
import mathutils


def _check_contact(
    stone: bpy.types.Object,
    runway: bpy.types.Object,
    radius: float,
    normal: mathutils.Vector,
) -> None:
    """Trace from the centre to the runway and back to the outer shell."""
    centre: mathutils.Vector = stone.matrix_world.translation
    inverse: mathutils.Matrix = runway.matrix_world.inverted()
    hit, point, _, _ = runway.ray_cast(
        inverse @ centre, inverse.to_3x3() @ -normal
    )
    assert hit, "No marble under the sphere"
    support: mathutils.Vector = runway.matrix_world @ point
    error: float = (centre - support).length - radius
    assert abs(error) < 0.0005, ("Runway offset", error)

    # Start just below the runway to catch penetration as well as a shell
    # joint that leaves the contact patch unsupported during the roll.
    inverse = stone.matrix_world.inverted()
    hit, point, _, _ = stone.ray_cast(
        inverse @ (support - normal * 0.005), inverse.to_3x3() @ normal
    )
    assert hit, "Open seam in the rolling surface"
    gap: float = (stone.matrix_world @ point - support).dot(normal)
    assert abs(gap) < 0.0005, ("Shell clearance", gap)


def _check_roll(
    scene: bpy.types.Scene, stone: bpy.types.Object, runway: bpy.types.Object
) -> None:
    """Compare travel with the rolling arc every quarter frame."""
    scene.frame_set(1)
    start: mathutils.Matrix = stone.matrix_world.copy()
    angle: float = math.radians(8)
    uphill: mathutils.Vector = mathutils.Vector(
        (math.cos(angle), 0, math.sin(angle))
    )
    normal: mathutils.Vector = mathutils.Vector((-uphill.z, 0, uphill.x))
    radius: float = 0.19
    distances: dict[int, float] = {}
    for step in range(72 * 4 + 1):
        frame: int = 1 + step // 4
        scene.frame_set(frame, subframe=(step % 4) / 4)
        offset: mathutils.Vector = (
            stone.matrix_world.translation - start.translation
        )
        travel: float = offset.dot(uphill)
        if step % 4 == 0:
            distances[frame] = travel
        roll: float = stone.matrix_world.to_euler().y - start.to_euler().y
        assert (offset - uphill * travel).length < 0.0005, step
        assert abs(travel - radius * roll) < 0.0005, step
        _check_contact(stone, runway, radius, normal)
    # Read each change of direction against the size of the moving sphere.
    assert distances[24] > radius / 2, "First push is too short"
    assert 0 < distances[33] < distances[24] - radius / 4, "Missing slip"
    assert distances[49] > distances[24] + radius / 3, "Missing second push"
    assert distances[49] - distances[66] > 0.8 * radius, "Missing fall"
    launch: float = distances[49] - distances[55]
    fall: float = distances[55] - distances[61]
    assert 0 < launch < fall, "The descent should accelerate"
    assert stone.matrix_world == start, "Frame 73 must loop to frame 1"


def _check_framing(
    scene: bpy.types.Scene,
    stone: bpy.types.Object,
    skyway: set[bpy.types.Object],
) -> None:
    """Measure the visible span of the incline and the space around it."""
    camera: bpy.types.Object = scene.camera
    assert camera.data.type == "ORTHO"
    corners: list[mathutils.Vector] = camera.data.view_frame(scene=scene)
    left: float = min(v.x for v in corners)
    bottom: float = min(v.y for v in corners)
    width: float = max(v.x for v in corners) - left
    height: float = max(v.y for v in corners) - bottom
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    direction: mathutils.Vector = -camera.matrix_world.col[2].xyz
    sphere: list[mathutils.Vector] = []
    finishes: set[int] = set()
    deck: dict[int, float] = {}
    # One sample per 15 pixels in the final 1920 by 1080 camera view.
    columns: int = 128
    rows: int = 72
    for column in range(columns):
        x: float = (column + 0.5) / columns
        ramp: list[float] = []
        background: list[float] = []
        for row in range(rows):
            y: float = (row + 0.5) / rows
            offset: mathutils.Vector = mathutils.Vector(
                (left + x * width, bottom + y * height, 0)
            )
            hit, point, _, face, obj, _ = scene.ray_cast(
                graph,
                camera.matrix_world @ offset,
                direction,
                distance=camera.data.clip_end,
            )
            visible: bool = hit and not obj.hide_render and obj.visible_camera
            if 0.28 < x < 0.39 and 0.401 < y < 0.566:
                assert visible and point.y > 0.4, (
                    "Keep the performer area open"
                )
            if not visible:
                continue
            if obj == stone:
                assert 0.025 < x < 0.975 and 0.025 < y < 0.975, (x, y)
                sphere.append(mathutils.Vector((x, y)))
                finishes.add(stone.data.polygons[face].material_index)
            elif obj in skyway:
                ramp.append(y)
            elif point.y > 0.4:
                background.append(y)

        # Sample the centre and both sides of the raised track.
        if 0.02 < x < 0.98:
            assert ramp and background, column
            span: float = max(ramp) - min(ramp) + 1 / rows
            assert 0.04 <= span <= 0.08, ("Skyway height", column, span)
            assert min(background) < min(ramp) < max(ramp) < max(background)
            deck[column] = max(ramp)
    rise: float = (deck[max(deck)] - deck[min(deck)]) * height
    run: float = (max(deck) - min(deck)) * width / columns
    incline: float = math.degrees(math.atan2(rise, run))
    assert 7 < incline < 9, ("Projected incline", incline)
    assert sphere and len(finishes) >= 2, "Keep the segmented shell visible"
    diameter: float = len({point.x for point in sphere}) / columns
    assert 0.18 <= diameter <= 0.23, diameter
    origin: mathutils.Vector = mathutils.Vector((0, 0))
    centre: mathutils.Vector = sum(sphere, origin) / len(sphere)
    assert 0.48 < centre.x < 0.65 and 0.56 < centre.y < 0.71, centre
    if scene.frame_current == 1:
        assert centre.x < 0.55, "Start the sphere near the centre"


def _main() -> None:
    """Open the stage independently of a character and its rig."""
    scene: bpy.types.Scene = bpy.context.scene
    assert not bpy.data.libraries and not bpy.utils.blend_paths(packed=False)
    assert not bpy.data.armatures, "The stage must be free of character rigs"
    assert not any(
        o.type == "FONT" and not o.hide_render for o in scene.objects
    )
    assert scene.camera and not scene.render.use_border
    render: bpy.types.RenderSettings = scene.render
    assert (render.resolution_x, render.resolution_y) == (1920, 1080)
    assert render.pixel_aspect_x == render.pixel_aspect_y
    assert render.resolution_percentage == 100
    assert (scene.frame_start, scene.frame_end) == (1, 72)
    assert render.fps / render.fps_base == 24
    stone: bpy.types.Object = scene.objects["Sisyphus · burden"]
    runway: bpy.types.Object = scene.objects["Ascent · Carrara runway"]
    skyway: set[bpy.types.Object] = set(
        bpy.data.collections["Skyway · suspended marble"].all_objects
    )
    assert runway in skyway and stone not in skyway
    assert all(o.type == "MESH" and o.data.polygons for o in (stone, runway))
    _check_roll(scene, stone, runway)
    for frame in (1, 24, 33, 49, 68):
        scene.frame_set(frame)
        _check_framing(scene, stone, skyway)


_main()
