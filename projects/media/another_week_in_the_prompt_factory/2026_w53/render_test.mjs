import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";

const [loop, film, still, song] = process.argv.slice(2);

function packets(file) {
    const { packets } = JSON.parse(
        execFileSync(
            "ffprobe",
            [
                "-v",
                "error",
                "-select_streams",
                "v:0",
                "-show_packets",
                "-show_entries",
                "packet=pts_time,data_hash",
                "-show_data_hash",
                "sha256",
                "-of",
                "json",
                file,
            ],
            { maxBuffer: 32 * 1024 * 1024 },
        ),
    );
    return packets;
}

function digest(file, ...options) {
    return execFileSync("ffmpeg", [
        "-nostdin",
        "-v",
        "error",
        "-i",
        file,
        ...options,
        "-f",
        "hash",
        "-",
    ])
        .toString()
        .trim();
}

const cycle = packets(loop);
const movie = packets(film);
assert.equal(cycle.length, 1440);
assert.equal(movie.length, cycle.length * 24);
const seconds = 27456647 / 48000;
for (const [i, packet] of movie.entries()) {
    const original = cycle[i % cycle.length];
    assert.equal(
        packet.data_hash,
        original.data_hash,
        `Picture at frame ${i + 1}`,
    );
    const expected = (seconds * i) / movie.length;
    assert.ok(
        Math.abs(Number(packet.pts_time) - expected) <= 0.000501,
        `Time at frame ${i + 1}`,
    );
}

const pixels = ["-map", "0:v:0", "-pix_fmt", "rgb24", "-frames:v", "1"];
assert.equal(
    digest(still, ...pixels),
    digest(loop, ...pixels, "-vf", "select=eq(n\\,1091)"),
    "Still must show frame 1092",
);
const audio = ["-map", "0:a:0", "-c:a", "pcm_s16le"];
assert.equal(digest(film, ...audio), digest(song, ...audio), "Full recording");
