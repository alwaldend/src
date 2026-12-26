"""Check the self-contained studio portrait and the reusable character in Blender."""

import math

import bpy
import bpy_extras.object_utils
import mathutils.bvhtree


def _check_framing(
    scene: bpy.types.Scene,
    camera: bpy.types.Object,
    objects: list[bpy.types.Object],
) -> None:
    """Check that the camera can see the full extent of the requested parts."""
    for obj in objects:
        if obj.type != "MESH":
            continue
        for corner in obj.bound_box:
            point: mathutils.Vector = obj.matrix_world @ mathutils.Vector(
                corner
            )
            frame: mathutils.Vector = (
                bpy_extras.object_utils.world_to_camera_view(
                    scene, camera, point
                )
            )
            assert frame.z > 0 and 0 < frame.x < 1 and 0 < frame.y < 1, (
                camera.name,
                obj.name,
                frame,
            )


def _neutral(rig: bpy.types.Object) -> None:
    """Clear the studio pose before measuring changes from rest."""
    for bone in rig.pose.bones:
        bone.matrix_basis = mathutils.Matrix.Identity(4)
    bpy.context.view_layer.update()


def _surface(obj: bpy.types.Object) -> mathutils.bvhtree.BVHTree:
    """Compare deformed surfaces in world space across different parents."""
    mesh: bpy.types.Object = obj.evaluated_get(
        bpy.context.evaluated_depsgraph_get()
    )
    return mathutils.bvhtree.BVHTree.FromPolygons(
        [mesh.matrix_world @ v.co for v in mesh.data.vertices],
        [tuple(face.vertices) for face in mesh.data.polygons],
    )


def _check_collar(scene: bpy.types.Scene, rig: bpy.types.Object) -> None:
    """Keep the collar clear at both ends of a nod."""
    head: bpy.types.PoseBone = rig.pose.bones["head"]
    for pitch in (22, -20):
        head.rotation_euler.x = math.radians(pitch)
        bpy.context.view_layer.update()
        shell: mathutils.bvhtree.BVHTree = _surface(
            scene.objects["Shell | Porcelain"]
        )
        for name in (
            "Shirt | Collar stand",
            "Jacket | Shaped body",
            "Jacket | Gorge.L",
            "Jacket | Gorge.R",
            "Collar.L",
            "Collar.R",
        ):
            assert not shell.overlap(_surface(scene.objects[name])), (
                pitch,
                name,
            )
    _neutral(rig)


def _edge_lengths(obj: bpy.types.Object) -> list[float]:
    """Measure the subdivided cloth after skinning."""
    mesh: bpy.types.Mesh = obj.evaluated_get(
        bpy.context.evaluated_depsgraph_get()
    ).data
    points: list[mathutils.Vector] = [v.co.copy() for v in mesh.vertices]
    return [
        (points[i] - points[j]).length
        for i, j in (edge.vertices for edge in mesh.edges)
    ]


def _check_sleeves(scene: bpy.types.Scene, rig: bpy.types.Object) -> None:
    """Catch local spikes at the armhole, ignoring submillimetre trim."""
    for side in ("L", "R"):
        sleeve: bpy.types.Object = scene.objects[f"Jacket | Sleeve.{side}"]
        rest: list[float] = _edge_lengths(sleeve)
        rig.pose.bones[f"upper_arm.{side}"].rotation_euler.x = math.radians(30)
        bpy.context.view_layer.update()
        stretch: float = max(
            after / before
            for before, after in zip(rest, _edge_lengths(sleeve), strict=True)
            if before >= 0.0007
        )
        assert stretch < 2, (sleeve.name, stretch)
        _neutral(rig)


def _clearance(obj: bpy.types.Object) -> float:
    """Measure clearance from the lowest point on the shoe to the floor."""
    return min((obj.matrix_world @ v.co).z for v in obj.data.vertices)


def _check_stance(scene: bpy.types.Scene, rig: bpy.types.Object) -> None:
    """Keep ankles planted and socks inside the trouser legs through a bend."""
    bones: bpy.types.bpy_prop_collection = rig.pose.bones
    heels: dict[str, bpy.types.Object] = {
        side: scene.objects[f"Oxford {side} · stacked heel"]
        for side in ("L", "R")
    }
    for offset in (0, 0.02, -0.05):
        bones["pelvis"].location.y = offset
        bpy.context.view_layer.update()
        pants: mathutils.bvhtree.BVHTree = _surface(
            scene.objects["Trousers · pressed wool"]
        )
        for side in ("L", "R"):
            ankle: mathutils.Vector = bones[f"shin.{side}"].tail
            target: mathutils.Vector = bones[f"foot.{side}"].head
            assert (ankle - target).length < 0.001, (side, offset)
            assert abs(_clearance(heels[side])) < 0.001, (side, offset)
            sock: bpy.types.Object = scene.objects[f"Hosiery · {side}"]
            assert not pants.overlap(_surface(sock)), (sock.name, offset)
    _neutral(rig)
    bones["toe.L"].rotation_euler.x = math.radians(10)
    bpy.context.view_layer.update()
    assert _clearance(heels["L"]) > 0.03
    assert abs(_clearance(scene.objects["Oxford L · outsole"])) < 0.001
    assert abs(_clearance(heels["R"])) < 0.001
    _neutral(rig)


def _check_blink(scene: bpy.types.Scene, pivot: bpy.types.Object) -> None:
    """Check that the blink closes both eyes with script execution disabled."""
    eyes: list[bpy.types.Object] = [
        scene.objects["Lens.L"],
        scene.objects["Lens.R"],
    ]
    assert pivot["blink"] == 0
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    heights: list[float] = [
        eye.evaluated_get(graph).dimensions.z for eye in eyes
    ]
    pivot["blink"] = 1.0
    pivot.update_tag()
    bpy.context.view_layer.update()
    for eye, height in zip(eyes, heights, strict=True):
        assert eye.evaluated_get(graph).dimensions.z < height * 0.25, eye.name
    pivot["blink"] = 0.0
    pivot.update_tag()
    bpy.context.view_layer.update()


def _check_pose(scene: bpy.types.Scene, rig: bpy.types.Object) -> None:
    """Pose the character in memory and check rigid and cloth motion."""
    bones: bpy.types.bpy_prop_collection = rig.pose.bones
    lens: bpy.types.Object = scene.objects["Lens.L"]
    fingertip: bpy.types.Object = scene.objects["Index 03.R"]
    shoe: bpy.types.Object = scene.objects["Oxford · L"]
    planted: bpy.types.Object = scene.objects["Oxford · R"]
    anchor: mathutils.Vector = planted.matrix_world.translation.copy()
    sleeve: bpy.types.Object = scene.objects["Jacket | Sleeve.R"]
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    before: list[mathutils.Vector] = [
        obj.matrix_world.translation.copy() for obj in (lens, fingertip, shoe)
    ]
    cuff: mathutils.Vector = (
        sleeve.evaluated_get(graph).data.vertices[0].co.copy()
    )
    bones["head"].rotation_euler.z = math.radians(15)
    bones["index.01.R"].rotation_euler.x = math.radians(25)
    bones["foot.L"].location.z = 0.035
    bpy.context.view_layer.update()
    for obj, start in zip((lens, fingertip, shoe), before, strict=True):
        assert (obj.matrix_world.translation - start).length > 0.01, obj.name
    bones["forearm.R"].rotation_euler.x = math.radians(25)
    bpy.context.view_layer.update()
    assert (
        sleeve.evaluated_get(graph).data.vertices[0].co - cuff
    ).length > 0.05
    bones["pelvis"].location.y = -0.02
    bpy.context.view_layer.update()
    assert (planted.matrix_world.translation - anchor).length < 0.0001
    for side in ("L", "R"):
        assert (
            bones[f"shin.{side}"].tail - bones[f"foot.{side}"].head
        ).length < 0.001
    _neutral(rig)
    assert (
        sleeve.evaluated_get(graph).data.vertices[0].co - cuff
    ).length < 0.0001


def _check_keyframes(scene: bpy.types.Scene, rig: bpy.types.Object) -> None:
    """Make sure a keyed head turn carries the helmet between poses."""
    head: bpy.types.PoseBone = rig.pose.bones["head"]
    brim: bpy.types.Object = scene.objects["Helmet | Rolled bill"]
    start: mathutils.Quaternion = brim.matrix_world.to_quaternion()
    head.keyframe_insert(data_path="rotation_euler", frame=1)
    head.rotation_euler.y = 0.4
    head.keyframe_insert(data_path="rotation_euler", frame=13)
    scene.frame_set(7)
    turn: float = (
        brim.matrix_world.to_quaternion().rotation_difference(start).angle
    )
    assert 0.1 < turn < 0.3


def _check_character() -> None:
    """Confirm the character is portable and each moving assembly has a pivot."""
    scene: bpy.types.Scene = bpy.context.scene
    assert bpy.data.filepath and scene.render.engine == "CYCLES"
    assert (
        not bpy.data.libraries and not bpy.data.sounds and not bpy.data.texts
    )
    assert not bpy.data.actions
    assert not [
        image
        for image in bpy.data.images
        if image.filepath and not image.packed_file
    ]
    assert not scene.sequence_editor or not scene.sequence_editor.strips
    character: bpy.types.Collection = bpy.data.collections[
        "Character | IBM Bob"
    ]
    parts: list[bpy.types.Object] = list(character.all_objects)
    root: bpy.types.Object = scene.objects["Bob | Root"]
    assert {root} == {obj for obj in parts if obj.parent is None}
    assert all(obj.type not in {"CAMERA", "LIGHT"} for obj in parts)
    pivot: bpy.types.Object = scene.objects["Head | Pivot"]
    for name in ("Lens.L", "Lens.R", "Smile", "Shell | Porcelain"):
        assert scene.objects[name].parent == pivot
    helmet: bpy.types.Object = scene.objects["Helmet | Fit"]
    assert not any(obj.name.startswith("Drops |") for obj in parts)
    assert not any("Condensation" in mat.name for mat in bpy.data.materials)
    rig: bpy.types.Object = scene.objects["Bob | Rig"]
    assert rig.type == "ARMATURE" and rig.parent == root
    assert pivot.parent == rig and pivot.parent_bone == "head"
    assert helmet.parent == rig and helmet.parent_bone == "helmet"
    _check_framing(
        scene,
        scene.camera,
        [
            *pivot.children_recursive,
            *helmet.children_recursive,
            scene.objects["Tie | Windsor"],
        ],
    )
    _check_framing(scene, scene.objects["02 | Full length"], parts)
    _neutral(rig)
    for limb in ("upper_arm", "forearm", "thigh", "shin"):
        assert math.isclose(
            rig.data.bones[f"{limb}.L"].length,
            rig.data.bones[f"{limb}.R"].length,
            abs_tol=0.0001,
        ), limb
    _check_pose(scene, rig)
    _check_stance(scene, rig)
    _check_sleeves(scene, rig)
    _check_collar(scene, rig)
    _check_blink(scene, pivot)
    _check_keyframes(scene, rig)


_check_character()
