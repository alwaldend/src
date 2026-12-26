// Aggregate only local provider requests. Never print raw rollout fields.
import { createHash } from "node:crypto";
import { createReadStream, statSync } from "node:fs";
import { resolve } from "node:path";
import { createInterface } from "node:readline";

const responses = new Map();
const reviews = [];

function counters() {
    const threads = new Set();
    const metered = new Set();
    let requests = 0;
    let largeRequests = 0;
    const tokens = {
        input: 0,
        cachedInput: 0,
        uncachedInput: 0,
        output: 0,
        total: 0,
        uncachedAndOutput: 0,
        largeUncachedInput: 0,
    };
    return {
        threads,
        add(thread, input, cached, output) {
            metered.add(thread);
            requests++;
            const fresh = input - cached;
            tokens.input += input;
            tokens.cachedInput += cached;
            tokens.uncachedInput += fresh;
            tokens.output += output;
            tokens.total += input + output;
            tokens.uncachedAndOutput += fresh + output;
            if (fresh >= 10000) {
                largeRequests++;
                tokens.largeUncachedInput += fresh;
            }
        },
        toJSON() {
            return {
                threads: threads.size,
                unmeteredThreads: threads.size - metered.size,
                requests,
                tokens: requests ? tokens : null,
                largeRequests,
            };
        },
    };
}

const all = counters();
const main = counters();
const guardian = counters();
const subagent = counters();

function role(meta) {
    const worker = meta.source?.subagent;
    if (
        meta.thread_source === "guardian_review" ||
        worker?.other === "guardian"
    )
        return guardian;
    return worker || meta.thread_source === "subagent" ? subagent : main;
}

// Guardian prompts embed a pretty-printed action. Keep only a digest of
// the complete object, including its working directory and justification.
function actionDigest(message) {
    const text = message.content.map((item) => item.text).join("");
    const start = text.lastIndexOf("\n{");
    const end = text.indexOf("\n}", start);
    if (end < 0) return;
    try {
        const action = JSON.parse(text.slice(start + 1, end + 2));
        if (action.tool === "exec_command" && Array.isArray(action.command))
            return createHash("sha256")
                .update(JSON.stringify(action))
                .digest("hex");
    } catch {
        // Other user messages can contain arbitrary prose or partial JSON.
    }
}

function approvalReviews() {
    const last = new Map();
    let rapidContextRepeats = 0;
    let repeatedUncachedInput = 0;
    for (const review of reviews.sort((a, b) => a.time - b.time)) {
        const prior = last.get(review.key);
        if (
            prior &&
            prior.thread !== review.thread &&
            review.time - prior.time < 60000
        ) {
            rapidContextRepeats++;
            repeatedUncachedInput += review.fresh;
        }
        last.set(review.key, review);
    }
    return {
        recognized: reviews.length,
        rapidContextRepeats,
        repeatedUncachedInput,
    };
}

async function read(file) {
    const path = resolve(process.env.BUILD_WORKING_DIRECTORY ?? ".", file);
    if (!statSync(path).isFile()) throw new Error();
    const lines = createInterface({
        input: createReadStream(path),
        crlfDelay: Infinity,
    });
    let meta, group, action;
    let ordinal = -1;
    for await (const line of lines) {
        ordinal++;
        if (ordinal && ordinal <= meta.subagent_history_start_ordinal)
            continue;
        const { type, payload: p, timestamp } = JSON.parse(line);
        if (!type || !p) throw new Error();
        if (!ordinal) {
            if (type !== "session_meta" || !p.id) throw new Error();
            meta = p;
            group = role(meta);
            all.threads.add(meta.id);
            group.threads.add(meta.id);
            continue;
        }
        if (
            group === guardian &&
            type === "response_item" &&
            p.type === "message" &&
            p.role === "user"
        )
            action = actionDigest(p);
        if (type !== "token_usage_record") continue;
        if (!p.thread_id) throw new Error();
        if (p.thread_id !== meta.id) continue;
        const {
            input_tokens: input,
            cached_input_tokens: cached,
            output_tokens: output,
        } = p.usage;
        if (
            !p.response_id ||
            ![input, cached, output].every(Number.isSafeInteger) ||
            cached < 0 ||
            input < cached ||
            output < 0
        )
            throw new Error();
        const key = JSON.stringify([meta.id, input, cached, output]);
        const prior = responses.get(p.response_id);
        if (prior && prior !== key) throw new Error();
        if (!prior) {
            responses.set(p.response_id, key);
            all.add(meta.id, input, cached, output);
            group.add(meta.id, input, cached, output);
            const time = Date.parse(timestamp);
            if (
                action &&
                meta.parent_thread_id &&
                p.root_turn_id &&
                Number.isFinite(time)
            )
                reviews.push({
                    key: JSON.stringify([
                        meta.parent_thread_id,
                        p.root_turn_id,
                        action,
                    ]),
                    thread: meta.id,
                    time,
                    fresh: input - cached,
                });
        }
        action = undefined;
    }
    if (!meta) throw new Error();
}

const files = process.argv.slice(2);
if (!files.length) {
    console.error("Usage: usage ROLLOUT.jsonl [ROLLOUT.jsonl ...]");
    process.exitCode = 1;
} else {
    let index = 0;
    try {
        for (const file of files) {
            index++;
            await read(file);
        }
        console.log(
            JSON.stringify({
                all,
                main,
                guardian,
                subagent,
                approvalReviews: approvalReviews(),
            }),
        );
    } catch {
        console.error("Unreadable or invalid rollout at input " + index);
        process.exitCode = 1;
    }
}
