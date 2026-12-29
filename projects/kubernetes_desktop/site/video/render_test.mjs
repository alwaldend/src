import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";

const [film, guest, launcher, cluster] = process.argv.slice(2);
const { streams, format } = JSON.parse(
    execFileSync("ffprobe", [
        "-v",
        "error",
        "-count_frames",
        "-select_streams",
        "v",
        "-show_entries",
        "stream=codec_name,width,height,r_frame_rate,nb_read_frames:format=duration",
        "-of",
        "json",
        film,
    ]),
);
assert.deepEqual(streams, [
    {
        codec_name: "vp9",
        width: 2880,
        height: 1080,
        r_frame_rate: "25/1",
        nb_read_frames: "1250",
    },
]);

assert.ok(Math.abs(Number(format.duration) - 50) < 0.05);

const pcm = execFileSync("ffmpeg", [
    "-v",
    "error",
    "-i",
    film,
    "-map",
    "0:a:0",
    "-ac",
    "1",
    "-ar",
    "8000",
    "-f",
    "s16le",
    "-",
]);
const audio = new Int16Array(pcm.buffer, pcm.byteOffset, pcm.length / 2);
assert.ok(Math.abs(audio.length / 8000 - 50) < 0.05);
for (let second = 0; second < 50; second++) {
    const section = audio.subarray(second * 8000, (second + 1) * 8000);
    assert.ok(
        section.some((sample) => Math.abs(sample) > 100),
        `Silent at ${second}s`,
    );
}

// Compare complete panes with their source frames, including the blank
// guest display while the launch command is being typed.
function sample(path, seconds, crop = "") {
    return execFileSync("ffmpeg", [
        "-v",
        "error",
        "-ss",
        String(seconds),
        "-i",
        path,
        "-frames:v",
        "1",
        "-vf",
        crop + "scale=160:96:flags=area,format=gray",
        "-f",
        "rawvideo",
        "-",
    ]);
}

function checkPane(source, crop, times) {
    for (const seconds of times) {
        const expected = sample(source, seconds);
        const actual = sample(film, seconds, "crop=" + crop + ",");
        assert.equal(expected.length, 160 * 96);
        assert.equal(actual.length, expected.length);

        // Screen blending lifts the black terminal background.
        const background = source === guest ? 0 : Math.min(...actual);
        let error = 0;
        let textError = 0;
        let textContrast = 0;
        let textPixels = 0;
        for (const [i, value] of expected.entries()) {
            const blended = value + background * (1 - value / 255);
            const difference = Math.abs(actual[i] - blended);
            error += difference;
            // A single prompt can disappear in a mostly empty terminal.
            if (source !== guest && value >= 64) {
                textError += difference;
                // Source text is on black, so its contrast equals its value.
                textContrast += (actual[i] - background) / value;
                textPixels++;
            }
        }
        assert.ok(
            error / expected.length < 3,
            `Unexpected ${source} content at ${seconds}s`,
        );
        if (source !== guest) {
            // A white pane can match every blended pixel while hiding all text.
            assert.ok(
                textContrast / textPixels >= 0.5,
                `Low terminal contrast in ${source} at ${seconds}s`,
            );
            assert.ok(
                textError / textPixels < 15,
                `Missing or obscured terminal text in ${source} at ${seconds}s`,
            );
        }
    }
}

checkPane(guest, "1800:1080:0:0", [1, 6, 16, 23, 28, 38, 49]);
checkPane(launcher, "1040:426:1822:26", [1, 5, 15, 49]);
checkPane(cluster, "1040:548:1822:507", [17, 23, 26.6, 38, 49]);
