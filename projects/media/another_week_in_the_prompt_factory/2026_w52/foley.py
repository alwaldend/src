"""Mix and pack the Sunrise sound cues for editing in Blender's sequencer."""

import math
import pathlib
import tempfile
import wave

import bpy
import numpy

_RATE: int = 48000
"""Stereo mix sample rate in Hz."""


def _noise(
    rng: numpy.random.Generator, length: int, width: int
) -> numpy.ndarray:
    """Smooth independent noise bursts to separate the thud, spray and glass."""
    kernel: numpy.ndarray = numpy.hanning(width)
    return numpy.convolve(
        rng.standard_normal(length), kernel, "same"
    ) / numpy.linalg.norm(kernel)


def _impact(seed: int) -> numpy.ndarray:
    """Layer a falling thud, a short slap and the modes of the window."""
    rng: numpy.random.Generator = numpy.random.default_rng(seed)
    t: numpy.ndarray = numpy.arange(_RATE * 3 // 4) / _RATE
    phase: numpy.ndarray = math.tau * t
    pitch: float = rng.uniform(0.94, 1.07)
    body: numpy.ndarray = numpy.sin(
        pitch * (74 * phase + 12 * (1 - numpy.exp(-81 * t)))
    )
    sound: numpy.ndarray = (
        body + 0.42 * _noise(rng, len(t), 120)
    ) * numpy.exp(-19 * t)
    sound += 0.62 * _noise(rng, len(t), 32) * numpy.exp(-43 * t)
    # A wet double transient, then scattered small taps against the glass.
    for delay, gain in (
        (0, 0.9),
        (0.008, 0.65),
        (0.023, 0.36),
        (0.051, 0.18),
    ):
        pulse: numpy.ndarray = _noise(rng, len(t), 11) * numpy.exp(-135 * t)
        sound += gain * numpy.roll(pulse, int(_RATE * delay * pitch))
    for frequency, gain, decay in (
        (213, 0.54, 18),
        (408, 0.3, 24),
        (1060, 0.18, 19),
        (2135, 0.13, 12),
        (3516, 0.09, 15),
    ):
        tone: numpy.ndarray = numpy.sin(
            phase * frequency * rng.uniform(0.99, 1.01)
        )
        sound += gain * tone * numpy.exp(-decay * t)
    sound *= numpy.minimum(t * 1300, 1)
    return numpy.tanh(sound * 1.6)


def _splatter(seed: int) -> numpy.ndarray:
    """Press a yielding mass against the pane, then pull the seal apart."""
    rng: numpy.random.Generator = numpy.random.default_rng(900 + seed)
    t: numpy.ndarray = numpy.arange(_RATE // 2) / _RATE
    # Short, muffled pressure pulse. Avoid a sustained note under the glass.
    low: numpy.ndarray = 0.45 * _noise(rng, len(t), 200)
    low += 0.29 * _noise(rng, len(t), 74)
    low += 0.88 * numpy.sin(
        math.tau * (69 * t + 0.69 * (1 - numpy.exp(-109 * t)))
    )
    sound: numpy.ndarray = low * numpy.exp(-36 * t)
    # Stagger three muted slaps over the first 26 ms.
    softness: float = rng.uniform(0.38, 0.73)
    for onset, level, width in (
        (0.0, 0.46, 26),
        (rng.uniform(0.004, 0.010), 0.50, 23),
        (rng.uniform(0.013, 0.026), 0.44, 32),
    ):
        at: int = int(_RATE * onset)
        u: numpy.ndarray = t[: _RATE // 16]
        crack: numpy.ndarray = _noise(rng, len(u), width)
        crack += 0.68 * _noise(rng, len(u), 58)
        sound[at : at + len(u)] += (
            softness * level * crack * numpy.exp(-118 * u)
        )

    # Trapped bubbles collapse in runs. Each run rises in pitch as the
    # larger cavities release, then breaks off before the next one starts.
    moisture: float = 0.69 + seed * 0.036
    for start, duration, level, pitch in (
        (0.001, 0.046, 0.65, 0.83),
        (rng.uniform(0.039, 0.067), 0.056, 0.59, 0.92),
        (rng.uniform(0.101, 0.156), 0.048, 0.48, 1.16),
        (rng.uniform(0.171, 0.24), 0.062, 0.34, 1.0),
        (rng.uniform(0.255, 0.336), 0.044, 0.24, 1.35),
    ):
        count: int = int(rng.integers(16, 44))
        pitch *= rng.uniform(0.63, 1.51)
        duration *= rng.uniform(0.68, 1.34)
        for _ in range(count):
            progress: float = rng.uniform()
            at = int(_RATE * (start + duration * progress))
            hz: float = (
                pitch * (376 + 660 * progress) * rng.uniform(0.53, 1.91)
            )
            life: float = min(0.012, rng.uniform(1.2, 3.4) / hz)
            u = t[: int(6 * life * _RATE)]
            phase: numpy.ndarray = math.tau * hz * u * (1 + 0.072 * u / life)
            pop: numpy.ndarray = numpy.sin(phase)
            pop += 0.3 * numpy.sin(2.15 * phase)
            pop += 0.23 * _noise(rng, len(u), int(rng.integers(13, 37)))
            pop *= numpy.exp(-u / life) * numpy.minimum(u * 5400, 1)
            sound[at : at + len(u)] += (
                moisture * level * pop * rng.uniform(0.38, 1.1)
            )
    # Drag across the pane links the irregular pulses during the release.
    at = int(rng.uniform(0.048, 0.094) * _RATE)
    u = t[: int(rng.uniform(0.146, 0.218) * _RATE)]
    flow: numpy.ndarray = numpy.abs(_noise(rng, len(u), 294))
    flow *= numpy.hanning(len(u))
    air: numpy.ndarray = _noise(rng, len(u), 32)
    air += 0.49 * _noise(rng, len(u), 11)
    sound[at : at + len(u)] += 0.145 * moisture * flow * air
    # Short stuttering fibers join the opening smack and the drawn-out tear.
    for _ in range(19):
        at = int(_RATE * (0.034 + 0.21 * rng.random() ** 1.5))
        u = t[: _RATE // 65]
        snap: numpy.ndarray = _noise(rng, len(u), int(rng.integers(8, 24)))
        snap *= numpy.exp(-u * rng.uniform(370, 1140))
        sound[at : at + len(u)] += snap * rng.uniform(0.11, 0.37)
    sound *= numpy.minimum(t * 880, 1)
    return numpy.tanh(sound * 1.02)


def _shatter() -> numpy.ndarray:
    """Scatter short, inharmonic glass ticks behind the last intact strike."""
    rng: numpy.random.Generator = numpy.random.default_rng(708)
    sound: numpy.ndarray = numpy.zeros(_RATE)
    t: numpy.ndarray = numpy.arange(_RATE // 8) / _RATE
    for _ in range(63):
        delay: float = 0.045 + 0.82 * rng.random() ** 1.8
        at: int = int(_RATE * delay)
        hz: float = rng.uniform(1430, 6100)
        tick: numpy.ndarray = numpy.sin(math.tau * hz * t)
        tick += 0.47 * numpy.sin(math.tau * hz * 1.63 * t)
        tick += 0.72 * _noise(rng, len(t), 6)
        tick *= numpy.exp(-rng.uniform(47, 134) * t)
        sound[at : at + len(t)] += (
            tick * rng.uniform(0.38, 1) * (1 - 0.75 * delay)
        )
    return numpy.tanh(sound * 0.8)


def _read_recording(path: pathlib.Path) -> numpy.ndarray:
    """Extract the working range from the stereo gameplay capture."""
    with wave.open(str(path), "rb") as wav:
        if (wav.getframerate(), wav.getnchannels(), wav.getsampwidth()) != (
            _RATE,
            2,
            2,
        ):
            raise ValueError("Expected 48 kHz stereo 16-bit PCM")
        if wav.getnframes() < 42 * _RATE:
            raise ValueError(
                "The impact recording must include the first 42 seconds"
            )
        samples: bytes = wav.readframes(42 * _RATE)
    return numpy.frombuffer(samples, dtype="<i2").reshape(-1, 2).mean(axis=1)


def _cut(
    source: numpy.ndarray,
    start: float,
    length: float,
    speed: float,
    low: int,
    high: int,
) -> numpy.ndarray:
    """Isolate a short texture, removing the drone and tapering both edits."""
    offset: int = round(start * _RATE)
    count: int = round(length * _RATE)
    samples: numpy.ndarray = source[
        offset : offset + math.ceil(count * speed) + 1
    ]
    sound: numpy.ndarray = numpy.interp(
        numpy.arange(count) * speed, numpy.arange(len(samples)), samples
    )
    freq: numpy.ndarray = numpy.fft.rfftfreq(count, 1 / _RATE)
    band: numpy.ndarray = (1 - numpy.exp(-((freq / low) ** 4))) * numpy.exp(
        -((freq / high) ** 4)
    )
    spectrum: numpy.ndarray = numpy.fft.rfft(sound) * band
    # Suppress the narrow tones behind the recorded splash.
    if start > 38.9 and high < 6000:
        magnitude: numpy.ndarray = numpy.abs(spectrum)
        floor: numpy.ndarray = numpy.convolve(
            magnitude, numpy.ones(41) / 41, mode="same"
        )
        spectrum *= numpy.minimum(
            1, 1.65 * floor / numpy.maximum(1, magnitude)
        )
    sound = numpy.fft.irfft(spectrum, n=count)
    sound[:48] *= numpy.linspace(0, 1, 48)
    sound[-count // 3 :] *= (
        numpy.linspace(1, 0, len(sound[-count // 3 :])) ** 2
    )
    return sound / max(1.0, float(numpy.std(sound)))


def _contact(source: numpy.ndarray, seed: int) -> numpy.ndarray:
    """Bind the attack to the beat and the sticky release to the recoil."""
    # Separate the short percussive edge
    # from the splash so it can move independently of the recoil.
    start: float
    speed: float
    start, speed = (
        (6.603, 1.04),
        (10.108, 0.96),
        (13.873, 0.91),
        (17.291, 1.06),
        (20.788, 1.19),
        (24.734, 0.87),
        (28.49, 1.07),
        (32.035, 0.94),
        (35.76, 1.01),
        (39.378, 0.79),
    )[seed - 1]
    rng: numpy.random.Generator = numpy.random.default_rng(seed + 981)
    # Keep only the weight of the recorded contact. The pane already
    # supplies a sharp transient and a ringing tail on its own track.
    layer: numpy.ndarray = numpy.zeros(_RATE // 2)
    palm: numpy.ndarray = _cut(source, start, 0.119, speed * 0.9, 64, 715)
    layer[: len(palm)] = (0.30 + 0.06 * (seed % 3)) * palm
    # Preserve the continuous splash from the collapse. Place a quieter,
    # slower pull after the helmet comes away, later for a sticky contact.
    release: float = (
        0.084,
        0.151,
        0.072,
        0.13,
        0.065,
        0.088,
        0.125,
        0.214,
        0.099,
        0.047,
    )[seed - 1]
    for delay, offset, length, rate, level in (
        (0.0, rng.uniform(39.04, 39.18), 0.061, speed * 0.93, 0.224),
        (0.034, rng.uniform(39.03, 39.14), 0.137, speed * 0.78, 0.156),
        (release, rng.uniform(39.18, 39.28), 0.192, speed * 0.59, 0.127),
    ):
        wet: numpy.ndarray = _cut(source, offset, length, rate, 325, 3600)
        at: int = round(delay * _RATE)
        layer[at : at + len(wet)] += level * wet
    # Break the suction with distinct droplets as the head recoils.
    for offset in (0.008, 0.058, 0.121):
        at = round((release + offset) * _RATE)
        drop: numpy.ndarray = _cut(
            source, 40.217 + offset, 0.084, speed * 0.62, 870, 5200
        )
        layer[at : at + len(drop)] += 0.16 * drop * numpy.hanning(len(drop))
    # Isolated short tears retain their own attacks between the kick and snare.
    for index in range(3 + seed // 3):
        at = round(_RATE * (0.014 + index * 0.047 + rng.uniform(0, 0.026)))
        tear: numpy.ndarray = _cut(
            source,
            rng.uniform(0.255, 0.365),
            0.041,
            rng.uniform(0.47, 1.14),
            480,
            5900,
        )
        layer[at : at + len(tear)] += (
            (0.11 + 0.009 * seed) * tear * numpy.hanning(len(tear))
        )
    # Keep the low body of each recorded blow, including the uneven
    # rebound that follows its leading edge.
    weight: numpy.ndarray = _cut(source, start, 0.21, speed * 0.77, 80, 460)
    layer[340 : 340 + len(weight)] += 0.095 * weight
    return numpy.tanh(layer * 1.13)


def _write(path: pathlib.Path, signal: numpy.ndarray) -> None:
    """Give each channel slightly different early reflections in the room."""
    stereo: numpy.ndarray = numpy.column_stack((signal, signal))
    for delay, gain in (
        (620, 0.13),
        (1472, -0.10),
        (2856, 0.067),
        (4231, 0.037),
    ):
        stereo[delay:, 0] += gain * signal[:-delay]
        right: int = delay + 183
        stereo[right:, 1] += gain * signal[:-right]
    with wave.open(str(path), "wb") as stream:
        stream.setparams((2, 2, _RATE, 0, "NONE", ""))
        stream.writeframes(
            (stereo * (32760 / numpy.abs(stereo).max()))
            .astype("<i2")
            .tobytes()
        )


def add_sound(
    scene: bpy.types.Scene,
    hits: tuple[int, ...],
    cue: pathlib.Path | None,
    recording: pathlib.Path | None = None,
) -> None:
    """Pack the optional cue and give each collision a separate strip."""
    editor: bpy.types.SequenceEditor = scene.sequence_editor_create()

    def strip(
        path: pathlib.Path, name: str, channel: int, frame: int, level: float
    ) -> bpy.types.SoundStrip:
        """Bind the strip to a packed sound without retaining temporary paths."""
        audio: bpy.types.Sound = bpy.data.sounds.load(str(path))
        bpy.ops.file.pack_all()
        audio.filepath = "//" + name + ".wav"
        track: bpy.types.SoundStrip = editor.strips.new_sound(
            name, audio.filepath, channel, frame
        )
        track.volume = level
        return track

    source: numpy.ndarray | None = (
        _read_recording(recording) if recording else None
    )
    strength: tuple[float, ...] = (
        0.46,
        0.38,
        0.54,
        0.43,
        0.35,
        0.53,
        0.39,
        0.37,
        0.46,
        0.46,
    )
    if cue:
        music: bpy.types.SoundStrip = strip(cue, "Sunrise", 1, 1, 0.70)
        for hit, level_at_hit in zip(hits, strength, strict=True):
            dip: float = 0.61 - 0.47 * level_at_hit
            if hit == hits[-1]:
                # Leave space for the casing catching and the last glass falling.
                for delta, gain in (
                    (-2, 0.70),
                    (0, 0.24),
                    (6, 0.29),
                    (20, 0.45),
                    (31, 0.34),
                    (47, 0.44),
                    (68, 0.41),
                    (71, 0.02),
                ):
                    music.volume = gain
                    music.keyframe_insert("volume", frame=hit + delta)
                continue
            for delta, level in (
                (-2, 0.70),
                (0, dip),
                (2, dip + 0.015),
                (4, (0.70 + dip) / 2),
                (7, 0.70),
            ):
                music.volume = level
                music.keyframe_insert("volume", frame=hit + delta)
    with tempfile.TemporaryDirectory() as folder:
        root: pathlib.Path = pathlib.Path(folder)
        if source is not None:
            for name, frame, start, speed, gain in (
                ("Unclasp", 26, 38.81, 0.87, 0.16),
                ("Sleeve", 43, 39.13, 0.68, 0.128),
                ("Silk", 68, 38.27, 1.04, 0.198),
                ("Lapels", 96, 39.42, 0.81, 0.151),
                ("Exhale", 143, 38.47, 0.56, 0.081),
            ):
                rustle: pathlib.Path = root / (name + ".wav")
                cloth: numpy.ndarray = _cut(
                    source, start, 0.40, speed, 710, 6200
                )
                _write(rustle, cloth * numpy.hanning(len(cloth)))
                strip(rustle, name, 5, frame, gain)
        stress: numpy.ndarray = _shatter()
        for i, hit in enumerate(hits, 1):
            # Keep the glass under the contact even on a glancing blow.
            path: pathlib.Path = root / f"glass-{i:02d}.wav"
            resonance: numpy.ndarray = _impact(i)
            # Fine fragments tick against the pane as the stress lines grow.
            onset: int = _RATE // 16
            resonance[onset:] += (
                (i - 1) * 0.051 * stress[: len(resonance) - onset]
            )
            _write(path, resonance)
            strip(path, path.stem, 2, hit, 0.046 + 0.18 * strength[i - 1])
            wet: pathlib.Path = root / f"wet-{i:02d}.wav"
            _write(
                wet,
                _contact(source, i) if source is not None else _splatter(i),
            )
            strip(wet, wet.stem, 4, hit, strength[i - 1])
        glass: pathlib.Path = root / "shatter.wav"
        debris: numpy.ndarray = numpy.zeros(3 * _RATE)
        debris[:_RATE] = stress
        # The second cascade arrives after the pieces fall past the sill.
        for delay, speed, level in ((0.48, 0.74, 0.36), (0.85, 1.29, 0.18)):
            at: int = round(delay * _RATE)
            rain: numpy.ndarray = numpy.interp(
                numpy.arange(0, len(stress), speed),
                numpy.arange(len(stress)),
                stress,
            )
            debris[at : at + len(rain)] += level * rain
        if source is not None:
            fall: numpy.ndarray = _cut(source, 39.03, 0.76, 1.35, 560, 9800)
            debris[2880 : 2880 + len(fall)] += 0.14 * fall
        # Let the recorded scuff and settling sounds follow the shoulders.
        # Avoid a sustained pitched tone over the final notes of the cue.
        if source is not None:
            for delay, start, length, speed, gain in (
                (0.28, 39.19, 0.48, 0.64, 0.13),
                (0.86, 39.57, 0.67, 0.51, 0.12),
                (1.29, 40.12, 0.45, 0.78, 0.09),
                (1.96, 40.46, 0.38, 0.67, 0.065),
                (2.51, 40.29, 0.32, 0.93, 0.042),
            ):
                scrape: numpy.ndarray = _cut(
                    source, start, length, speed, 180, 4700
                )
                at = round(delay * _RATE)
                debris[at : at + len(scrape)] += (
                    gain * scrape * numpy.hanning(len(scrape))
                )
        for delay, speed, level in (
            (1.13, 0.54, 0.53),
            (1.71, 0.82, 0.38),
            (2.24, 1.21, 0.4),
            (2.67, 0.91, 0.34),
        ):
            at = round(delay * _RATE)
            chip: numpy.ndarray = numpy.interp(
                numpy.arange(9600) * speed, numpy.arange(len(stress)), stress
            )
            debris[at : at + len(chip)] += (
                level * chip * numpy.hanning(len(chip))
            )
        _write(glass, debris)
        strip(glass, glass.stem, 3, hits[-1], 0.32)
    scene.render.use_sequencer = False
    scene.sync_mode = "AUDIO_SYNC"
