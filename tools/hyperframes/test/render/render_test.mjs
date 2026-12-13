import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";

const video = process.argv[2];
const { streams } = JSON.parse(
    execFileSync("ffprobe", [
        "-v",
        "error",
        "-count_frames",
        "-select_streams",
        "v",
        "-show_entries",
        "stream=codec_name,width,height,r_frame_rate,nb_read_frames",
        "-of",
        "json",
        video,
    ]),
);
assert.deepEqual(streams, [
    {
        codec_name: "vp9",
        width: 320,
        height: 180,
        r_frame_rate: "24/1",
        nb_read_frames: "24",
    },
]);

// Check the left and right tiles in the image loaded through the nested stylesheet.
const rgb = execFileSync("ffmpeg", [
    "-v",
    "error",
    "-i",
    video,
    "-frames:v",
    "1",
    "-vf",
    "format=rgb24,scale=2:1:flags=neighbor",
    "-f",
    "rawvideo",
    "-pix_fmt",
    "rgb24",
    "-",
]);
assert.equal(rgb.length, 6);
for (const [channel, expected] of [32, 180, 96, 250, 50, 16].entries()) {
    assert.ok(
        Math.abs(rgb[channel] - expected) < 8,
        `Unexpected frame color ${[...rgb]}`,
    );
}
