import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const cli = fileURLToPath(new URL("./usage.mjs", import.meta.url));
const marker = "private-example";
function run(...paths) {
    const result = spawnSync(process.execPath, [cli, ...paths], {
        encoding: "utf8",
        timeout: 5000,
    });
    assert.ifError(result.error);
    assert.ok(!(result.stdout + result.stderr).includes(marker));
    return result;
}

function fixture(name, ...records) {
    const path = join(process.env.TEST_TMPDIR, marker + name + ".jsonl");
    writeFileSync(path, records.map((r) => JSON.stringify(r)).join("\n"));
    return path;
}

function metadata(id, fields = {}) {
    return { type: "session_meta", payload: { id, ...fields } };
}

function request(thread, response, seconds, cached = 500) {
    return {
        type: "token_usage_record",
        timestamp: new Date(seconds * 1000).toISOString(),
        payload: {
            thread_id: thread,
            root_turn_id: "root",
            response_id: response,
            usage: {
                input_tokens: 10500,
                cached_input_tokens: cached,
                output_tokens: 30,
                reasoning_output_tokens: 10,
                total_tokens: 10530,
            },
            thread_token_usage: { total_tokens: 200000 },
        },
    };
}

const main = fixture("main", metadata(marker), request(marker, "a", 0));
const child = fixture(
    "child",
    metadata("child", {
        source: { subagent: { thread_spawn: {} } },
        subagent_history_start_ordinal: 2,
    }),
    metadata(marker),
    request("child", "inherited", 1),
    request(marker, "foreign", 2),
    {
        type: "compacted",
        payload: {
            latest_token_usage_record: request(marker, "a", 0).payload,
        },
    },
    { type: "event_msg", payload: { type: "token_count" } },
    request("child", "b", 3, 10400),
);
const empty = fixture("empty", metadata("interrupted"));
const result = run(main, child, main, empty);
assert.equal(result.status, 0, result.stderr);
const report = JSON.parse(result.stdout);
assert.equal(report.main.requests, 1);
assert.equal(report.subagent.requests, 1);
assert.equal(report.guardian.requests, 0);
assert.equal(report.guardian.tokens, null);
assert.deepEqual(report.all, {
    threads: 3,
    unmeteredThreads: 1,
    requests: 2,
    tokens: {
        input: 21000,
        cachedInput: 10900,
        uncachedInput: 10100,
        output: 60,
        total: 21060,
        uncachedAndOutput: 10160,
        largeUncachedInput: 10000,
    },
    largeRequests: 1,
});

function review(id, seconds, cwd = marker, parent = marker, turn = "root") {
    const action = { command: ["echo", marker], cwd, tool: "exec_command" };
    const text = "Action\n" + JSON.stringify(action, null, 2) + "\nEnd";
    const event = request(id, id, seconds);
    event.payload.root_turn_id = turn;
    return fixture(
        id,
        metadata(id, {
            source: { subagent: { other: "guardian" } },
            parent_thread_id: parent,
        }),
        {
            type: "response_item",
            payload: { type: "message", role: "user", content: [{ text }] },
        },
        event,
        {
            type: "event_msg",
            payload: {
                type: "task_complete",
                last_agent_message: JSON.stringify({
                    outcome: id === "second" ? "deny" : "allow",
                }),
            },
        },
    );
}

const reviews = run(
    review("second", 59),
    review("first", 0),
    review("late", 119),
    review("different", 120, "other"),
    review("unrelated", 125, marker, "other-parent"),
    review("other-turn", 126, marker, marker, "new-turn"),
);
assert.equal(reviews.status, 0, reviews.stderr);
assert.equal(JSON.parse(reviews.stdout).guardian.requests, 6);
assert.deepEqual(JSON.parse(reviews.stdout).approvalReviews, {
    recognized: 6,
    rapidContextRepeats: 1,
    repeatedUncachedInput: 10000,
});

const invalid = fixture(
    "invalid",
    metadata(marker),
    request(marker, "bad", 0, 10501),
);
const inconsistent = fixture(
    "conflict",
    metadata(marker),
    request(marker, "a", 0, 0),
);
const broken = fixture("broken", metadata(marker));
writeFileSync(broken, "{" + marker);
for (const args of [
    [],
    [main, invalid],
    [main, inconsistent],
    [broken],
    [main + ".missing"],
]) {
    const error = run(...args);
    assert.notEqual(error.status, 0);
    assert.equal(error.stdout, "");
    assert.ok(error.stderr);
}
