"""Check the self-contained glacier climb in a reopened Blender scene."""

import math

import bpy
import bpy_extras.object_utils
import mathutils


def _check_push(scene: bpy.types.Scene, stone: bpy.types.Object) -> None:
    """Measure mitten contact after the rig and shape keys deform the plush."""
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    grips: list[float] = []
    for name in ("Mitten.L", "Mitten.R", "Sleeve.L", "Sleeve.R"):
        hand: bpy.types.Object = scene.objects[name].evaluated_get(graph)
        assert hand.visible_camera and not hand.hide_render
        local: mathutils.Matrix = (
            stone.matrix_world.inverted() @ hand.matrix_world
        )
        gap: float = math.inf
        for vertex in hand.data.vertices:
            point: mathutils.Vector = local @ vertex.co
            hit, surface, normal, _ = stone.closest_point_on_mesh(point)
            assert hit
            gap = min(gap, (point - surface).dot(normal))
        if name.startswith("Mitten"):
            assert -0.001 < gap < 0.007, (
                "Contact",
                scene.frame_current,
                name,
                gap,
            )
            grips.append(abs(gap))
        else:
            assert gap > 0, ("Sleeve through stone", scene.frame_current, name)
    assert min(grips) < 0.001, ("Both hands released", scene.frame_current)


def _boot(
    scene: bpy.types.Scene, reference: bpy.types.Object, side: str
) -> list[mathutils.Vector]:
    """Return the deformed boot in snowfield coordinates."""
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    boot: bpy.types.Object = scene.objects["Boot." + side].evaluated_get(graph)
    assert boot.visible_camera and not boot.hide_render
    local: mathutils.Matrix = (
        reference.matrix_world.inverted() @ boot.matrix_world
    )
    return [local @ vertex.co for vertex in boot.data.vertices]


def _clearance(
    snow: bpy.types.Object, points: list[mathutils.Vector]
) -> tuple[float, int]:
    """Find the smallest vertical gap and the sole vertex that makes it."""
    above: mathutils.Vector = mathutils.Vector((0, 0, 0.1))
    best: tuple[float, int] = (math.inf, -1)
    for index, point in enumerate(points):
        hit, ground, _, _ = snow.ray_cast(
            point + above, (0, 0, -1), distance=0.3
        )
        assert hit, ("No snow under boot", point)
        best = min(best, (point.z - ground.z, index))
    return best


def _check_steps(scene: bpy.types.Scene) -> None:
    """Track a patch of each planted sole while the opposite foot lifts."""
    glacier: bpy.types.Object = scene.objects["Snowfield"]
    assert not glacier.hide_render and glacier.visible_camera
    assert all(m.show_viewport == m.show_render for m in glacier.modifiers)
    for step in range(64):
        planted, free = ("L", "R") if step % 2 == 0 else ("R", "L")
        # Each foot lifts for 15 frames within the 45-frame gait.
        middle: int = 12 + 45 * (step // 2) + 22 * (step % 2)
        scene.frame_set(middle)
        snow: bpy.types.Object = glacier.evaluated_get(
            bpy.context.evaluated_depsgraph_get()
        )
        sole: list[mathutils.Vector] = _boot(scene, snow, planted)
        gap, index = _clearance(snow, sole)
        assert abs(gap) < 0.001, ("Unplanted boot", middle, planted, gap)
        lift, _ = _clearance(snow, _boot(scene, snow, free))
        assert lift > 0.005, ("Dragging foot", middle, free, lift)
        anchor: mathutils.Vector = snow.matrix_world @ sole[index]
        for frame in (middle - 9, middle + 9):
            scene.frame_set(frame)
            point: mathutils.Vector = (
                glacier.matrix_world @ _boot(scene, glacier, planted)[index]
            )
            assert (point - anchor).length < 0.001, (
                "Sliding foot",
                frame,
                planted,
            )


def _check_climb(scene: bpy.types.Scene) -> None:
    """Measure signed turns and progress relative to the fixed snowfield."""
    stone: bpy.types.Object = scene.objects["Stone"]
    snow: bpy.types.Object = scene.objects["Snowfield"]
    rig: bpy.types.Object = scene.objects["ReimuFumoRig"]
    plush: bpy.types.Collection = bpy.data.collections["Reimu • Plush"]
    assert rig.type == "ARMATURE" and rig.name in plush.all_objects
    assert not plush.hide_render
    assert stone.visible_camera and not stone.hide_render
    scene.frame_set(1)
    start: mathutils.Matrix = stone.matrix_world.copy()
    pose: mathutils.Matrix = rig.matrix_world.copy()
    camera: mathutils.Matrix = scene.camera.matrix_world.copy()
    bed: mathutils.Matrix = snow.matrix_world.copy()
    pitch: mathutils.Vector = mathutils.Vector(
        (0, snow["Pitch Y (m)"], snow["Pitch Z (m)"])
    )
    assert pitch.y > 3 and pitch.z > 0.8
    backdrop: dict[str, mathutils.Matrix] = {
        name: scene.objects[name].matrix_world.copy()
        for name in (
            "Icefall above and below the crossing",
            "Head of the glacier",
        )
    }
    assert camera.translation.y < pose.translation.y < start.translation.y
    body: bpy.types.PoseBone = rig.pose.bones["Body"]
    upright: mathutils.Matrix = body.matrix.inverted()
    lean: list[float] = []
    previous: mathutils.Matrix = start
    steps: list[float] = []
    origin: mathutils.Vector = snow.matrix_world.inverted() @ start.translation
    position: mathutils.Vector = origin
    # Quarter-second steps keep each partial turn below half a revolution.
    for frame in range(1, 1442, 15):
        scene.frame_set(frame)
        assert snow.matrix_world == bed, ("Moving snowfield", frame)
        travel: mathutils.Vector = (
            stone.matrix_world.translation - start.translation
        )
        for name, transform in backdrop.items():
            current_view: mathutils.Matrix = scene.objects[name].matrix_world
            assert (
                abs(
                    current_view.translation.y
                    - transform.translation.y
                    - travel.y
                )
                < 0.0001
            ), ("Glacier drift", name, frame)
        # Measure the push in armature space, independent of the slope.
        lean.append((body.matrix @ upright).to_quaternion().angle)
        current: mathutils.Matrix = stone.matrix_world.copy()
        surface: mathutils.Vector = (
            snow.matrix_world.inverted() @ current.translation
        )
        if frame > 1:
            assert surface.y > position.y, ("Downhill", frame)
            turn: mathutils.Matrix = current @ previous.inverted()
            steps.append(math.atan2(-turn[2][1], turn[1][1]))
        position = surface
        previous = current
        for obj in (rig, stone):
            uv: mathutils.Vector = (
                bpy_extras.object_utils.world_to_camera_view(
                    scene, scene.camera, obj.matrix_world.translation
                )
            )
            assert 0 < uv.x < 1 and 0 < uv.y < 1 and uv.z > 0, (
                "Out of view",
                frame,
                obj.name,
            )
        # Check both sides of the cut and several alternating grips.
        if frame in (1, 16, 31, 421, 781, 1096, 1411, 1441):
            _check_push(scene, stone)
    assert position.z > origin.z, "The boulder must gain elevation"
    assert max(lean) > math.radians(1), "Reimu never leans into the push"
    assert lean[-1] < 0.001, "Torso does not return to its opening pose"
    assert min(steps) > 0 and max(steps) > 1.1 * min(steps)
    turns: float = sum(steps) / math.tau
    assert abs(turns - 3) < 0.001, ("Boulder turns", turns)
    for obj, first in ((stone, start), (rig, pose), (scene.camera, camera)):
        delta: mathutils.Matrix = obj.matrix_world @ first.inverted()
        assert (delta.translation - pitch).length < 0.0001, (
            "Loop position",
            obj.name,
        )
        assert delta.to_quaternion().angle < 0.001, ("Loop angle", obj.name)


def _main() -> None:
    """Require the silent 24-second shot with its camera and rig local."""
    scene: bpy.types.Scene = bpy.context.scene
    render: bpy.types.RenderSettings = scene.render
    assert (scene.frame_start, scene.frame_end) == (1, 1440)
    assert render.fps / render.fps_base == 60
    assert scene.camera and not render.use_border
    assert render.resolution_x * render.resolution_percentage == 1280 * 100
    assert render.resolution_y * render.resolution_percentage == 720 * 100
    assert not bpy.data.libraries and not bpy.utils.blend_paths(packed=False)
    assert not bpy.data.sounds
    _check_steps(scene)
    _check_climb(scene)


_main()
