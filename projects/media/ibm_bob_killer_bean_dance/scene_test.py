"""Verify the standalone dance, from the opening shoe shot to the finale."""

import math

import bpy
import bpy_extras.object_utils
import mathutils


def _cast(scene: bpy.types.Scene, frame: int) -> list[bpy.types.Object]:
    """Evaluate the performers enabled for rendering at a cut."""
    scene.frame_set(frame)
    return [
        obj
        for obj in scene.collection.children["Performers"].objects
        if obj.type == "MESH" and not obj.hide_render
    ]


def _screen_height(scene: bpy.types.Scene, frame: int, joint: str) -> float:
    """Project the centre of a moving shoe or hand onto the active camera."""
    (lead,) = _cast(scene, frame)
    group: int = lead.vertex_groups[joint].index
    skin: bpy.types.Object = lead.evaluated_get(
        bpy.context.evaluated_depsgraph_get()
    )
    points: list[mathutils.Vector] = [
        v.co
        for v in skin.data.vertices
        if any(g.group == group and g.weight > 0.99 for g in v.groups)
    ]
    assert points, joint
    centre: mathutils.Vector = sum(points, mathutils.Vector()) / len(points)
    pos: mathutils.Vector = bpy_extras.object_utils.world_to_camera_view(
        scene, scene.camera, skin.matrix_world @ centre
    )
    assert pos.z > 0 and 0 < pos.x < 1 and 0 < pos.y < 1, (frame, joint, pos)
    return pos.y


def _check_overhead(scene: bpy.types.Scene) -> None:
    """Keep the overhead shot clear of suspended lighting and baffles."""
    assert len(_cast(scene, 1919)) == 4
    camera: mathutils.Matrix = scene.camera.matrix_world
    direction: mathutils.Vector = -camera.col[2].xyz
    assert camera.translation.z > 5 and direction.z < -0.8
    hit, point, _, _, obj, _ = scene.ray_cast(
        bpy.context.evaluated_depsgraph_get(), camera.translation, direction
    )
    assert hit and point.z < 2.5, (scene.frame_current, obj, point)


def _check_support(scene: bpy.types.Scene) -> None:
    """Keep the supporting toe and palm planted during weight transfers."""
    lead: bpy.types.Object = scene.objects["01 | Cobalt | Rig"]
    scene.frame_set(115)
    foot: bpy.types.PoseBone = lead.pose.bones["foot.L"]
    plant: mathutils.Vector = lead.matrix_world @ foot.tail
    for frame in range(116, 140):
        scene.frame_set(frame)
        toe: mathutils.Vector = lead.matrix_world @ foot.tail
        assert 0.0 <= toe.z <= 0.05, (frame, toe)
        assert (toe.xy - plant.xy).length < 0.02, (frame, toe, plant)
    scene.frame_set(726)
    hand: bpy.types.PoseBone = lead.pose.bones["hand.R"]
    wrist: mathutils.Vector = lead.matrix_world @ hand.head
    for frame in range(727, 735):
        scene.frame_set(frame)
        base: mathutils.Vector = lead.matrix_world @ hand.head
        knuckle: mathutils.Vector = lead.matrix_world @ hand.tail
        assert 0.0 <= base.z < 0.07, (frame, base)
        assert abs(knuckle.z - base.z) < 0.02, (frame, base, knuckle)
        assert (base.xy - wrist.xy).length < 0.025, (frame, base, wrist)


def _check_turns(scene: bpy.types.Scene) -> None:
    """Track rapid changes of support within shots in metres per frame."""
    for frame, name in (
        (1737, "05 | Sky | Rig"),
        (2113, "01 | Cobalt | Rig"),
        (2151, "01 | Cobalt | Rig"),
        (3711, "01 | Cobalt | Rig"),
    ):
        dancer: bpy.types.Object = scene.objects[name]
        previous: dict[str, mathutils.Vector] = {}
        for sample in range(frame - 6, frame + 7):
            scene.frame_set(sample)
            for joint, limit in (
                ("pelvis", 0.12),
                ("head", 0.17),
                ("foot.R", 0.32),
                ("hand.L", 0.26),
                ("hand.R", 0.26),
            ):
                point: mathutils.Vector = (
                    dancer.matrix_world @ dancer.pose.bones[joint].tail
                )
                if joint in previous:
                    step: float = (point - previous[joint]).length
                    assert step < limit, (sample, name, joint, step)
                previous[joint] = point


def _check_performance(scene: bpy.types.Scene) -> None:
    """Check that the footwork and arm hits read in the shot."""
    for joint, start, peak in (("foot.R", 81, 137), ("hand.R", 158, 235)):
        low: float = _screen_height(scene, start, joint)
        high: float = _screen_height(scene, peak, joint)
        assert high - low > 0.1, (joint, low, high)
    lead: bpy.types.Object = scene.objects["01 | Cobalt | Rig"]
    scene.frame_set(235)
    head: float = lead.pose.bones["head"].tail.z
    assert min(lead.pose.bones[f"hand.{side}"].tail.z for side in "LR") > head
    scene.frame_set(274)
    assert lead.pose.bones["head"].tail.z < head * 0.6
    assert len(_cast(scene, 1319)) == 2
    _check_overhead(scene)
    assert len(_cast(scene, 3099)) == 2
    assert len(_cast(scene, 3839)) == 7
    finale: list[bpy.types.Object] = _cast(scene, 4178)
    assert len(finale) == 10
    assert scene.camera.matrix_world.translation.z < 2
    colors: set[tuple[float, ...]] = set()
    for dancer in finale:
        lacquer: bpy.types.Material = next(
            slot.material
            for slot in dancer.material_slots
            if slot.material and slot.material.name.endswith("lacquer")
        )
        shader: bpy.types.Node = lacquer.node_tree.nodes["Principled BSDF"]
        colors.add(tuple(shader.inputs["Base Color"].default_value))
    assert len(colors) == len(finale), colors


def _check_floorwork(scene: bpy.types.Scene) -> None:
    """Check the landing between flips and a full turn on the upper back."""
    dancer: bpy.types.Object = scene.objects["02 | Turquoise | Rig"]
    for frame in (1685, 1705, 1725):
        scene.frame_set(frame)
        head: float = (dancer.matrix_world @ dancer.pose.bones["head"].tail).z
        for side in "LR":
            shoe: float = (
                dancer.matrix_world @ dancer.pose.bones[f"foot.{side}"].tail
            ).z
            if frame == 1705:
                assert head > 1 and shoe < 0.1, (frame, head, shoe)
            else:
                assert shoe > head + 0.6, (frame, head, shoe)

    solo: bpy.types.Object = scene.objects["05 | Sky | Rig"]
    previous: mathutils.Vector | None = None
    rotation: float = 0.0
    for frame in range(3898, 3931, 4):
        scene.frame_set(frame)
        top: mathutils.Vector = (
            solo.matrix_world @ solo.pose.bones["head"].tail
        )
        hips: mathutils.Vector = (
            solo.matrix_world @ solo.pose.bones["pelvis"].head
        )
        assert top.z < 0.4 and hips.z < 0.4, (frame, top, hips)
        axis: mathutils.Vector = (top - hips).xy
        if previous is not None:
            rotation += axis.angle_signed(previous)
        previous = axis
    assert rotation > math.tau, rotation


def _check_lights(scene: bpy.types.Scene) -> None:
    """Keep the status lights pulsing on the opening and closing downbeats."""
    lamps: bpy.types.Material = bpy.data.materials["Lab | Blue pilot"]
    shader: bpy.types.Node = lamps.node_tree.nodes["Principled BSDF"]
    for beat in (0, 144):
        frame: int = 1 + round((0.106 + beat * 60 / 102) * scene.render.fps)
        scene.frame_set(frame)
        peak: float = shader.inputs["Emission Strength"].default_value
        scene.frame_set(frame + 14)
        trough: float = shader.inputs["Emission Strength"].default_value
        assert peak > 2 * trough > 0, (frame, peak, trough)


def _check_scene() -> None:
    """Ensure the silent scene opens without either source recording."""
    scene: bpy.types.Scene = bpy.context.scene
    assert (scene.frame_start, scene.frame_end) == (1, 4178)
    assert scene.render.fps / scene.render.fps_base == 48
    assert scene.camera and scene.camera.type == "CAMERA"
    assert not bpy.data.sounds and not bpy.data.movieclips
    assert not scene.sequence_editor or not scene.sequence_editor.strips
    assert not bpy.utils.blend_paths(packed=False)
    assert any(
        obj.name.endswith("Machine bank") and not obj.hide_render
        for obj in scene.objects
    )
    _check_lights(scene)
    _check_performance(scene)
    _check_support(scene)
    _check_turns(scene)
    _check_floorwork(scene)
    if scene.render.use_motion_blur:
        # A centred exposure sees the previous camera position across a cut.
        assert scene.render.motion_blur_position == "START"


_check_scene()
