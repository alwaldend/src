"""Exercise saved actions and independent pose controls after a clean append."""

import math
import pathlib
import shutil
import sys
import tempfile

import bpy
import mathutils
import mathutils.bvhtree


def _centre(name: str) -> mathutils.Vector:
    """Return the centre of an evaluated mesh in scene coordinates."""
    obj: bpy.types.Object = bpy.data.objects[name].evaluated_get(
        bpy.context.evaluated_depsgraph_get()
    )
    corners: list[mathutils.Vector] = [
        obj.matrix_world @ mathutils.Vector(corner) for corner in obj.bound_box
    ]
    return sum(corners, mathutils.Vector()) / len(corners)


def _exercise(rig: bpy.types.Object, action: bpy.types.Action) -> None:
    """Check that the head turns, the stuffed arm lifts and the seated base stays put."""
    animation: bpy.types.AnimData = rig.animation_data
    animation.action = action
    animation.action_slot = action.slots[0]
    scene: bpy.types.Scene = bpy.context.scene
    scene.frame_set(1)
    eye: str = "Stitch · Right eye inner"
    planted: tuple[str, ...] = ("Boot.L", "Boot.R", "Seated core")
    names: tuple[str, ...] = ("Mitten.R", "Mitten.L", eye, "Cravat", *planted)
    rest: dict[str, mathutils.Vector] = {name: _centre(name) for name in names}
    yaw: float = 0.0
    lift: float = 0.0
    left_lift: float = 0.0
    eye_motion: float = 0.0
    weight_shift: float = 0.0
    frames: tuple[int, ...] = (1, 14, 25, 36, 46, 56, 72)
    if action.name == "Head turn":
        # The descending tail can cut through a loop between two clean poses.
        frames = tuple(range(1, 73))
    for frame in frames:
        scene.frame_set(frame)
        _check_edges(action.name, frame)
        head: bpy.types.PoseBone = rig.pose.bones["Head"]
        turn: float = (
            (head.matrix @ head.bone.matrix_local.inverted()).to_euler().z
        )
        yaw = max(yaw, abs(turn))
        lift = max(lift, _centre("Mitten.R").z - rest["Mitten.R"].z)
        left_lift = max(left_lift, _centre("Mitten.L").z - rest["Mitten.L"].z)
        eye_motion = max(eye_motion, (_centre(eye) - rest[eye]).length)
        weight_shift = max(
            weight_shift, (_centre("Cravat") - rest["Cravat"]).length
        )
        for name in (
            names if frame == 72 or action.name == "Seated" else planted
        ):
            if (_centre(name) - rest[name]).length > 1e-5:
                raise ValueError(
                    f"{action.name} displaced {name} at frame {frame}"
                )
    turns: bool = action.name in {"Head turn", "Hello"}
    waves: bool = action.name in {"Wave", "Hello"}
    if (yaw > math.radians(10)) != turns or (turns and eye_motion < 0.005):
        raise ValueError(f"Incorrect head motion in {action.name}")
    if waves and weight_shift < 0.002:
        raise ValueError(f"Rigid torso throughout {action.name}")
    if (lift > 0.012) != waves:
        raise ValueError(f"Incorrect sleeve motion in {action.name}")
    if (left_lift > 0.012) != (action.name == "Hello"):
        raise ValueError(f"Incorrect second arm motion in {action.name}")


def _surface(name: str) -> mathutils.bvhtree.BVHTree:
    """Compare deformed cloth and hair in the same world coordinates."""
    obj: bpy.types.Object = bpy.data.objects[name].evaluated_get(
        bpy.context.evaluated_depsgraph_get()
    )
    return mathutils.bvhtree.BVHTree.FromPolygons(
        [obj.matrix_world @ vertex.co for vertex in obj.data.vertices],
        [tuple(face.vertices) for face in obj.data.polygons],
    )


def _check_folds(name: str, frame: int) -> None:
    """Reject folds where opposite faces of a moving ribbon cross."""
    mesh: bpy.types.Mesh = (
        bpy.data.objects[name]
        .evaluated_get(bpy.context.evaluated_depsgraph_get())
        .data
    )
    mesh.calc_loop_triangles()
    faces: list[tuple[int, ...]] = [
        tuple(triangle.vertices) for triangle in mesh.loop_triangles
    ]
    # Test in local millimetres to resolve thin cloth at doll scale.
    surface: mathutils.bvhtree.BVHTree = (
        mathutils.bvhtree.BVHTree.FromPolygons(
            [1000 * vertex.co for vertex in mesh.vertices],
            faces,
            all_triangles=True,
        )
    )
    for first, second in surface.overlap(surface):
        if first < second and set(faces[first]).isdisjoint(faces[second]):
            raise ValueError(f"{name} folds through itself at frame {frame}")


def _check_edges(action: str, frame: int) -> None:
    """Keep the bow trim clear of its tails and the lace above the feet."""
    if action == "Seated" and frame == 1:
        seat: mathutils.bvhtree.BVHTree = _surface("Seated core")
        if seat.overlap(_surface("Petal skirt")):
            raise ValueError("Seat breaks through the back of the skirt")
    for side in ("L", "R"):
        if action == "Head turn":
            _check_folds(f"Bow streamer.{side}", frame)
        fringe: str = f"Bow gathered fringe.{side}"
        loop: mathutils.bvhtree.BVHTree = _surface(fringe)
        for panel in (
            "Bow streamer",
            "Bow streamer trim 0",
            "Bow streamer trim 1",
        ):
            tail: str = f"{panel}.{side}"
            if loop.overlap(_surface(tail)):
                raise ValueError(
                    f"{fringe} intersects {tail} in {action} at {frame}"
                )
        if action == "Seated" and frame == 1:
            foot: mathutils.bvhtree.BVHTree = _surface(f"Boot.{side}")
            for name in ("Petal skirt", "Lace gathered hem"):
                if foot.overlap(_surface(name)):
                    raise ValueError(f"Boot.{side} breaks through {name}")


def _raised_sleeves(rig: bpy.types.Object, degrees: int) -> None:
    """Keep the back of the hair clear during a wave with the head turned."""
    for side, sign in (("R", 1), ("L", -1)):
        arm: bpy.types.PoseBone = rig.pose.bones[f"Sleeve.{side}"]
        rest: mathutils.Quaternion = arm.bone.matrix_local.to_quaternion()
        lift: float = math.radians(sign * 44)
        arm.rotation_quaternion = (
            rest.inverted()
            @ mathutils.Quaternion((0, 0, 1), 0.215 * lift)
            @ mathutils.Quaternion((0, 1, 0), -lift)
            @ rest
        )
        bpy.context.view_layer.update()
        sleeve: mathutils.bvhtree.BVHTree = _surface(arm.name)
        for panel in bpy.context.scene.objects:
            if panel.name.startswith(("Crown", "Nape ")) and sleeve.overlap(
                _surface(panel.name)
            ):
                raise ValueError(
                    f"{panel.name} clips raised {arm.name} at {degrees}° yaw"
                )
        arm.rotation_quaternion = mathutils.Quaternion()
    bpy.context.view_layer.update()


def _manual_turn(rig: bpy.types.Object) -> None:
    """Turn only the head, then check that the artist can adjust each lock."""
    bpy.context.scene.frame_set(1)
    rig.animation_data.action = None
    for bone in rig.pose.bones:
        bone.matrix_basis = mathutils.Matrix.Identity(4)
    head: bpy.types.PoseBone = rig.pose.bones["Head"]
    rest: mathutils.Quaternion = head.bone.matrix_local.to_quaternion()
    for degrees in (-10, 10, -15, 15, -20, 20):
        yaw: float = math.radians(degrees)
        turn: mathutils.Quaternion = mathutils.Quaternion((0, 0, 1), yaw)
        head.rotation_quaternion = rest.inverted() @ turn @ rest
        bpy.context.view_layer.update()
        actual: float = (
            (head.matrix @ head.bone.matrix_local.inverted()).to_euler().z
        )
        if not math.isclose(actual, yaw, abs_tol=1e-5):
            raise ValueError(f"Head did not turn {degrees} degrees")
        for side in ("L", "R"):
            name: str = f"Temple ribbon.{side}"
            hair: mathutils.bvhtree.BVHTree = _surface(name)
            for part in ("Sleeve", "Mitten"):
                arm: str = f"{part}.{side}"
                if hair.overlap(_surface(arm)):
                    raise ValueError(f"{name} clips {arm} at {degrees}° yaw")
        if abs(degrees) == 20:
            _raised_sleeves(rig, degrees)
            side = "R" if degrees > 0 else "L"
            lock: bpy.types.PoseBone = rig.pose.bones[f"Lock.{side}"]
            ribbon: str = f"Temple ribbon.{side}"
            before: mathutils.Vector = _centre(ribbon)
            lock.rotation_quaternion = mathutils.Quaternion(
                (1, 0, 0), math.radians(7)
            )
            bpy.context.view_layer.update()
            if (_centre(ribbon) - before).length < 0.001:
                raise ValueError(f"{lock.name} lost manual control")
            lock.rotation_quaternion = mathutils.Quaternion()


def _area(name: str) -> float:
    """Measure the fabric in the deformed mesh, including hidden folds."""
    obj: bpy.types.Object = bpy.data.objects[name].evaluated_get(
        bpy.context.evaluated_depsgraph_get()
    )
    return sum(face.area for face in obj.data.polygons)


def _released_bow() -> None:
    """Keep the back of each loop clear of the hair beyond the sewn knot."""
    crown: mathutils.bvhtree.BVHTree = _surface("Crown")
    knot: mathutils.Vector = _centre("Bow knot")
    for side in ("R", "L"):
        wing: str = f"Bow wing.{side}"
        loop: bpy.types.Object = bpy.data.objects[wing].evaluated_get(
            bpy.context.evaluated_depsgraph_get()
        )
        for face, _ in _surface(wing).overlap(crown):
            point: mathutils.Vector = (
                loop.matrix_world @ loop.data.polygons[face].center
            )
            if (point - knot).length > 0.025:
                raise ValueError(
                    f"{wing} cuts through the hair beyond the knot"
                )
        if crown.overlap(_surface(f"Bow streamer trim 1.{side}")):
            raise ValueError(f"Outer {side} trim sinks into the crown")


def _fringe() -> None:
    """Keep the sewn roots attached when the reusable head is appended."""
    crown: mathutils.bvhtree.BVHTree = _surface("Crown")
    for side in ("R", "L"):
        for part in ("Bang", "Side panel"):
            name: str = f"Crown · {part}.{side}"
            if not crown.overlap(_surface(name)):
                raise ValueError(f"{name} has pulled away from the head")


def _drape(rig: bpy.types.Object) -> None:
    """Fold the bow without stretching its tails or resizing the arms."""
    panels: tuple[str, ...] = (
        "Bow streamer.R",
        "Bow streamer.L",
        "Sleeve.R",
        "Sleeve.L",
        "Mitten.R",
        "Mitten.L",
    )
    if "Drape" not in rig:
        raise ValueError("The ribbon control is missing")
    rig.animation_data.action = None
    for bone in rig.pose.bones:
        bone.matrix_basis = mathutils.Matrix.Identity(4)
    rig["Drape"] = 0.0
    rig.update_tag()
    bpy.context.view_layer.update()
    upright: dict[str, mathutils.Vector] = {n: _centre(n) for n in panels}
    cloth: dict[str, float] = {n: _area(n) for n in panels}
    for value in (0.25, 0.5, 0.75, 1.0, 0.0):
        rig["Drape"] = value
        rig.update_tag()
        bpy.context.view_layer.update()
        if value == 1.0:
            _released_bow()
        skirt: mathutils.bvhtree.BVHTree = _surface("Petal skirt")
        for name in panels:
            change: mathutils.Vector = _centre(name) - upright[name]
            tail: bool = name.startswith("Bow streamer")
            if tail and value == 1.0 and change.z > -0.01:
                raise ValueError(f"{name} did not fall when released")
            if (not tail or not value) and change.length > 1e-5:
                raise ValueError(f"{name} left its rest pose at Drape {value}")
            if not math.isclose(
                _area(name), cloth[name], rel_tol=0.05 if tail else 1e-5
            ):
                raise ValueError(f"{name} stretches at Drape {value}")
            if name.startswith("Sleeve") and skirt.overlap(_surface(name)):
                raise ValueError(f"{name} clips the skirt at Drape {value}")


def _append() -> None:
    """Leave the studio behind and verify the collection works without its source."""
    model: pathlib.Path = pathlib.Path(sys.argv[-1]).resolve(strict=True)
    bpy.ops.wm.read_factory_settings(use_empty=True)
    with tempfile.TemporaryDirectory() as source:
        copy: pathlib.Path = pathlib.Path(source).resolve() / "source.blend"
        shutil.copyfile(model, copy)
        with bpy.data.libraries.load(str(copy), link=False) as (_, data):
            data.collections = ["Reimu • Plush"]
    bpy.context.scene.collection.children.link(data.collections[0])
    bpy.context.view_layer.update()
    # Blender records append provenance on local IDs. Reopening drops the
    # temporary library and leaves only these optional weak references.
    with tempfile.TemporaryDirectory() as folder:
        saved: pathlib.Path = pathlib.Path(folder) / "appended.blend"
        bpy.ops.wm.save_as_mainfile(filepath=str(saved))
        bpy.ops.wm.open_mainfile(filepath=str(saved), use_scripts=False)
        paths: list[pathlib.Path] = [
            pathlib.Path(path).resolve()
            for path in bpy.utils.blend_paths(absolute=True)
        ]
    weak: int = sum(
        item.library_weak_reference is not None for item in bpy.data.user_map()
    )
    if bpy.data.libraries or len(paths) != weak or set(paths) - {copy}:
        raise ValueError("The collection requires external data")


def _switch_and_reopen() -> bpy.types.Object:
    """Check that the user's choice of action survives saving the file."""
    # Switching away from the greeting can orphan it. The old action
    # stays visible in the editor until the file is saved and reopened.
    rig: bpy.types.Object = bpy.data.objects["ReimuFumoRig"]
    if rig.animation_data.action != bpy.data.actions["Hello"]:
        raise ValueError("The greeting must be active after append")
    rig.animation_data.action = bpy.data.actions["Wave"]
    with tempfile.TemporaryDirectory() as folder:
        switched: pathlib.Path = pathlib.Path(folder) / "switched.blend"
        bpy.ops.wm.save_as_mainfile(filepath=str(switched))
        bpy.ops.wm.open_mainfile(filepath=str(switched), use_scripts=False)
    rig = bpy.data.objects["ReimuFumoRig"]
    if rig.animation_data.action != bpy.data.actions["Wave"]:
        raise ValueError("Switched action did not remain active")
    return rig


def _switch_mid_pose(rig: bpy.types.Object) -> None:
    """A clip must give the same pose regardless of the previous action."""
    names: tuple[str, ...] = (
        "Mitten.R",
        "Mitten.L",
        "Sleeve.R",
        "Sleeve.L",
        "Bow streamer.R",
        "Crown",
    )
    scene: bpy.types.Scene = bpy.context.scene

    def select(action: bpy.types.Action, frame: int) -> None:
        """Evaluate the chosen action with its own slot at the given frame."""
        rig.animation_data.action = action
        rig.animation_data.action_slot = action.slots[0]
        scene.frame_set(frame)

    for action in bpy.data.actions:
        select(bpy.data.actions["Hello"], 1)
        select(action, 36)
        expected: dict[str, mathutils.Vector] = {n: _centre(n) for n in names}
        for previous in bpy.data.actions:
            if previous == action:
                continue
            select(previous, 36)
            select(action, 36)
            for name in names:
                if (_centre(name) - expected[name]).length > 1e-5:
                    raise ValueError(
                        f"{previous.name} affects {name} in {action.name}"
                    )


def _main() -> None:
    """Check action retention and exercise the rig after the artist switches clips."""
    _append()
    expected: set[str] = {"Seated", "Head turn", "Wave", "Hello"}
    if set(bpy.data.actions.keys()) != expected:
        raise ValueError("Missing or unexpected actions after append")
    rig: bpy.types.Object = _switch_and_reopen()
    missing: set[str] = expected - set(bpy.data.actions.keys())
    failures: list[str] = []
    if missing:
        failures.append(f"Actions lost after switching: {sorted(missing)}")
    else:
        _switch_mid_pose(rig)
    for obj in bpy.context.scene.objects:
        if obj != rig and (obj.type != "MESH" or obj.find_armature() != rig):
            raise ValueError(f"Unexpected or unbound object {obj.name}")
    for action in bpy.data.actions:
        try:
            _exercise(rig, action)
        except ValueError as error:
            failures.append(str(error))
    _fringe()
    for check in (_manual_turn, _drape):
        try:
            check(rig)
        except ValueError as error:
            failures.append(str(error))
    if failures:
        raise ValueError("\n".join(failures))


if __name__ == "__main__":
    _main()
