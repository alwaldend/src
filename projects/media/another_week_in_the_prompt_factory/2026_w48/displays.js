const FPS = 24,
    WIDTH = 960,
    HEIGHT = 746;
const PW = 210,
    PH = 145,
    SCALE = 2,
    TAU = Math.PI * 2;
const clamp = (x, a = 0, b = 1) => Math.max(a, Math.min(b, x));
const lerp = (a, b, x) => a + (b - a) * x;
const rand = (n) => {
    const v = Math.sin(n * 127.1 + 311.7) * 43758.5453;
    return v - Math.floor(v);
};
const palettes = [
    ["#18170f", "#f7c278", "#a1dfd3"],
    ["#171d14", "#b2e6ce", "#ffd992"],
    ["#171621", "#c5ddff", "#e8a0a0"],
    ["#181a15", "#bce49d", "#ecac70"],
];
let features, panels, plate, motion, scene, output, glassTexture, projection;
let glassInk = false;
let imageLength;

function analyze(bytes) {
    const samples = new Int16Array(
        bytes.buffer,
        bytes.byteOffset,
        bytes.byteLength / 2,
    );
    const sampleCount = samples.length / 2;
    imageLength = Math.ceil((sampleCount * FPS) / 12000);
    const waveform = (at, channel) =>
        at >= 0 && at < sampleCount ? samples[at * 2 + channel] / 32768 : 0;
    const bins = 1024,
        half = bins / 2,
        scope = 64;
    const cosTable = Float32Array.from({ length: half }, (_, i) =>
        Math.cos((i * TAU) / bins),
    );
    const sinTable = Float32Array.from(
        { length: half },
        (_, i) => -Math.sin((i * TAU) / bins),
    );
    const window = Float32Array.from(
        { length: bins },
        (_, i) => 0.5 - 0.5 * Math.cos((TAU * i) / (bins - 1)),
    );
    const reverse = new Uint16Array(bins);
    for (let i = 0; i < bins; i++) {
        let n = i;
        for (let j = 0; j < 10; j++) {
            reverse[i] = reverse[i] * 2 + (n & 1);
            n >>= 1;
        }
    }
    const real = new Float32Array(bins),
        imag = new Float32Array(bins),
        prev = new Float32Array(half);
    const cuts = [20, 60, 122, 245, 470, 850, 1600, 3100, 5650].map((f) =>
        Math.ceil((f * bins) / 12000),
    );
    const fineCuts = Array.from({ length: 43 }, (_, i) =>
        Math.min(
            half,
            Math.max(
                2,
                Math.round((1024 * (25 * (5650 / 25) ** (i / 42))) / 12000),
            ),
        ),
    );
    const result = [];
    let accumulatedOnset = 0,
        background = 0;
    for (let f = 0; f < imageLength; f++) {
        const center = Math.round(((f + 0.5) * 12000) / FPS),
            start = center - half;
        const waves = Array.from({ length: 2 }, (_, channel) =>
            Float32Array.from({ length: scope }, (_, i) =>
                waveform(center - 256 + i * 8, channel),
            ),
        );
        const distribution = new Float32Array(16);
        for (let n = -240; n < 240; n += 2) {
            const value =
                (waveform(center + n, 0) + waveform(center + n, 1)) * 0.5;
            distribution[Math.min(15, Math.floor((value + 1) * 8))]++;
        }
        let rms = 0,
            leftPower = 0,
            rightPower = 0,
            coherence = 0;
        for (let i = 0; i < bins; i++) {
            const left = waveform(start + i, 0),
                right = waveform(start + i, 1),
                x = (left + right) * 0.5;
            rms += x * x;
            leftPower += left * left;
            rightPower += right * right;
            coherence += left * right;
            real[reverse[i]] = x * window[i];
            imag[i] = 0;
        }
        for (let step = 2; step <= bins; step *= 2) {
            const size = step / 2,
                jump = bins / step;
            for (let base = 0; base < bins; base += step)
                for (let j = 0; j < size; j++) {
                    const a = base + j,
                        b = a + size,
                        q = j * jump;
                    const r = real[b] * cosTable[q] - imag[b] * sinTable[q],
                        im = real[b] * sinTable[q] + imag[b] * cosTable[q];
                    real[b] = real[a] - r;
                    imag[b] = imag[a] - im;
                    real[a] += r;
                    imag[a] += im;
                }
        }
        const spectra = [],
            bandFlux = [];
        let flux = 0;
        for (let band = 0; band < 8; band++) {
            let peak = 0,
                power = 0,
                attack = 0;
            for (let k = cuts[band]; k < cuts[band + 1]; k++) {
                const level = Math.hypot(real[k], imag[k]);
                peak = Math.max(peak, level);
                power += level * level;
                const scale = Math.log1p(level);
                const novelty = Math.max(0, scale - prev[k]);
                flux += novelty * (band < 2 ? 2 : 1);
                attack += novelty;
                prev[k] = scale;
            }
            spectra.push(Math.log1p(peak * 0.48 + Math.sqrt(power) * 0.72));
            bandFlux.push(
                attack / Math.sqrt(Math.max(1, cuts[band + 1] - cuts[band])),
            );
        }
        const fine = fineCuts.slice(0, -1).map((lo, i) => {
            const hi = Math.max(lo + 1, fineCuts[i + 1]);
            let value = 0;
            for (let k = lo; k < hi; k++)
                value = Math.max(value, Math.hypot(real[k], imag[k]));
            return value;
        });
        const energy = Math.sqrt(rms / bins);
        background = 0.92 * background + 0.08 * flux;
        const onset = Math.max(0, flux - background * 1.35);
        accumulatedOnset += Math.min(1, onset * 0.011);
        result.push({
            spectra,
            bandFlux,
            fine,
            distribution,
            energy,
            waves,
            onset,
            phase: accumulatedOnset,
            balance:
                (Math.sqrt(leftPower) - Math.sqrt(rightPower)) /
                Math.max(0.015, Math.sqrt(leftPower) + Math.sqrt(rightPower)),
            coherence:
                coherence /
                Math.max(0.0002, Math.sqrt(leftPower * rightPower)),
        });
    }
    const quantile = (values, q) =>
        [...values].sort((a, b) => a - b)[Math.round((values.length - 1) * q)];
    const highs = Array.from({ length: 8 }, (_, i) =>
        quantile(
            result.map((r) => r.spectra[i]),
            0.94,
        ),
    );
    const energyHigh = Math.max(
        0.0001,
        quantile(
            result.map((r) => r.energy),
            0.93,
        ),
    );
    const onsetHigh = quantile(
        result.map((r) => r.onset),
        0.94,
    );
    const noveltyScale = Array.from({ length: 8 }, (_, i) =>
        quantile(
            result.map((r) => r.bandFlux[i]),
            0.93,
        ),
    );
    const spectralReference = Math.max(
        0.0001,
        quantile(
            result.map((r) => Math.max(...r.fine)),
            0.98,
        ),
    );
    const position = new Float32Array(8),
        recent = new Float32Array(8),
        attacks = new Float32Array(8);
    const events = new Uint32Array(8),
        previous = new Int32Array(8).fill(-24);
    for (let i = 0; i < result.length; i++) {
        const r = result[i],
            rms = r.energy;
        r.db = Math.max(-90, 20 * Math.log10(Math.max(0.000032, rms)));
        r.energy = clamp(rms / energyHigh, 0, 1.3);
        r.onset = clamp(r.onset / Math.max(0.01, onsetHigh), 0, 1.35);
        r.spectra = r.spectra.map((v, band) =>
            clamp(v / Math.max(0.01, highs[band]), 0, 1.35),
        );
        r.fine = r.fine.map((v) =>
            clamp(
                (20 * Math.log10(Math.max(1e-5, v / spectralReference)) + 46) /
                    46,
            ),
        );
        for (let band = 0; band < 8; band++) {
            const local =
                r.bandFlux[band] / Math.max(0.01, noveltyScale[band]);
            const novelty = clamp((local - 0.51) * 1.1, 0, 1.7);
            attacks[band] = Math.max(novelty, attacks[band] * 0.68);
            const level = r.spectra[band];
            recent[band] = 0.55 * level + 0.45 * recent[band];
            const audible = clamp((rms - 0.0015) / 0.021);
            // No wall-clock displacement. Quiet passages slow the scan and
            // each measured band attack advances it by a larger distance.
            const rate =
                audible *
                (0.48 * recent[band] ** 2 +
                    1.16 * attacks[band] ** 1.12 +
                    0.37 * r.onset);
            position[band] += rate / FPS;
            if (i - previous[band] >= 7 && novelty > 0.75 && audible > 0.4) {
                events[band]++;
                previous[band] = i;
            }
        }
        r.transport = Array.from(position);
        r.events = Array.from(events);
        r.attack = Array.from(attacks);
        r.sinceAttack = Array.from(previous, (last) => (i - last) / FPS);
    }
    return result;
}
function polygon(points) {
    const p = new Path2D();
    p.moveTo(...points[0]);
    for (const point of points.slice(1)) p.lineTo(...point);
    p.closePath();
    return p;
}
async function readFile(url, type) {
    const response = await fetch(url);
    if (!response.ok) throw new Error(`Missing composition input ${url}`);
    return response[type]();
}

async function initialize() {
    const bitmap = async (name) =>
        createImageBitmap(await readFile(`assets/${name}`, "blob"));
    const [room, glass, poses, audio, panelData, homographies, compressedMap] =
        await Promise.all([
            bitmap("control-room-plate.png"),
            bitmap("photographic-glass.png"),
            bitmap("pippa-enter-atlas.png"),
            readFile("assets/stereo-analysis.pcm", "arrayBuffer"),
            readFile("registration/panels.json", "json"),
            readFile("registration/homographies.json", "json"),
            readFile("registration/projection.rgba.gz", "blob"),
        ]);
    const mapStream = compressedMap
        .stream()
        .pipeThrough(new DecompressionStream("gzip"));
    const mapping = new Uint8Array(
        await new Response(mapStream).arrayBuffer(),
    );
    plate = room;
    motion = [{ image: poses, frames: 158 }];
    features = analyze(new Uint8Array(audio));
    panels = panelData.map((p, i) => {
        return {
            ...p,
            i,
            atlasX: (i % 6) * PW,
            atlasY: Math.floor(i / 6) * PH,
            band: [1, 0, 4, 2, 6, 3, 0, 5, 1, 7, 3, 2, 5, 6][i % 14],
            delay: [0, 0, 1, 1, 0, 2, 0, 2, 0, 2, 1, 1, 0, 2][i % 14],
        };
    });
    glassTexture = new OffscreenCanvas(132, 90);
    const glassContext = glassTexture.getContext("2d");
    const grain = glassContext.createImageData(132, 90);
    for (let i = 0; i < 132 * 90; i++) {
        const sample = rand(i + 7119) - 0.5;
        const hue = sample > 0 ? [255, 229, 178] : [22, 11, 7];
        for (let j = 0; j < 3; j++) grain.data[i * 4 + j] = hue[j];
        grain.data[i * 4 + 3] = Math.round(Math.abs(sample) * 54);
    }
    glassContext.putImageData(grain, 0, 0);
    projection = buildProjection(mapping, homographies, glass);
    output = document.getElementById("control-room-canvas");
    scene = output.getContext("2d", { alpha: false });
    scene.scale(SCALE, SCALE);
    scene.imageSmoothingQuality = "high";
    return { frames: imageLength, seconds: features.length / FPS };
}
function buildProjection(mapping, homographies, photographicGlass) {
    if (
        mapping.length !== WIDTH * HEIGHT * 4 ||
        homographies.length !== panels.length * 9
    )
        throw new Error("Invalid screen registration");
    const tw = PW * SCALE,
        th = PH * SCALE;
    const atlas = new OffscreenCanvas(
        6 * tw,
        Math.ceil(panels.length / 6) * th,
    );
    const ctx = atlas.getContext("2d", { alpha: true });
    ctx.scale(SCALE, SCALE);
    const canvas = new OffscreenCanvas(WIDTH * SCALE, HEIGHT * SCALE);
    const gl = canvas.getContext("webgl2", {
        alpha: true,
        premultipliedAlpha: false,
        antialias: false,
        preserveDrawingBuffer: true,
    });
    if (!gl) throw new Error("WebGL projection is unavailable");
    const vertex = `#version 300 es
    in vec2 position;
    out vec2 lookup;
    void main(){
      gl_Position=vec4(position,0.0,1.0);
      lookup=vec2(0.5+0.5*position.x,0.5-0.5*position.y);
    }`;
    const fragment = `#version 300 es
    precision highp float;
    uniform sampler2D map;
    uniform sampler2D softEdge;
    uniform sampler2D displayAtlas;
    uniform vec2 atlasSize;
    uniform vec2 tileSize;
    uniform vec2 sourceSize;
    uniform vec3 transforms[78];
    uniform sampler2D photographicGlass;
    in vec2 lookup;
    out vec4 pixelColour;
    void main(){
      vec4 address=texture(map,lookup);
      int screen=int(floor(address.b*255.0+0.5))-1;
      if(screen<0){pixelColour=vec4(0.0);return;}
      float coverage=texture(softEdge,lookup).a;
      vec3 position=vec3(lookup*sourceSize,1.0);
      int row=screen*3;
      vec2 uv=vec2(dot(transforms[row],position),dot(transforms[row+1],position))
              /dot(transforms[row+2],position);
      vec2 centered=uv-0.5;
      vec2 rasterUV=centered/vec2(0.88,0.83)+0.5;
      vec2 falloff=1.0-smoothstep(vec2(0.413,0.404),vec2(0.50,0.485),abs(rasterUV-0.5));
      float matte=falloff.x*falloff.y;
      vec3 glass=texture(photographicGlass,lookup).rgb;
      vec2 cell=vec2(float(screen % 6),float(screen / 6));
      vec2 point=cell*tileSize+vec2(0.5)+clamp(rasterUV,0.0,1.0)*(tileSize-vec2(1.0));
      vec2 samplePoint=point/atlasSize;
      // Take the optical samples in output pixels, so perspective affects
      // the focus in the photograph rather than the arbitrary atlas size.
      vec2 stepX=dFdx(samplePoint)*(screen<14?1.24:1.04);
      vec2 stepY=dFdy(samplePoint)*(screen<14?1.24:1.04);
      vec3 colour=glass;
      if(matte>0.001){
        vec4 phosphor=texture(displayAtlas,samplePoint)*0.18;
        phosphor+=(texture(displayAtlas,samplePoint-stepX)+texture(displayAtlas,samplePoint+stepX)
                 +texture(displayAtlas,samplePoint-stepY)+texture(displayAtlas,samplePoint+stepY))*0.118;
        phosphor+=(texture(displayAtlas,samplePoint-stepX-stepY)+texture(displayAtlas,samplePoint+stepX-stepY)
                 +texture(displayAtlas,samplePoint-stepX+stepY)+texture(displayAtlas,samplePoint+stepX+stepY))*0.064;
        phosphor+=(texture(displayAtlas,samplePoint-2.0*stepX)+texture(displayAtlas,samplePoint+2.0*stepX)
                 +texture(displayAtlas,samplePoint-2.0*stepY)+texture(displayAtlas,samplePoint+2.0*stepY))*0.023;
        float blend=matte*0.91;
        colour=glass*(1.0-phosphor.a*blend)+phosphor.rgb*blend;
      }
      pixelColour=vec4(colour,coverage);
    }`;
    function shader(type, source) {
        const shader = gl.createShader(type);
        gl.shaderSource(shader, source);
        gl.compileShader(shader);
        if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS))
            throw new Error(gl.getShaderInfoLog(shader));
        return shader;
    }
    const program = gl.createProgram();
    gl.attachShader(program, shader(gl.VERTEX_SHADER, vertex));
    gl.attachShader(program, shader(gl.FRAGMENT_SHADER, fragment));
    gl.linkProgram(program);
    if (!gl.getProgramParameter(program, gl.LINK_STATUS))
        throw new Error(gl.getProgramInfoLog(program));
    gl.useProgram(program);
    const buffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
    gl.bufferData(
        gl.ARRAY_BUFFER,
        new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]),
        gl.STATIC_DRAW,
    );
    const attribute = gl.getAttribLocation(program, "position");
    gl.enableVertexAttribArray(attribute);
    gl.vertexAttribPointer(attribute, 2, gl.FLOAT, false, 0, 0);
    function texture(unit, filter) {
        gl.activeTexture(gl.TEXTURE0 + unit);
        const texture = gl.createTexture();
        gl.bindTexture(gl.TEXTURE_2D, texture);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, filter);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, filter);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    }
    gl.pixelStorei(gl.UNPACK_COLORSPACE_CONVERSION_WEBGL, gl.NONE);
    gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false);
    texture(0, gl.NEAREST);
    gl.texImage2D(
        gl.TEXTURE_2D,
        0,
        gl.RGBA,
        WIDTH,
        HEIGHT,
        0,
        gl.RGBA,
        gl.UNSIGNED_BYTE,
        mapping,
    );
    texture(1, gl.LINEAR);
    gl.texImage2D(
        gl.TEXTURE_2D,
        0,
        gl.RGBA,
        WIDTH,
        HEIGHT,
        0,
        gl.RGBA,
        gl.UNSIGNED_BYTE,
        mapping,
    );
    texture(2, gl.LINEAR);
    gl.texImage2D(
        gl.TEXTURE_2D,
        0,
        gl.RGBA,
        atlas.width,
        atlas.height,
        0,
        gl.RGBA,
        gl.UNSIGNED_BYTE,
        null,
    );
    texture(3, gl.LINEAR);
    gl.texImage2D(
        gl.TEXTURE_2D,
        0,
        gl.RGBA,
        gl.RGBA,
        gl.UNSIGNED_BYTE,
        photographicGlass,
    );
    gl.uniform1i(gl.getUniformLocation(program, "photographicGlass"), 3);
    gl.activeTexture(gl.TEXTURE2);
    gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
    gl.uniform1i(gl.getUniformLocation(program, "map"), 0);
    gl.uniform1i(gl.getUniformLocation(program, "softEdge"), 1);
    gl.uniform1i(gl.getUniformLocation(program, "displayAtlas"), 2);
    gl.uniform2f(
        gl.getUniformLocation(program, "atlasSize"),
        atlas.width,
        atlas.height,
    );
    gl.uniform2f(gl.getUniformLocation(program, "tileSize"), tw, th);
    gl.uniform2f(gl.getUniformLocation(program, "sourceSize"), WIDTH, HEIGHT);
    gl.uniform3fv(
        gl.getUniformLocation(program, "transforms[0]"),
        new Float32Array(homographies),
    );
    gl.viewport(0, 0, canvas.width, canvas.height);
    return {
        ctx,
        canvas,
        clear() {
            ctx.clearRect(0, 0, atlas.width / SCALE, atlas.height / SCALE);
        },
        render() {
            gl.texSubImage2D(
                gl.TEXTURE_2D,
                0,
                0,
                0,
                gl.RGBA,
                gl.UNSIGNED_BYTE,
                atlas,
            );
            gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
        },
    };
}
function line(c, coords, color, width = 1, alpha = 1) {
    c.globalAlpha = alpha;
    c.strokeStyle = color;
    c.lineWidth = width;
    c.beginPath();
    c.moveTo(coords[0], coords[1]);
    for (let i = 2; i < coords.length; i += 2)
        c.lineTo(coords[i], coords[i + 1]);
    if (glassInk && width >= 0.85 && alpha >= 0.58) {
        c.globalAlpha = alpha * 0.2;
        c.lineWidth = width + 2.6;
        c.stroke();
        c.globalAlpha = Math.min(1, alpha * 1.13);
        c.lineWidth = width * 1.32;
    }
    c.stroke();
    c.globalAlpha = 1;
}
function rect(c, x, y, w, h, color, alpha = 1) {
    c.globalAlpha = alpha;
    c.fillStyle = color;
    c.fillRect(x, y, w, h);
    c.globalAlpha = 1;
}
function dot(c, x, y, r, color, alpha = 1) {
    c.globalAlpha = alpha;
    c.fillStyle = color;
    c.beginPath();
    c.arc(x, y, r, 0, TAU);
    c.fill();
    c.globalAlpha = 1;
}
function ring(c, x, y, r, color, alpha = 1, start = 0, end = TAU) {
    c.globalAlpha = alpha;
    c.strokeStyle = color;
    c.lineWidth = 0.8;
    c.beginPath();
    c.arc(x, y, r, start, end);
    c.stroke();
    c.globalAlpha = 1;
}
function text(c, s, x, y, color, size = 7, alpha = 0.85) {
    c.globalAlpha = alpha;
    c.fillStyle = color;
    c.font = size + "px monospace";
    c.fillText(s, x, y);
    c.globalAlpha = 1;
}
function grid(c, color, x = 10, y = 26, w = 188, h = 96, dx = 19, dy = 12) {
    c.globalAlpha = 0.16;
    c.strokeStyle = color;
    c.lineWidth = 0.5;
    c.beginPath();
    for (let a = x; a <= x + w; a += dx) {
        c.moveTo(a, y);
        c.lineTo(a, y + h);
    }
    for (let b = y; b <= y + h; b += dy) {
        c.moveTo(x, b);
        c.lineTo(x + w, b);
    }
    c.stroke();
    c.globalAlpha = 1;
}
const logWords = [
    "PATCH RX",
    "CARD SYNC",
    "FRAME LOCK",
    "MUX TRANSFER",
    "TAPE SEEK",
    "FIFO VALID",
    "TELEMETRY",
    "RING REARM",
    "GAIN HOLD",
    "VECTOR OUT",
    "BUS SCAN",
    "QUERY ACK",
    "TRANSFER OK",
];
function graphics(c, p, frame) {
    const idx = Math.max(0, frame - p.delay),
        f = features[idx];
    const y = f.spectra[p.band],
        hit = f.onset;
    const key = p.i * 0.79,
        secondary = p.secondary;
    const accent = p.color;
    const opacity = p.wall ? 1 : 0.67;
    const time = f.transport[p.band] * (1.13 + (p.i % 7) * 0.139) + key;
    c.save();
    c.translate(p.atlasX, p.atlasY);
    c.beginPath();
    c.rect(0, 0, PW, PH);
    c.clip();
    glassInk = p.wall && !p.inverse;
    line(c, [10, 22, 200, 22], accent, 0.8, 0.6 * opacity);
    line(c, [10, 129, 200, 129], accent, 0.8, 0.49 * opacity);
    rect(c, 10, 7, 3.25, 8, accent, 0.62 + 0.3 * y);
    c.font = (p.wall ? "600 10.7px" : "600 11px") + " monospace";
    c.fillStyle = accent;
    c.globalAlpha = p.wall ? 0.99 : 0.94;
    c.fillText(p.name, 18, 16, 183);
    c.globalAlpha = 1;
    text(
        c,
        p.tag + "   " + Math.round(f.db) + " dBFS",
        11,
        140,
        accent,
        8.4,
        0.86,
    );
    for (let n = 0; n < 8; n++)
        rect(
            c,
            147 + 7 * n,
            133,
            4.4,
            3.3,
            n > 4 ? secondary : accent,
            (n / 7 < y ? 0.8 : 0.18) * opacity,
        );

    switch (p.kind) {
        case "polar_strength":
            {
                const x = 104,
                    y = 72;
                for (let r = 12; r < 50; r += 9) ring(c, x, y, r, accent, 0.3);
                const a = TAU * ((time * 0.12) % 1);
                for (let k = 0; k < 12; k++) {
                    const angle = (k * TAU) / 12,
                        height = 14 + 32 * clamp(f.spectra[k % 8]);
                    line(
                        c,
                        [
                            x,
                            y,
                            x + Math.cos(angle) * height,
                            y + Math.sin(angle) * height,
                        ],
                        accent,
                        1.7,
                        0.65,
                    );
                }
                ring(c, x, y, 43, secondary, 0.97, a, a + 0.47);
                dot(
                    c,
                    x + Math.cos(a) * 36,
                    y + Math.sin(a) * 36,
                    3,
                    secondary,
                    0.94,
                );
                text(c, "RF BEARING", 13, 121, accent, 8);
            }
            break;
        case "sync_ribbon":
            {
                for (let row = 0; row < 4; row++) {
                    const y = 29 + row * 22;
                    for (let k = -1; k < 17; k++) {
                        const offset = (time * (27 + row * 4)) % 12;
                        const level = rand(k + row * 71 + p.i),
                            x = 13 + k * 12 - offset;
                        rect(
                            c,
                            x,
                            y,
                            level > 0.53 ? 10 : 4,
                            13,
                            row === 2 ? secondary : accent,
                            0.3 + 0.47 * level + 0.16 * f.spectra[row + 2],
                        );
                    }
                }
                line(c, [100, 26, 100, 116], secondary, 1.7, 0.84);
                text(c, "PARITY FRAMES", 13, 122, accent, 8);
            }
            break;
        case "buffer_ring":
            {
                const start = -Math.PI * 0.5,
                    amount =
                        0.22 +
                        0.62 *
                            clamp(
                                0.76 * f.spectra[0] +
                                    0.24 * Math.sin(time * 2.1),
                            );
                const cursor = start + time * 2.5;
                ring(c, 103, 74, 45, accent, 0.35);
                for (let i = 0; i < 36; i++) {
                    const a = start + (i * TAU) / 36;
                    ring(
                        c,
                        103,
                        74,
                        42,
                        i < 36 * amount ? secondary : accent,
                        i < 36 * amount ? 0.96 : 0.27,
                        a,
                        a + 0.145,
                    );
                }
                ring(c, 103, 74, 48, secondary, 1, cursor - 0.46, cursor);
                dot(
                    c,
                    103 + 48 * Math.cos(cursor),
                    74 + 48 * Math.sin(cursor),
                    3.8,
                    secondary,
                    0.95,
                );
                text(
                    c,
                    String(Math.round(amount * 100)) + "%",
                    77,
                    81,
                    accent,
                    19,
                    0.95,
                );
            }
            break;
        case "stereo_balance":
            {
                const x = 108,
                    y = 75,
                    dx = 72,
                    dy = 45;
                line(
                    c,
                    [x - dx, y, x, y - dy, x + dx, y, x, y + dy, x - dx, y],
                    accent,
                    1.7,
                    0.8,
                );
                line(
                    c,
                    [x - dx, y, x + dx, y, x, y, x, y - dy, x, y + dy],
                    accent,
                    0.8,
                    0.4,
                );
                const position = (i) => {
                    const prev = features[Math.max(0, idx - i * 2)];
                    const a = 2.7 * prev.balance;
                    const b = (prev.coherence - 0.52) * 1.22;
                    return [
                        x + clamp(a, -0.73, 0.73) * 81,
                        y + clamp(b, -0.67, 0.67) * 52,
                    ];
                };
                for (let i = 7; i > 0; i--)
                    line(
                        c,
                        [...position(i), ...position(i - 1)],
                        secondary,
                        2.4,
                        0.24 + (7 - i) * 0.07,
                    );
                const [xx, yy] = position(0);
                line(c, [x, y, xx, yy], secondary, 1.5, 0.91);
                dot(c, xx, yy, 5, secondary, 0.96);
                text(c, "L", 19, 81, accent, 12);
                text(c, "R", 182, 81, accent, 12);
            }
            break;
        case "lock_needle":
            {
                const x = 104,
                    y = 106,
                    r = 66;
                ring(c, x, y, r, accent, 0.8, Math.PI * 1.07, Math.PI * 1.93);
                for (let k = 0; k < 18; k++) {
                    const a = (1.07 + (k * 0.86) / 17) * Math.PI;
                    line(
                        c,
                        [
                            x + Math.cos(a) * (r - 8),
                            y + Math.sin(a) * (r - 8),
                            x + Math.cos(a) * r,
                            y + Math.sin(a) * r,
                        ],
                        accent,
                        0.9,
                        0.68,
                    );
                }
                for (let n = 3; n >= 0; n--) {
                    const prior = features[Math.max(0, idx - n * 4)];
                    const position = clamp(
                        0.68 * prior.spectra[5] +
                            0.21 +
                            0.18 * Math.sin(time * 2.6 - n * 0.36),
                    );
                    const a = (1.1 + 0.8 * position) * Math.PI;
                    line(
                        c,
                        [x, y, x + Math.cos(a) * 57, y + Math.sin(a) * 57],
                        secondary,
                        2.6,
                        n === 0 ? 0.97 : 0.13,
                    );
                }
                dot(c, x, y, 4, accent, 0.9);
                text(c, "PHASE ERROR", 61, 122, accent, 9);
            }
            break;
        case "relay_delays":
            {
                for (let row = 0; row < 4; row++) {
                    const y = 36 + row * 24;
                    const pulse =
                        (time * (1.22 + row * 0.27) + row * 0.33) % 1;
                    for (let n = 0; n < 7; n++) {
                        const pos = 22 + n * 26;
                        const level = clamp(1 - Math.abs(n / 6 - pulse) * 7);
                        dot(
                            c,
                            pos,
                            y,
                            3.4 + 2.2 * level,
                            n % 2 ? accent : secondary,
                            0.49 + 0.47 * level,
                        );
                        if (n < 6)
                            line(
                                c,
                                [pos + 5, y, pos + 21, y],
                                accent,
                                1.4,
                                0.4 + 0.55 * level,
                            );
                    }
                    const marker = 22 + 156 * pulse;
                    const x = Math.max(22, marker - 18);
                    line(c, [x, y, marker, y], secondary, 3.0, 0.77);
                    rect(c, marker - 3, y - 3, 6, 6, secondary, 0.93);
                }
            }
            break;
        case "gain_histogram":
            {
                grid(c, accent, 11, 26, 188, 95, 22, 19);
                const peak = Math.max(1, ...f.distribution);
                for (let i = 0; i < 16; i++) {
                    const height = 87 * Math.sqrt(f.distribution[i] / peak);
                    rect(
                        c,
                        15 + i * 11.6,
                        116 - height,
                        10,
                        height,
                        i === 7 || i === 8 ? secondary : accent,
                        0.82,
                    );
                }
            }
            break;
        case "filter_poles":
            {
                const x = 104,
                    y = 72;
                ring(c, x, y, 44, accent, 0.74);
                line(c, [32, y, 176, y], accent, 1, 0.5);
                line(c, [x, 27, x, 117], accent, 1, 0.5);
                for (let i = 0; i < 5; i++) {
                    const a = time * (0.88 + i * 0.09) + (i * TAU) / 5;
                    const r =
                        19 +
                        18 * clamp(f.spectra[i + 1]) +
                        7 * Math.sin(time * 2.1 + i);
                    const xx = x + r * Math.cos(a),
                        yy = y + r * Math.sin(a);
                    ring(c, x, y, r, secondary, 0.23, a - 0.38, a);
                    ring(c, xx, yy, 4.7, secondary, 0.96);
                    line(
                        c,
                        [xx - 4, yy - 4, xx + 4, yy + 4],
                        accent,
                        1.4,
                        0.81,
                    );
                    line(
                        c,
                        [xx - 4, yy + 4, xx + 4, yy - 4],
                        accent,
                        1.4,
                        0.81,
                    );
                }
            }
            break;
        case "memory_banks":
            {
                for (let i = 0; i < 5; i++) {
                    const left = 16 + i * 36;
                    const band = (p.band + i) % 8;
                    const used = clamp(
                        0.11 + 0.65 * f.spectra[band] + 0.12 * f.attack[band],
                    );
                    rect(c, left, 33, 30, 79, accent, 0.14);
                    rect(
                        c,
                        left,
                        112 - 79 * used,
                        30,
                        79 * used,
                        i % 2 ? secondary : accent,
                        0.65,
                    );
                    rect(c, left, 110 - 79 * used, 30, 2.3, secondary, 0.9);
                    for (let n = 0; n < 3; n++)
                        line(
                            c,
                            [left, 51 + n * 21, left + 30, 51 + n * 21],
                            accent,
                            1.1,
                            0.48,
                        );
                    text(
                        c,
                        String.fromCharCode(65 + i),
                        left + 12,
                        125,
                        accent,
                        8,
                    );
                }
            }
            break;
        case "packet_arrival":
            {
                for (let row = 0; row < 4; row++) {
                    const y = 32 + row * 23;
                    line(c, [14, y + 9, 193, y + 9], accent, 1, 0.44);
                    for (let i = 0; i < 8; i++) {
                        const offset =
                            (time * (40 + row * 15) + i * 27 + row * 41) % 175;
                        const width = 7 + rand(i + row * 18) * 17;
                        rect(
                            c,
                            14 + offset,
                            y,
                            width,
                            15,
                            i % 3 ? accent : secondary,
                            0.34 + 0.5 * rand(i + row * 28),
                        );
                    }
                }
            }
            break;
        case "eye_pattern":
            {
                grid(c, accent, 12, 29, 184, 91, 22, 17);
                const phase = (time * 0.56) % 1;
                const sweep = 15 + 178 * phase;
                rect(c, sweep - 5, 26, 11, 96, accent, 0.14);
                for (let trace = 0; trace < 7; trace++) {
                    const points = [];
                    for (let n = 0; n <= 70; n++) {
                        const a = n / 70,
                            envelope = Math.sin(TAU * a + time * 0.92) ** 2;
                        const shift =
                            (0.48 + 0.27 * clamp(f.spectra[(trace + 1) % 8])) *
                            38;
                        const y =
                            73 +
                            (trace - 3) * 0.8 +
                            (trace < 3 ? -1 : 1) * shift * envelope +
                            Math.sin(time * 3.4 + a * TAU + trace * 0.77) *
                                4.4;
                        points.push(15 + 178 * a, y);
                    }
                    line(
                        c,
                        points,
                        trace === 3 ? secondary : accent,
                        1.14,
                        0.75,
                    );
                }
                line(c, [sweep, 30, sweep, 120], secondary, 1.34, 0.82);
            }
            break;
        case "xy_scope":
            {
                grid(c, accent, 12, 27, 187, 93, 19, 13);
                const waveform = Array.from({ length: 64 }, (_, i) => [
                    106 + 85 * f.waves[0][i],
                    74 + 47 * f.waves[1][i],
                ]);
                line(c, waveform.flat(), accent, 1.3, 0.88);
                const last = waveform.at(-1);
                dot(c, ...last, 3.1, secondary, 0.9);
            }
            break;
        case "routing_chords":
            {
                const nodes = Array.from({ length: 12 }, (_, i) => {
                    const a = (TAU * i) / 12 - 0.06 * Math.sin(time * 0.83);
                    return [106 + 80 * Math.cos(a), 73 + 43 * Math.sin(a)];
                });
                line(c, [...nodes.flat(), ...nodes[0]], accent, 0.85, 0.39);
                const layout = f.events[p.band];
                for (let n = 0; n < 8; n++) {
                    const send = (n * 2 + layout) % 12,
                        receive = (n * 3 + 5 + layout * 2) % 12;
                    if (send === receive) continue;
                    const [sx, sy] = nodes[send],
                        [dx, dy] = nodes[receive];
                    const phase =
                        (f.transport[(p.band + n) % 8] * (0.95 + 0.12 * n) +
                            n * 0.213) %
                        1;
                    line(
                        c,
                        [sx, sy, dx, dy],
                        accent,
                        1.15,
                        0.26 + 0.35 * f.spectra[n % 8],
                    );
                    const trail = Math.max(phase - 0.21, 0);
                    const tx = lerp(sx, dx, trail),
                        ty = lerp(sy, dy, trail);
                    const hx = lerp(sx, dx, phase),
                        hy = lerp(sy, dy, phase);
                    line(
                        c,
                        [tx, ty, hx, hy],
                        n % 3 ? accent : secondary,
                        3.0,
                        0.81,
                    );
                    dot(c, hx, hy, 2.7, secondary, 0.95);
                }
                nodes.forEach(([x, y], i) => {
                    const glow =
                        (0.5 + 0.5 * Math.sin(time * 3 + i * 0.92)) ** 3;
                    dot(
                        c,
                        x,
                        y,
                        2.0 + 2.6 * glow,
                        secondary,
                        0.54 + 0.4 * glow,
                    );
                });
            }
            break;
        case "harmonic_rings":
            {
                const centerX = 105 + 8 * Math.sin(time * 1.15),
                    centerY = 73 + 4 * Math.sin(time * 1.34);
                for (let ringIndex = 0; ringIndex < 6; ringIndex++) {
                    const base = 11 + ringIndex * 6.3;
                    const level = clamp(f.spectra[(ringIndex + 1) % 8]);
                    const swell = 1.7 + 3.7 * level;
                    const phase = time * (2.34 + ringIndex * 0.26);
                    const curve = Array.from({ length: 73 }, (_, i) => {
                        const a = (TAU * i) / 72;
                        const contour =
                            base +
                            3.5 * Math.sin(time * 2.31 - ringIndex * 0.73) +
                            swell * Math.sin(a * (ringIndex + 3) + phase);
                        return [
                            centerX + contour * 1.51 * Math.cos(a),
                            centerY + contour * 0.84 * Math.sin(a),
                        ];
                    });
                    line(
                        c,
                        curve.flat(),
                        ringIndex % 2 ? secondary : accent,
                        1.4,
                        0.44 + 0.45 * level,
                    );
                    const trace = Math.floor(
                        (f.transport[(ringIndex + 1) % 8] *
                            (37 + ringIndex * 5) +
                            ringIndex * 9) %
                            72,
                    );
                    const path = Array.from(
                        { length: 11 },
                        (_, n) => curve[(trace + n) % 72],
                    ).flat();
                    line(c, path, secondary, 2.2, 0.71);
                    dot(c, ...curve[(trace + 10) % 72], 2.6, secondary, 0.9);
                }
            }
            break;
        case "spectrum":
            {
                grid(c, accent, 11, 25, 187, 98, 18, 14);
                const envelope = [];
                for (let j = 0; j < 42; j++) {
                    const value = f.fine[j];
                    const height = 6 + 91 * clamp(value * 1.13) ** 1.26;
                    const x = 12 + j * 4.4;
                    const hue = j % 7 === 0 ? secondary : accent;
                    rect(
                        c,
                        x - 1,
                        117 - height - 1,
                        4.75,
                        height + 2,
                        hue,
                        0.14 * opacity,
                    );
                    rect(
                        c,
                        x,
                        117 - height,
                        2.75,
                        height,
                        hue,
                        (0.52 + 0.46 * value) * opacity,
                    );
                    rect(
                        c,
                        x,
                        116 - height,
                        2.75,
                        2.2,
                        secondary,
                        0.95 * opacity,
                    );
                    envelope.push(x, 112 - height);
                    rect(c, x, 118, 2.75, 2, accent, 0.32 * opacity);
                }
                line(c, envelope, secondary, 1, 0.68 * opacity);
                const cursor = 13 + ((time * 11 + p.i * 29) % 181);
                line(
                    c,
                    [cursor, 30, cursor, 120],
                    accent,
                    0.6,
                    0.58 * opacity,
                );
                text(
                    c,
                    "25 HZ      250           2K      8K",
                    13,
                    126,
                    accent,
                    5.4,
                    0.61,
                );
            }
            break;
        case "orbit":
            {
                const cx = 104,
                    cy = 72;
                for (let k = 0; k < 12; k++) {
                    const a = (k * TAU) / 12;
                    line(
                        c,
                        [
                            cx + 58 * Math.cos(a),
                            cy + 43 * Math.sin(a),
                            cx + 63 * Math.cos(a),
                            cy + 46 * Math.sin(a),
                        ],
                        accent,
                        0.8,
                        0.54,
                    );
                }
                line(c, [37, cy, 172, cy], accent, 0.6, 0.23);
                line(c, [cx, 24, cx, 122], accent, 0.6, 0.23);
                for (let j = 0; j < 3; j++) {
                    const k = time * (0.22 + 0.12 * j) + j * 2.12;
                    c.save();
                    c.translate(cx, cy);
                    c.rotate(k * 0.38 + j * 0.48);
                    c.scale(1, 0.42 + j * 0.12);
                    ring(c, 0, 0, 33 + j * 12, accent, 0.58 + 0.19 * y);
                    ring(
                        c,
                        0,
                        0,
                        33 + j * 12,
                        secondary,
                        0.92,
                        k,
                        k + 0.59 + f.spectra[j + 3] * 0.33,
                    );
                    const theta = k * (1 + j * 0.3);
                    dot(
                        c,
                        (33 + j * 12) * Math.cos(theta),
                        (33 + j * 12) * Math.sin(theta),
                        2.0,
                        accent,
                        0.95,
                    );
                    c.restore();
                }
                dot(c, cx, cy, 10, accent, 0.15);
                ring(c, cx, cy, 10, accent, 0.65);
                dot(c, cx, cy, 2, secondary);
                text(c, "TARGET α", 12, 35, accent);
                text(c, 62 + Math.round(y * 44) + " m/s", 157, 113, accent);
                for (let i = 0; i < 5; i++) {
                    const amp = clamp(
                        f.spectra[(i + 2) % 8] *
                            (0.73 + 0.21 * Math.sin(time * 1.3 + i)),
                    );
                    const py = 47 + i * 9;
                    rect(c, 13, py, 26, 3, accent, 0.18);
                    rect(c, 13, py, 26 * amp, 3, secondary, 0.71);
                    text(
                        c,
                        ["AZ", "EL", "HV", "DV", "RT"][i],
                        12,
                        py - 2,
                        accent,
                        4.4,
                        0.76,
                    );
                }
                line(c, [87, 116, 125, 116], secondary, 0.9, 0.71);
                text(c, "ΔV  /  INERTIAL", 12, 121, accent, 5.8);
            }
            break;
        case "phase":
            {
                const cx = 103,
                    cy = 72;
                for (let n = 0; n < 4; n++) {
                    const hue = n % 2 ? secondary : accent;
                    const rx = 7 + ((time * 13 + n * 32) % 189);
                    line(c, [rx, 30, rx, 118], hue, 1, 0.2);
                }
                for (let j = 1; j <= 4; j++)
                    ring(c, cx, cy, 11 * j, accent, 0.2 + 0.07 * j);
                for (let j = 0; j < 8; j++) {
                    const a = (j * TAU) / 8;
                    line(
                        c,
                        [cx, cy, cx + 47 * Math.cos(a), cy + 47 * Math.sin(a)],
                        accent,
                        0.6,
                        0.28,
                    );
                }
                const xy = [];
                for (let j = 0; j < 3; j++) {
                    const a =
                        time * (0.86 + 0.08 * j) +
                        (TAU * j) / 3 +
                        f.spectra[2 + j] * 0.12;
                    const r = 18 + 24 * clamp(f.spectra[(j + p.band) % 8]);
                    const x = cx + Math.cos(a) * r,
                        py = cy + Math.sin(a) * r;
                    line(
                        c,
                        [cx, cy, x, py],
                        j % 2 ? secondary : accent,
                        1.15,
                        0.94,
                    );
                    dot(c, x, py, 2.1, secondary);
                    xy.push(x, py);
                }
                line(c, [...xy, ...xy.slice(0, 2)], accent, 1.15, 0.64);
                for (let n = 0; n < 3; n++) {
                    const angle = time * 0.67 + (n * TAU) / 3;
                    for (let j = 0; j < 9; j++) {
                        const older = features[Math.max(0, idx - (9 - j) * 2)];
                        const r =
                            18 + 24 * clamp(older.spectra[(n + p.band) % 8]);
                        dot(
                            c,
                            cx + Math.cos(angle - j * 0.055) * r,
                            cy + Math.sin(angle - j * 0.055) * r,
                            1.4,
                            secondary,
                            0.22 + j * 0.055,
                        );
                    }
                }
                for (let n = 0; n < 3; n++)
                    text(
                        c,
                        ["A   ", "B   ", "C   "][n] +
                            Math.round(f.spectra[n + 1] * 120) +
                            "°",
                        155,
                        38 + n * 15,
                        accent,
                        6.3,
                    );
                text(c, "REF 4.20 µS", 12, 114, accent, 6);
            }
            break;
        case "timing":
        case "steps":
            {
                grid(c, accent, 10, 29, 188, 92, 14, 10);
                const cursor =
                    11 + ((time * (21 + (p.i % 6)) * (0.75 + 0.23 * y)) % 185);
                rect(c, cursor - 5, 27, 10, 94, accent, 0.11);
                for (let row = 0; row < 5; row++) {
                    const yy = 43 + row * 17,
                        period = 14 + row * 4 + (p.i % 4);
                    let q = [
                        22,
                        yy - (Math.floor(time * (2 + row * 0.11)) & 1) * 7,
                    ];
                    let last = q[1];
                    for (let j = 0; j < 15; j++) {
                        const x = 22 + j * period * 0.72;
                        if (x > 197) break;
                        const v =
                            yy -
                            ((Math.floor(time * (2 + row * 0.11)) + j + row) %
                                [2, 3, 4, 3, 2][row] ===
                            0
                                ? 7
                                : 0);
                        q.push(x, last, x, v);
                        last = v;
                    }
                    q.push(197, last);
                    line(
                        c,
                        q,
                        row === 2 ? secondary : accent,
                        1.2,
                        0.84 * opacity,
                    );
                    text(c, "D" + row, 11, yy - 1, accent, 5.7, 0.7);
                }
                line(c, [cursor, 28, cursor, 122], secondary, 0.9, 0.96);
            }
            break;
        case "thermal":
        case "waterfall":
            {
                const landscape = p.kind === "thermal";
                const cols = 28,
                    rows = 14,
                    sw = 6.25,
                    sh = 6;
                const lag = landscape ? 8 : 2;
                for (let j = 0; j < rows; j++) {
                    const h = features[Math.max(0, idx - j * lag - (p.i % 3))];
                    for (let n = 0; n < cols; n++) {
                        const band = Math.min(7, Math.floor(n / 3.6));
                        const v = landscape
                            ? Math.max(
                                  0,
                                  1 -
                                      Math.hypot(
                                          (n -
                                              13 -
                                              Math.sin(time * 0.44) * 4) *
                                              0.075,
                                          (j - 7) * 0.12,
                                      ),
                              ) *
                              (0.34 + h.spectra[band] * 0.65)
                            : h.fine[
                                  Math.min(41, Math.floor((n * 42) / cols))
                              ] ** 1.45;
                        rect(
                            c,
                            12 + n * sw,
                            31 + j * sh,
                            sw - 0.6,
                            sh - 0.65,
                            (n + j + p.i) % 12 === 0 ? secondary : accent,
                            clamp(v * 0.8 + 0.04 * rand(n + j * 35 + p.i)) *
                                opacity,
                        );
                    }
                }
                for (let k = 0; k < 12; k++)
                    rect(
                        c,
                        192,
                        31 + k * 7,
                        5,
                        5,
                        k < 5 ? secondary : accent,
                        0.88 - k * 0.055,
                    );
                if (landscape) {
                    const x = 100 + Math.sin(time * 0.44) * 15,
                        yy = 75;
                    for (let n = 1; n <= 5; n++) {
                        const o = c.createLinearGradient(15, 125, 190, 22);
                        o.addColorStop(0, accent);
                        o.addColorStop(0.57, secondary);
                        o.addColorStop(1, accent);
                        const pts = [];
                        for (let j = 0; j <= 48; j++) {
                            const a = (j * TAU) / 48;
                            pts.push(
                                x +
                                    Math.cos(a) * (12 + 10 * n) +
                                    7 * Math.sin(2 * a + time * 0.95),
                                yy +
                                    Math.sin(a) * (4 + 6 * n) +
                                    3 * Math.sin(a * 4 + time),
                            );
                        }
                        line(
                            c,
                            pts,
                            o,
                            n === 4 ? 1.2 : 0.65,
                            0.28 + 0.074 * n,
                        );
                    }
                }
                text(
                    c,
                    landscape ? "ENERGY FIELD 17" : "FREQUENCY × TIME",
                    12,
                    123,
                    accent,
                    6,
                    0.87,
                );
            }
            break;
        case "bars":
        case "meters":
            {
                for (let j = 0; j < 8; j++) {
                    const h = features[Math.max(0, idx - (j % 4) * 3)];
                    const amount = clamp(h.spectra[j] * 0.9);
                    const yy = 28 + j * 12;
                    text(
                        c,
                        String(j + 1).padStart(2, "0"),
                        12,
                        yy + 7,
                        accent,
                        6,
                    );
                    for (let n = 0; n < 28; n++)
                        rect(
                            c,
                            26 + n * 5.65,
                            yy,
                            3.85,
                            7,
                            n < 20 ? accent : secondary,
                            ((n + 0.7) / 28 <= amount ? 0.76 : 0.12) * opacity,
                        );
                    text(c, Math.round(amount * 93), 187, yy + 7, accent, 5.9);
                }
            }
            break;
        case "traces":
        case "ridges":
            {
                grid(c, accent, 11, 26, 188, 98, 15, 11);
                for (let j = 0; j < 3; j++) {
                    const band = p.kind === "ridges" ? j * 2 + 2 : j;
                    const pos = 44 + j * 32;
                    const h = features[Math.max(0, idx - j * (3 + (p.i % 6)))];
                    const stretch = 0.35 + 0.48 * h.spectra[band];
                    const pts = [];
                    for (let n = 0; n < 64; n++) {
                        const sample =
                            j === 1
                                ? h.waves[1][n]
                                : j === 2
                                  ? (h.waves[0][n] + h.waves[1][n]) * 0.5
                                  : h.waves[0][n];
                        pts.push(
                            12 + n * 2.94,
                            pos + sample * 27 * (0.86 + stretch),
                        );
                    }
                    line(
                        c,
                        pts,
                        j === 1 ? secondary : accent,
                        1.48,
                        0.86 * opacity,
                    );
                    text(c, "CH " + (j + 1), 17, pos - 10, accent, 5.8, 0.53);
                }
                const read = ((time * 22) % 176) + 15;
                line(c, [read, 29, read, 123], accent, 0.8, 0.53);
            }
            break;
        case "log":
        case "datalog":
            {
                const current =
                    f.events[p.band] +
                    Math.floor(f.transport[(p.band + 2) % 8] * 2.0);
                for (let j = 0; j < 8; j++) {
                    const order = current + j - 7;
                    const msg =
                        logWords[(order + 10000 + p.i * 3) % logWords.length];
                    const row = 30 + j * 12;
                    if (j === 7)
                        rect(
                            c,
                            11,
                            row - 6,
                            188,
                            10,
                            accent,
                            0.15 + 0.14 * hit,
                        );
                    if (j % 2 === 0 && j < 7)
                        rect(c, 11, row - 6, 188, 10, accent, 0.039);
                    text(
                        c,
                        (
                            "0000" +
                            Math.max(0, order + 741 + p.i * 30)
                                .toString(16)
                                .toUpperCase()
                        ).slice(-4) +
                            " " +
                            msg,
                        15,
                        row,
                        accent,
                        6.8,
                        j === 7 ? 1 : 0.65,
                    );
                    text(
                        c,
                        ["OP", "CRC", "RDY", "OK"][(order + 2048) % 4] +
                            " " +
                            Math.round(10 + rand(order + p.i) * 90),
                        151,
                        row,
                        j === 7 ? secondary : accent,
                        6.1,
                        0.78,
                    );
                }
                text(c, "2A: CONTROL BUS // MONITOR", 13, 122, accent, 5.8);
            }
            break;
        case "radar":
            {
                const cx = 106,
                    cy = 74,
                    r = 47,
                    scan = time * (0.91 + p.i * 0.012) + 0.17 * f.phase;
                for (let j = 1; j <= 4; j++)
                    ring(c, cx, cy, (j * r) / 4, accent, 0.57);
                for (let j = 0; j < 8; j++) {
                    const a = (j * TAU) / 8;
                    line(
                        c,
                        [
                            cx + (r + 2) * Math.cos(a),
                            cy + (r + 2) * Math.sin(a),
                            cx + (r + 5) * Math.cos(a),
                            cy + (r + 5) * Math.sin(a),
                        ],
                        accent,
                        0.8,
                        0.77,
                    );
                }
                for (let j = 0; j < 12; j++) {
                    const a = (j * TAU) / 12;
                    line(
                        c,
                        [cx, cy, cx + r * Math.cos(a), cy + r * Math.sin(a)],
                        accent,
                        0.65,
                        0.22,
                    );
                }
                for (let j = 0; j < 19; j++) {
                    const a = scan - j * 0.043;
                    line(
                        c,
                        [cx, cy, cx + r * Math.cos(a), cy + r * Math.sin(a)],
                        j < 2 ? secondary : accent,
                        2.2,
                        (1 - j / 19) * 0.53,
                    );
                }
                ring(
                    c,
                    cx,
                    cy,
                    r + 2,
                    secondary,
                    0.76,
                    scan - 0.39,
                    scan + 0.042,
                );
                for (let j = 0; j < 8; j++) {
                    const a =
                            rand(j + 3 + p.i) * TAU +
                            f.transport[(p.band + j) % 8] *
                                0.025 *
                                (j % 2 ? 1 : -1),
                        distance = 10 + rand(j + 22 + p.i) * 32;
                    const x = cx + distance * Math.cos(a),
                        yy = cy + distance * Math.sin(a);
                    const intensity =
                        0.32 +
                        0.64 * Math.max(0, Math.cos((a - scan) * 0.9)) ** 6;
                    dot(
                        c,
                        x,
                        yy,
                        1.8 + (j % 3 === 0 ? y : 0.3),
                        j % 3 === 0 ? secondary : accent,
                        intensity,
                    );
                    if (j % 3 === 0) {
                        ring(c, x, yy, 4 + 2 * y, accent, intensity * 0.76);
                        text(
                            c,
                            "0" + (j + 2),
                            x + 4,
                            yy - 3,
                            accent,
                            4.6,
                            0.7,
                        );
                    }
                }
                text(
                    c,
                    "GAIN " + Math.round(40 + 40 * y),
                    13,
                    40,
                    accent,
                    6.5,
                );
                text(
                    c,
                    "AZ " +
                        String(
                            ((Math.floor((scan * 180) / Math.PI) % 360) +
                                360) %
                                360,
                        ).padStart(3, "0"),
                    157,
                    113,
                    accent,
                    6.5,
                );
                text(c, "RANGE 162.4", 13, 113, accent, 5.9);
            }
            break;
        case "schematic":
            {
                const ports = [
                    [24, 41],
                    [25, 74],
                    [24, 107],
                    [74, 58],
                    [74, 93],
                    [125, 40],
                    [125, 74],
                    [125, 108],
                    [176, 57],
                    [176, 96],
                ];
                const links = [
                    [0, 3],
                    [1, 3],
                    [1, 4],
                    [2, 4],
                    [3, 5],
                    [3, 6],
                    [4, 6],
                    [4, 7],
                    [5, 8],
                    [6, 8],
                    [6, 9],
                    [7, 9],
                ];
                for (let j = 0; j < links.length; j++) {
                    const [a, b] = links[j],
                        [x, yy] = ports[a],
                        [u, v] = ports[b],
                        c1 = (x + u) / 2;
                    const active =
                        Math.floor(time * (1 + (j % 4) * 0.21) + j * 0.23) %
                            5 <
                        2;
                    line(
                        c,
                        [x, yy, c1, yy, c1, v, u, v],
                        accent,
                        0.8,
                        active ? 0.7 : 0.25,
                    );
                    if (active) {
                        const drift =
                            (time * (0.61 + j * 0.029) + j * 0.127) % 1;
                        const dx =
                            drift < 0.4
                                ? lerp(x, c1, drift / 0.4)
                                : drift > 0.68
                                  ? lerp(c1, u, (drift - 0.68) / 0.32)
                                  : c1;
                        const dy =
                            drift < 0.4
                                ? yy
                                : drift > 0.68
                                  ? v
                                  : lerp(yy, v, (drift - 0.4) / 0.28);
                        dot(c, dx, dy, 1.1 + y * 1.2, secondary, 0.97);
                    }
                }
                for (let j = 0; j < ports.length; j++) {
                    const [x, y2] = ports[j];
                    rect(c, x - 10, y2 - 5, 20, 10, palettes[p.i % 4][0]);
                    line(
                        c,
                        [
                            x - 10,
                            y2 - 5,
                            x + 10,
                            y2 - 5,
                            x + 10,
                            y2 + 5,
                            x - 10,
                            y2 + 5,
                            x - 10,
                            y2 - 5,
                        ],
                        accent,
                        0.69,
                        0.92,
                    );
                    text(
                        c,
                        (j < 3 ? "IN" : j > 7 ? "OU" : "R") + (j + 1),
                        x - 7,
                        y2 + 2,
                        accent,
                        5.3,
                    );
                }
                text(
                    c,
                    "SHUNT       BUS 04       92.5 V",
                    14,
                    123,
                    accent,
                    6,
                    0.76,
                );
            }
            break;
        case "matrix":
            {
                const speed = Math.floor((time + 0.23 * f.phase) * 2.1);
                for (let r = 0; r < 7; r++)
                    for (let col = 0; col < 16; col++) {
                        const tick = (r * 13 + col * 9 + speed) % 29;
                        const value = rand(p.i * 19 + r + col * 12);
                        const live = tick < 3 || value < 0.25;
                        const x = 12 + col * 11.55,
                            yy = 29 + r * 13.0;
                        rect(
                            c,
                            x,
                            yy,
                            8.9,
                            8.5,
                            live && tick < 3 ? secondary : accent,
                            live ? 0.77 : 0.14 + 0.3 * value,
                        );
                        if (live && r % 2 === 0)
                            line(
                                c,
                                [x + 2, yy + 4, x + 6, yy + 4],
                                palettes[p.i % 4][0],
                                0.68,
                                0.88,
                            );
                    }
                const scan = (speed % 16) * 11.55 + 9;
                line(c, [scan, 26, scan, 121], secondary, 1, 0.68);
                for (let k = 0; k < 4; k++) {
                    const row = (speed + k * 3) % 7,
                        col = (speed * 3 + k * 5) % 16,
                        x = 11 + col * 11.55,
                        yy = 28 + row * 13;
                    line(
                        c,
                        [
                            x,
                            yy,
                            x + 10.9,
                            yy,
                            x + 10.9,
                            yy + 11,
                            x,
                            yy + 11,
                            x,
                            yy,
                        ],
                        secondary,
                        0.9,
                        0.86,
                    );
                }
                text(c, "LATCH ADDRESS / CHAIN 03", 12, 124, accent, 6.1);
            }
            break;
    }
    glassInk = false;
    c.restore();
}

function loopFrame(frame, count) {
    // The same shots and poses run in both directions. Equal adjacent
    // endpoint frames make the transition exact at both ends.
    const phase = frame % (2 * count);
    return phase < count ? phase : 2 * count - 1 - phase;
}
function animation(c, frame) {
    const clip = motion[0];
    if (!clip) return;
    const current = loopFrame(frame, clip.frames);
    c.drawImage(
        clip.image,
        (current % 16) * 192,
        Math.floor(current / 16) * 120,
        192,
        120,
        360,
        276,
        192,
        120,
    );
}
function draw(frame) {
    const f = features[frame];
    scene.save();
    scene.drawImage(plate, 0, 0);
    projection.clear();
    for (const p of panels) graphics(projection.ctx, p, frame);
    projection.render();
    scene.drawImage(projection.canvas, 0, 0, WIDTH, HEIGHT);
    animation(scene, frame);
    const glow = scene.createRadialGradient(429, 323, 0, 429, 323, 32);
    glow.addColorStop(
        0,
        "rgba(211,142,55," + (0.025 + 0.043 * f.spectra[1]) + ")",
    );
    glow.addColorStop(1, "rgba(211,142,55,0)");
    rect(scene, 398, 287, 73, 70, glow);
    scene.restore();
    return output;
}
window.__hf ??= {};
window.__hf.buildReady ??= {};
const ready = initialize().then(() => draw(0));
window.__hf.buildReady.controlRoom = ready;
window.addEventListener("hf-seek", (event) => {
    const frame = Math.max(0, Math.floor(event.detail.time * FPS + 1e-6));
    event.detail.waitUntil(
        ready.then(() => draw(Math.min(imageLength - 1, frame))),
    );
});
