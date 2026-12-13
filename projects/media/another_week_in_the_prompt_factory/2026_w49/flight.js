/* Each eight-beat phrase has a two-beat approach and a six-beat figure.
   Positions in the figure library are fractions of the CRT glass. */
const width = 420;
const height = 315;
const fps = 60;
const duration = 404.0135;
const beatSeconds = 60 / 140;
const tau = 2 * Math.PI;
const { sin, cos, floor, hypot, PI } = Math;

function clamp(value) {
    return Math.min(1, Math.max(0, value));
}
function smooth(value) {
    const x = clamp(value);
    return x * x * (3 - 2 * x);
}
function blend(a, b, t) {
    return a + (b - a) * t;
}
function pose(x, y, roll = 0, size = 1, squash = 0) {
    return { x, y, roll, size, squash };
}
function polyline(points, t) {
    const leg = Math.min(points.length - 2, floor(t * (points.length - 1)));
    const u = t * (points.length - 1) - leg;
    return pose(...points[leg].map((v, i) => blend(v, points[leg + 1][i], u)));
}
function curve(a, b, c, d, t) {
    return a.map(
        (v, i) =>
            (1 - t) ** 3 * v +
            3 * (1 - t) ** 2 * t * b[i] +
            3 * (1 - t) * t * t * c[i] +
            t ** 3 * d[i],
    );
}

const figures = {
    leaf(t) {
        const swing = 3 * PI * t;
        return pose(
            0.5 + 0.32 * cos(swing),
            0.17 + 0.62 * t + 0.055 * sin(swing) ** 2,
            16 * sin(swing),
        );
    },
    zigzag: (t) =>
        polyline(
            [
                [0.16, 0.83],
                [0.78, 0.63],
                [0.25, 0.43],
                [0.84, 0.17],
            ],
            t,
        ),
    loop(t) {
        if (t < 1 / 6)
            return pose(
                ...curve(
                    [0.12, 0.71],
                    [0.19, 0.75],
                    [0.35, 0.76],
                    [0.47, 0.73],
                    6 * t,
                ),
            );
        if (t > 5 / 6)
            return pose(
                ...curve(
                    [0.47, 0.73],
                    [0.6, 0.74],
                    [0.76, 0.64],
                    [0.87, 0.57],
                    6 * t - 5,
                ),
            );
        const u = (t - 1 / 6) * 1.5;
        return pose(
            0.47 + 0.25 * sin(tau * u),
            0.47 + 0.26 * cos(tau * u),
            360 * smooth(u),
        );
    },
    boomerang: (t) =>
        pose(
            0.17 + 0.7 * sin(PI * t),
            0.74 - 0.42 * t + 0.105 * sin(tau * t),
            12 * sin(tau * t),
        ),
    corkscrew: (t) =>
        pose(
            0.17 + 0.66 * t + 0.072 * sin(2 * tau * t),
            0.48 + 0.2 * sin(2 * tau * t),
            -16 * sin(2 * tau * t),
            1 + 0.13 * cos(2 * tau * t),
        ),
    skip(t) {
        const step = Math.min(2, floor(3 * t));
        const bounce = 3 * t - step;
        const rise = [0.53, 0.39, 0.25][step];
        return pose(
            0.13 + 0.74 * t,
            0.77 - rise * sin(PI * bounce) ** 1.12,
            -8 * sin(tau * bounce),
            1,
            Math.abs(2 * bounce - 1) ** 8 * 0.1,
        );
    },
    stairs: (t) =>
        polyline(
            [
                [0.15, 0.82],
                [0.15, 0.6],
                [0.39, 0.6],
                [0.39, 0.38],
                [0.62, 0.38],
                [0.62, 0.17],
                [0.84, 0.17],
            ],
            t,
        ),
    slingshot(t) {
        if (t < 1 / 3)
            return pose(
                ...curve(
                    [0.33, 0.6],
                    [0.24, 0.57],
                    [0.14, 0.66],
                    [0.12, 0.75],
                    3 * t,
                ),
                0,
                1 - 0.1 * smooth(3 * t),
            );
        if (t <= 2 / 3) {
            const u = 3 * t - 1;
            return pose(
                ...curve(
                    [0.12, 0.75],
                    [0.26, 0.65],
                    [0.67, 0.23],
                    [0.86, 0.19],
                    u,
                ),
                -14 * sin(PI * u),
                0.9 + 0.17 * smooth(u),
            );
        }
        const u = 3 * t - 2;
        return pose(
            ...curve(
                [0.86, 0.19],
                [0.99, 0.23],
                [0.87, 0.44],
                [0.68, 0.46],
                u,
            ),
            0,
            1.07 - 0.07 * smooth(u),
        );
    },
    pendulum(t) {
        const angle = 0.96 * cos(tau * t);
        return pose(
            0.5 + 0.42 * sin(angle),
            0.1 + 0.68 * cos(angle),
            -20 * sin(angle),
        );
    },
    eight: (t) =>
        pose(
            0.5 + 0.35 * sin(tau * t),
            0.49 + 0.265 * sin(2 * tau * t),
            -9 * sin(2 * tau * t),
        ),
    surf(t) {
        if (t < 0.5)
            return pose(
                ...curve(
                    [0.22, 0.55],
                    [0.24, 0.15],
                    [0.56, 0.09],
                    [0.77, 0.12],
                    2 * t,
                ),
            );
        return pose(
            ...curve(
                [0.77, 0.12],
                [0.98, 0.15],
                [0.93, 0.53],
                [0.86, 0.8],
                2 * t - 1,
            ),
        );
    },
    diagonal: (t) =>
        pose(0.31 + 0.94 * t, 0.1 + 0.98 * t + 0.095 * sin(tau * t)),
    side: (t) =>
        pose(0.21 + 1.01 * t, 0.52 + 0.24 * sin(tau * t), 8 * sin(tau * t)),
    vertical: (t) => pose(0.5 + 0.29 * sin(tau * t), 0.72 - 0.97 * t),
};

const intro = [
    "leaf",
    "zigzag",
    "loop",
    "boomerang",
    "skip",
    "side",
    "pendulum",
    "corkscrew",
];
const lift = [
    "stairs",
    "slingshot",
    "surf",
    "vertical",
    "eight",
    "boomerang",
    "corkscrew",
    "skip",
];
const chorus = [
    "slingshot",
    "loop",
    "diagonal",
    "skip",
    "zigzag",
    "corkscrew",
    "side",
    "boomerang",
    "stairs",
    "pendulum",
    "vertical",
    "surf",
];
const bridge = [
    "leaf",
    "pendulum",
    "eight",
    "surf",
    "boomerang",
    "skip",
    "side",
    "stairs",
];
const reprise = [
    "corkscrew",
    "boomerang",
    "leaf",
    "vertical",
    "loop",
    "zigzag",
    "pendulum",
    "side",
];
const score = [
    [800, reprise],
    [480, chorus],
    [400, lift],
    [256, bridge],
    [128, chorus],
    [64, lift],
    [0, intro],
];

function arrangePhrases() {
    const phrases = [];
    let previous = pose(width * 0.28, height * 0.42);
    for (let beat = 0; beat < duration / beatSeconds + 8; beat += 8) {
        const [start, sequence] = score.find(([start]) => beat >= start);
        const figure =
            figures[sequence[((beat - start) / 8) % sequence.length]];
        const last = previous;
        const tileX = floor(last.x / width),
            tileY = floor(last.y / height);
        function place(p, mirror) {
            return pose(
                (tileX + (mirror ? 1 - p.x : p.x)) * width,
                (tileY + p.y) * height,
                mirror ? -p.roll : p.roll,
                p.size,
                p.squash,
            );
        }
        const distance = (p) =>
            Math.abs(hypot(p.x - last.x, p.y - last.y) - 95);
        const mirror =
            distance(place(figure(0), true)) <
            distance(place(figure(0), false));
        const pickup = place(figure(0), mirror);
        const dx = pickup.x - last.x,
            dy = pickup.y - last.y,
            length = hypot(dx, dy);
        const curveAmount = Math.min(22, length * 0.23) / Math.max(1, length);
        phrases.push((beatWithin) => {
            if (beatWithin >= 2)
                return place(figure(clamp((beatWithin - 2) / 6)), mirror);
            const u = beatWithin / 2,
                bend = curveAmount * sin(PI * u);
            const shortestTurn = ((pickup.roll - last.roll + 540) % 360) - 180;
            return pose(
                last.x + dx * u - dy * bend,
                last.y + dy * u + dx * bend,
                last.roll + shortestTurn * smooth(u),
                blend(last.size, pickup.size, smooth(u)),
                blend(last.squash, pickup.squash, smooth(u)),
            );
        });
        previous = place(figure(1), mirror);
    }
    return phrases;
}

function launch(t) {
    const ramp = 0.23;
    if (t < ramp)
        return (t - (ramp / PI) * sin((PI * t) / ramp)) / (2 * (1 - ramp));
    if (t > 1 - ramp) return 1 - launch(1 - t);
    return (t - ramp / 2) / (1 - ramp);
}

function choreograph() {
    const phrases = arrangePhrases();
    const frames = [];
    let previous,
        bank = 0;
    for (let n = 0; n < Math.ceil(fps * duration); n++) {
        const beat = Math.max(0, (n / fps - 0.025) / beatSeconds);
        const i = floor(beat),
            phase = beat - i;
        const kick = smooth((percussion.charCodeAt(2 * i) / 255 - 0.1) / 0.84);
        const snare = smooth(
            (percussion.charCodeAt(2 * i + 1) / 255 - 0.22) / 0.68,
        );
        const hold = 0.275 + 0.095 * kick + (i % 4 === 0 ? 0.045 * kick : 0);
        const u = launch(clamp((phase - hold) / (1 - hold)));
        const drawing = Math.max(0, (phase - 0.19) / 0.81);
        const travel = u + 0.06 * kick * 16 * (u * (1 - u)) ** 2;
        const p = phrases[floor(i / 8)]((i % 8) + travel);
        if (previous && u > 0) {
            const vx = p.x - previous.x,
                vy = p.y - previous.y;
            bank = blend(
                bank,
                (-18 * vx) / Math.max(2.5, hypot(vx, vy)),
                0.27,
            );
        }
        const spring = kick * sin(PI * Math.min(1, drawing / 0.31)) ** 2;
        const flick = snare * sin(PI * clamp((drawing - 0.41) / 0.44)) ** 2;
        frames.push({
            x: p.x,
            y: p.y,
            angle:
                p.roll +
                bank +
                (5.5 + 7 * kick) * sin(tau * drawing) +
                4 * flick,
            sprite:
                floor(((i + drawing) * beatSeconds + 0.025) * 20 + 1e-8) % 4,
            w: Math.round(
                (130 + 8 * spring + 4 * flick) * (1 + p.squash) * p.size,
            ),
            h: Math.round(
                ((133 - 6 * spring + 6 * sin(PI * u) ** 2) *
                    (1 - p.squash) *
                    p.size *
                    302) /
                    319,
            ),
        });
        previous = p;
    }
    return frames;
}
const frames = choreograph();

// A shallow graze should clip at the bezel. Only paint a second sprite on the
// opposite edge during a pass that actually crosses to the neighboring tile.
function findWraps(axis, extent) {
    const wraps = new Uint8Array(frames.length);
    let start = -1,
        crossed = false;
    for (let i = 0; i < frames.length; i++) {
        const coordinate = frames[i][axis];
        const local = ((coordinate % extent) + extent) % extent;
        const near = Math.min(local, extent - local) < 107;
        if (near && start < 0) {
            start = i;
            crossed = false;
        }
        if (
            i &&
            floor(coordinate / extent) !== floor(frames[i - 1][axis] / extent)
        )
            crossed = true;
        if (start >= 0 && (!near || i === frames.length - 1)) {
            if (crossed) wraps.fill(1, start, near ? i + 1 : i);
            start = -1;
        }
    }
    return wraps;
}
const horizontalWrap = findWraps("x", width);
const verticalWrap = findWraps("y", height);
