"""Check the packed city and glass from the saved camera without the original."""

import io
import math
import os
import pathlib
import runpy
import sys
import wave

import bpy
import bpy_extras.object_utils
import mathutils
import mathutils.bvhtree
import numpy


def _center(obj: bpy.types.Object) -> mathutils.Vector:
    """Measure the part in world space even if its origin is at the feet."""
    low, high = obj.bound_box[0], obj.bound_box[6]
    return obj.matrix_world @ (
        (mathutils.Vector(low) + mathutils.Vector(high)) / 2
    )


def _check_pose(scene: bpy.types.Scene, pane: bpy.types.Object) -> None:
    """Check the stance and that the hands meet on the camera side of the jacket."""
    jacket: mathutils.Vector = _center(scene.objects["Jacket"])
    assert scene.camera.location.y < jacket.y < pane.location.y
    hands: list[mathutils.Vector] = []
    for side in ("Left", "Right"):
        shoe: bpy.types.Object = scene.objects[f"{side} sole"]
        lowest: float = min(
            (shoe.matrix_world @ mathutils.Vector(p)).z for p in shoe.bound_box
        )
        assert abs(lowest) < 0.005
        hand: mathutils.Vector = _center(scene.objects[f"{side} hand"])
        assert hand.y < jacket.y - 0.1 and 0.85 < hand.z < 1.25
        assert 0.15 < _frame_height(scene, hand) < 0.39
        hands.append(hand)
    assert 0.025 < (hands[0] - hands[1]).length < 0.14


def _frame_height(scene: bpy.types.Scene, point: mathutils.Vector) -> float:
    """Return vertical position in the active shot, from bottom to top."""
    return bpy_extras.object_utils.world_to_camera_view(
        scene, scene.camera, point
    ).y


def _check_break(scene: bpy.types.Scene, last: int) -> None:
    """The last impact opens a hole and leaves the head caught in it."""
    head: bpy.types.Object = scene.objects["Head"]
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    glass: bpy.types.Object = scene.objects["Glass | 6 mm"]

    def skull() -> mathutils.Vector:
        """Track the casing centre independently of mesh density and the helmet."""
        return head.evaluated_get(graph).matrix_world.translation.copy()

    def world_mesh(part: bpy.types.Object) -> mathutils.bvhtree.BVHTree:
        """Test the actual cut faces and edges, including the inside lip."""
        obj: bpy.types.Object = part.evaluated_get(graph)
        matrix: mathutils.Matrix = obj.matrix_world
        return mathutils.bvhtree.BVHTree.FromPolygons(
            [matrix @ v.co for v in obj.data.vertices],
            [face.vertices[:] for face in obj.data.polygons],
        )

    scene.frame_set(last)
    view: bpy.types.Object = scene.camera
    for cue in (last - 6, last + 12, last + 36, scene.frame_end):
        scene.frame_set(cue)
        assert scene.camera == view, cue
    scene.frame_set(last)
    start: mathutils.Vector = skull()
    origin: mathutils.Vector = glass.matrix_world.inverted() @ start
    direction: mathutils.Vector = mathutils.Vector((0, 1, 0))
    scene.frame_set(last)
    assert glass.evaluated_get(graph).ray_cast(origin, direction)[0]
    scene.frame_set(last + 3)
    embedded: mathutils.Vector = skull()
    assert embedded.y - start.y > 0.09
    assert not glass.evaluated_get(graph).ray_cast(origin, direction)[0]
    hand: bpy.types.Object = scene.objects["Right hand"]
    raised: mathutils.Vector = _center(hand)
    shoulder: bpy.types.PoseBone = scene.objects["Performance"].pose.bones[
        "Left shoulder"
    ]
    braced: float = shoulder.head.z
    rim: mathutils.bvhtree.BVHTree = world_mesh(glass)
    shell: bpy.types.Object = scene.objects["Bob | Hard hat"]
    for frame in range(last, scene.frame_end + 1):
        scene.frame_set(frame)
        rest: mathutils.Vector = skull()
        assert not rim.overlap(world_mesh(head)), frame
        assert not rim.overlap(world_mesh(shell)), frame
        for side in ("Left", "Right"):
            ear: bpy.types.Object = scene.objects[f"Bob | {side} earpiece"]
            assert not rim.overlap(world_mesh(ear)), (frame, side)
        if frame < last + 3:
            continue
        assert rest.y > glass.location.y
        assert (rest - embedded).length < 0.035
        for name in (
            "Left hand",
            "Right hand",
            "Jacket",
            "Tie | blade",
            "Tie | knot",
        ):
            part: bpy.types.Object = scene.objects[name].evaluated_get(graph)
            world: mathutils.Matrix = part.matrix_world
            assert (
                max((world @ v.co).y for v in part.data.vertices)
                < glass.location.y - glass.dimensions.y / 2
            )
    # The tip of a surviving tooth supports the underside of the casing.
    # Sample the sharp side of the contact against the smooth face.
    surface: bpy.types.Object = glass.evaluated_get(graph)
    skull_surface: mathutils.bvhtree.BVHTree = world_mesh(head)
    lower: list[float] = [
        skull_surface.find_nearest(surface.matrix_world @ vertex.co)[3]
        for vertex in surface.data.vertices
        if (surface.matrix_world @ vertex.co).z < rest.z - 0.08
    ]
    assert min(lower) < 0.0005, min(lower)
    assert 1.38 < rest.z < 1.7
    final_view: mathutils.Matrix = scene.camera.matrix_world.copy()
    scene.frame_set(scene.frame_end - 21)
    assert scene.camera.matrix_world == final_view
    assert _frame_height(scene, _center(hand)) > 0.03
    assert (
        max(
            _frame_height(scene, shell.matrix_world @ v.co)
            for v in shell.data.vertices
        )
        < 0.98
    )
    scene.frame_set(scene.frame_end)
    assert braced - shoulder.head.z > 0.095, braced - shoulder.head.z
    assert (_center(hand) - raised).length > 0.07
    assert 0.25 < _frame_height(scene, rest) < 0.92
    for frame in (last, scene.frame_end):
        scene.frame_set(frame)
        surface: bpy.types.Object = glass.evaluated_get(graph)
        for layer in glass.children:
            if not layer.name.startswith(
                ("Fracture", "Drips", "Impact spray")
            ):
                continue
            evaluated: bpy.types.Object = layer.evaluated_get(graph)
            mesh: bpy.types.Mesh = evaluated.to_mesh()
            local: mathutils.Matrix = (
                surface.matrix_world.inverted() @ evaluated.matrix_world
            )
            try:
                for vertex in mesh.vertices:
                    point: mathutils.Vector = local @ vertex.co
                    point.y = -0.09
                    assert surface.ray_cast(point, direction)[0], (
                        frame,
                        layer.name,
                    )
            finally:
                evaluated.to_mesh_clear()


def _check_tie(scene: bpy.types.Scene) -> None:
    """Check that the knot is gripped on opposite sides in a shot inside the room."""
    knot: bpy.types.Object = scene.objects["Tie | knot"]
    right: bpy.types.Object = scene.objects["Right hand"]
    left: bpy.types.Object = scene.objects["Left hand"]
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()

    def grip() -> bool:
        """Require opposing fingertip contacts, not just a brush on the front."""
        cloth: bpy.types.Object = knot.evaluated_get(graph)
        hand: bpy.types.Object = right.evaluated_get(graph)
        transform: mathutils.Matrix = (
            cloth.matrix_world.inverted() @ hand.matrix_world
        )
        front: bool = False
        back: bool = False
        for vertex in hand.data.vertices:
            if vertex.co.z >= -0.07:
                continue
            close, point, normal, _ = cloth.closest_point_on_mesh(
                transform @ vertex.co, distance=0.003
            )
            if close:
                assert ((transform @ vertex.co) - point).dot(normal) >= -0.0005
                front |= normal.y > 0.4 and vertex.co.x < 0.04
                back |= normal.y < -0.4 and vertex.co.x > 0.04
        return front and back

    scene.frame_set(41)
    before: mathutils.Vector = knot.location.copy()
    assert before.x > 0.018 and before.z < 1.48
    for frame in range(54, 60):
        scene.frame_set(frame)
        assert (knot.location - before).length < 0.0005, frame
    scene.frame_set(67)
    loose: float = knot.location.z
    # A narrow four-in-hand fits between the collar points even when loose.
    assert knot.dimensions.x < 0.041
    for frame in range(62, 92):
        scene.frame_set(frame)
        assert grip(), frame
        assert scene.camera.location.y < 0
        if frame >= 79:
            assert 1.21 < _center(left).z < _center(right).z
            assert _frame_height(scene, _center(left)) > 0.12
        assert 0.2 < _frame_height(scene, _center(knot)) < 0.8
        heights: list[float] = [
            _frame_height(scene, knot.matrix_world @ v.co)
            for v in knot.data.vertices
        ]
        assert max(heights) - min(heights) > 0.125
    assert knot.location.z > loose + 0.018
    scene.frame_set(110)
    assert not grip()
    assert _center(left).z < 1.2
    # Check the free end too. A clean pinch can still pierce the silk on release.
    blade: bpy.types.Object = scene.objects["Tie | blade"]
    for frame in range(79, 97):
        scene.frame_set(frame)
        cloth = blade.evaluated_get(graph)
        hand = left.evaluated_get(graph)
        transform = cloth.matrix_world.inverted() @ hand.matrix_world
        assert any(
            cloth.closest_point_on_mesh(transform @ vertex.co, distance=0.003)[
                0
            ]
            for vertex in hand.data.vertices
            if vertex.co.z < -0.12
        ), frame
    for frame in range(109, 131):
        scene.frame_set(frame)
        cloth: bpy.types.Object = blade.evaluated_get(graph)
        hand: bpy.types.Object = right.evaluated_get(graph)
        transform: mathutils.Matrix = (
            cloth.matrix_world.inverted() @ hand.matrix_world
        )
        for vertex in hand.data.vertices:
            if vertex.co.z >= -0.07:
                continue
            p: mathutils.Vector = transform @ vertex.co
            close, nearest, normal, _ = cloth.closest_point_on_mesh(
                p, distance=0.012
            )
            if close:
                assert (p - nearest).dot(normal) >= -0.0005, frame
    scene.frame_set(204)
    assert abs(scene.camera.location.x - _center(right).x) > 0.9


def _samples(strip: bpy.types.SoundStrip) -> numpy.ndarray:
    """Measure the packed stereo sample at its sequencer gain."""
    with wave.open(io.BytesIO(strip.sound.packed_file.data)) as wav:
        assert wav.getframerate() == 48000 and wav.getnchannels() == 2
        raw: bytes = wav.readframes(wav.getnframes())
        return numpy.frombuffer(raw, dtype="<i2").reshape(-1, 2) * (
            strip.volume / 32768
        )


def _check_sound(scene: bpy.types.Scene, hits: list[int]) -> None:
    """Keep the contact audible from the attack through the release."""
    sounds = scene.sequence_editor.strips
    assert all(t.sound.packed_file and not t.mute for t in sounds)
    impacts: dict[int, numpy.ndarray] = {
        t.content_start: _samples(t) for t in sounds if t.channel == 2
    }
    splatters: dict[int, numpy.ndarray] = {
        t.content_start: _samples(t) for t in sounds if t.channel == 4
    }
    assert sorted(impacts) == sorted(splatters) == hits
    (shards,) = (t for t in sounds if t.channel == 3)
    assert shards.content_start == hits[-1]
    shatter: numpy.ndarray = _samples(shards)
    assert not shatter[:1920].any()
    assert numpy.std(shatter[96000:]) > 0.003
    assert numpy.std(shatter[9600:24000]) > 0.02
    attacks: list[float] = []
    for hit in hits:
        glass, wet = impacts[hit], splatters[hit]
        # Both layers start on the beat. The glass must leave room for the
        # wet attack, with enough energy after 50 ms to carry over the music.
        assert numpy.std(wet[:240]) > 0.08
        attack: float = float(numpy.std(wet[:1920]))
        attacks.append(attack)
        assert 0.04 < numpy.std(glass[:1920]) < 0.65 * attack
        assert numpy.std(wet[2400:9600]) > 0.07
        assert numpy.std(wet[19200:]) < 0.2 * attack
    # A glancing blow and a full throw should be distinguishable before the break.
    assert max(attacks[:-1]) > 1.6 * min(attacks[:-1])


def _check_motion(scene: bpy.types.Scene, pane: bpy.types.Object) -> None:
    """Check actual contact at the window, rapid travel and the return arc."""
    assert scene.frame_start == 1 and scene.frame_end == 779
    assert scene.render.fps == 24
    front: float = pane.location.y - pane.dimensions.y / 2
    hits: list[int] = sorted(
        m.frame for m in scene.timeline_markers if m.name.startswith("Impact")
    )
    assert len(hits) == 10 and hits[0] == 204
    _check_sound(scene, hits)
    sprays: list[bpy.types.Object] = [
        obj for obj in pane.children if obj.name.startswith("Impact spray")
    ]
    assert len(sprays) == len(hits)
    spans: list[float] = []
    for beat, spray in zip(
        hits, sorted(sprays, key=lambda obj: obj.name), strict=True
    ):
        scene.frame_set(beat)
        initial: float = spray.dimensions.length
        scene.frame_set(beat + 4)
        settled: float = spray.dimensions.length
        assert 0 < initial < settled * 0.85
        spans.append(settled)
    assert spans[0] < spans[-1] * 0.6
    foot: bpy.types.Object = scene.objects["Right sole"]
    planted: mathutils.Vector = _center(foot)
    head: bpy.types.Object = scene.objects["Head"]
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()

    shell: bpy.types.Object = scene.objects["Bob | Hard hat"]

    def gap(frame: int, fraction: float = 0) -> float:
        """Measure the nearest point of the posed head to the room side of the glass."""
        scene.frame_set(frame, subframe=fraction)
        assert (_center(foot) - planted).length < 0.001
        obj: bpy.types.Object = shell.evaluated_get(graph)
        transform: mathutils.Matrix = obj.matrix_world
        return front - max((transform @ v.co).y for v in obj.data.vertices)

    _check_tie(scene)
    scene.frame_set(hits[0] - 36)
    left: mathutils.Vector = _center(scene.objects["Left hand"])
    right: mathutils.Vector = _center(scene.objects["Right hand"])
    assert right.x - left.x > 0.4 and max(left.z, right.z) < 0.92
    # The expression stays fixed. The helmet and casing must move together.
    assert shell.parent == head
    assert 0.26 < shell.dimensions.x < 0.31
    for side in ("Left", "Right"):
        eye: bpy.types.Object = scene.objects[f"Bob | {side} eye"]
        assert eye.parent == head
        assert 0.044 < eye.dimensions.x < 0.062
        assert len(scene.objects[side + " fingers"].data.bones) == 16
    assert scene.objects["Bob | Smile"].parent == head
    scene.frame_set(113)
    assert _frame_height(scene, _center(shell)) > _frame_height(
        scene, _center(head)
    )
    for frame in (41, 53, 112, 128, 195, 340, 699):
        scene.frame_set(frame)
        assert (
            max(
                _frame_height(scene, shell.matrix_world @ v.co)
                for v in shell.data.vertices
            )
            < 0.99
        )
    # In the reverse shot, every near-plane corner must be in the clear
    # strip between the picture and the outside surface of the glazing.
    for frame in (305, 348, 420, 456, 477, 698, 709, 724, 742, 779):
        scene.frame_set(frame)
        camera: bpy.types.Object = scene.camera
        for corner in camera.data.view_frame(scene=scene):
            point: mathutils.Vector = camera.matrix_world @ (
                corner * (camera.data.clip_start / -corner.z)
            )
            assert (
                0.003 < point.y < scene.objects["City | artwork"].location.y
            ), (frame, point.y)
    approaches: list[float] = []
    recoveries: list[float] = []
    pitch: list[float] = []
    for index, hit in enumerate(hits):
        assert (hit - hits[0]) % 36 == 0
        # A short, fatigued strike can start much closer than the first.
        assert gap(hit - 6) > 0.14
        approaches.append(gap(hit - 1))
        assert approaches[-1] > 0.025
        assert sum(obj.dimensions.length > 0.001 for obj in sprays) == index
        assert 0.00 <= gap(hit) < 0.006
        skull: bpy.types.PoseBone = scene.objects["Performance"].pose.bones[
            "Skull"
        ]
        axis: mathutils.Vector = skull.tail - skull.head
        pitch.append(math.atan2(axis.y, axis.z))
        assert (
            sum(obj.dimensions.length > 0.001 for obj in sprays) == index + 1
        )
        if hit != hits[-1]:
            for step in range(1, 9):
                assert gap(hit + step // 4, (step % 4) / 4) > 0, (hit, step)
            assert gap(hit + 5) > 0.006
            recoveries.append(gap(hit + 18))
            assert recoveries[-1] > 0.04
    # Measure changes in speed at the pane and how far he can rise again.
    assert max(approaches) - min(approaches) > 0.065
    assert approaches[-1] > max(approaches[:-1])
    assert max(recoveries) - min(recoveries) > 0.15
    assert max(pitch) - min(pitch) > math.radians(12)
    _check_break(scene, hits[-1])
    scene.frame_set(1)


def _check_window() -> None:
    """Render a green card through the pane after removing the source file."""
    folder: pathlib.Path = pathlib.Path(os.environ["TEST_TMPDIR"])
    source: pathlib.Path = folder / "card.png"
    output: pathlib.Path = folder / "window.blend"
    card: bpy.types.Image = bpy.data.images.new("Card", width=200, height=101)
    card.generated_color = (0, 1, 0, 1)
    card.save(filepath=str(source))
    original: bytes = source.read_bytes()
    script, library = sys.argv[-2:]
    sys.argv = [script, "--", library, str(source), str(output)]
    runpy.run_path(script, run_name="__main__")
    source.unlink()
    bpy.ops.wm.open_mainfile(filepath=str(output), load_ui=False)

    scene: bpy.types.Scene = bpy.context.scene
    assert not bpy.data.libraries
    assert set(bpy.utils.blend_paths(absolute=False, packed=False)) <= {
        sound.filepath for sound in bpy.data.sounds if sound.packed_file
    }
    scene.render.resolution_percentage = 5
    scene.cycles.samples = 4
    scene.render.filepath = str(folder / "preview.png")
    bpy.ops.render.render(write_still=True)
    result: bpy.types.Image = bpy.data.images.load(scene.render.filepath)
    width, height = result.size
    # Sample the sky to the right of the observer's shoulder.
    sky: int = 4 * (width * (height // 2) + 3 * width // 5)
    red, green, blue = result.pixels[sky : sky + 3]
    assert green > 0.5 and max(red, blue) < 0.25

    camera: bpy.types.Object = scene.camera
    forward: mathutils.Vector = -camera.matrix_world.col[2].xyz
    graph: bpy.types.Depsgraph = bpy.context.evaluated_depsgraph_get()
    hit, _, _, _, pane, _ = scene.ray_cast(graph, camera.location, forward)
    assert hit and pane.dimensions.y > 0
    head: bpy.types.Object = scene.objects["Bob | Hard hat"]
    crown: mathutils.Vector = _center(head)
    crown.z += head.dimensions.z / 2
    sill: float = _center(pane).z - pane.dimensions.z / 2
    assert 1.65 < crown.z < 2.0
    assert 0.82 < _frame_height(scene, crown) < 0.96
    assert 0 < sill < 0.25
    assert 1.4 < pane.dimensions.x / crown.z < 2.1
    assert 2.4 < sill + pane.dimensions.z < 2.85
    _check_pose(scene, pane)
    # The window light should also reach the hand on top of the clasp.
    hand: mathutils.Vector = _center(scene.objects["Left hand"])
    point: mathutils.Vector = bpy_extras.object_utils.world_to_camera_view(
        scene, camera, hand
    )
    pixel: int = 4 * (width * int(height * point.y) + int(width * point.x))
    red, _, blue = result.pixels[pixel : pixel + 3]
    assert blue > red and blue > 0.15
    _check_motion(scene, pane)
    pane.hide_set(True)
    bpy.context.view_layer.update()
    hit, _, _, _, picture, _ = scene.ray_cast(graph, camera.location, forward)
    assert hit and picture != pane
    assert math.isclose(
        picture.dimensions.x / picture.dimensions.z, 200 / 101, rel_tol=1e-5
    )
    nodes: bpy.types.Nodes = picture.active_material.node_tree.nodes
    texture: bpy.types.ShaderNodeTexImage = next(
        node for node in nodes if node.type == "TEX_IMAGE"
    )
    assert texture.image.packed_file.data == original
    assert texture.image.packed_files[0].filepath.startswith("//")


if __name__ == "__main__":
    _check_window()
