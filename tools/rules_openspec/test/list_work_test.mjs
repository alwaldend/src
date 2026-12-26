import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdirSync, renameSync, symlinkSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const owner = process.env.TEST_TMPDIR;
const cli = fileURLToPath(new URL("../openspec_cli.mjs", import.meta.url));
const changes = path.join(owner, "openspec", "changes");
for (const name of ["draft", "partial", "checked", "archive/old", ".hidden"]) {
    mkdirSync(path.join(changes, name), { recursive: true });
}
symlinkSync("archive/old", path.join(changes, "alias"));
writeFileSync(
    path.join(changes, "partial/tasks.md"),
    "- [x] First\n  * [ ] Second\n",
);
writeFileSync(path.join(changes, "checked/tasks.md"), "- [X] Done\n");
writeFileSync(
    path.join(changes, "checked/acceptance.md"),
    "Awaiting review.\n",
);

function run(...args) {
    return execFileSync(process.execPath, [cli, ...args], {
        cwd: owner,
        encoding: "utf8",
        stdio: "pipe",
    });
}

const listing = JSON.parse(run("list-work", "--json"));
assert.match(run("--help"), /list-work/);
assert.equal(listing.acceptance, "unverified");
assert.match(listing.afterTasksChecked, /confirming acceptance/);
assert.deepEqual(
    listing.changes.map(({ name, remaining, total }) => [
        name,
        remaining,
        total,
    ]),
    [
        ["partial", 1, 2],
        ["draft", 0, 0],
        ["checked", 0, 1],
    ],
);
assert.deepEqual(listing.changes[2].evidence, ["acceptance.md"]);
assert.equal(listing.changes[2].directory, "openspec/changes/checked");
assert.match(run("list-work"), /checked.*all tasks checked/);
const upstream = JSON.parse(run("list", "--json"));
assert.equal(
    upstream.changes.find(({ name }) => name === "checked").status,
    "complete",
);

assert.deepEqual(JSON.parse(run("summary", "--json")), listing);
function summary(name) {
    const report = JSON.parse(run("summary", name, "--json"));
    assert.equal(report.acceptance, "unverified");
    assert.deepEqual(
        report.changes.map((item) => item.name),
        [name],
    );
    return report.changes[0];
}

const draft = summary("draft");
const status = JSON.parse(run("status", "--change", "draft", "--json"));
assert.deepEqual(draft.artifacts, status.artifacts);
assert.equal(draft.next.id, "proposal");
assert.equal(draft.next.outputPath, "proposal.md");
assert.match(draft.next.instruction, /proposal/i);
assert.match(run("summary", "draft"), /instructions proposal --change draft/);
assert.equal("template" in draft.next, false);

for (const name of ["partial", "checked"]) {
    const directory = path.join(changes, name);
    writeFileSync(
        path.join(directory, ".openspec.yaml"),
        "schema: spec-driven\nskip_specs: true\n",
    );
    writeFileSync(path.join(directory, "proposal.md"), "# Proposal\n");
    assert.equal(summary(name).next.id, "design");
    writeFileSync(path.join(directory, "design.md"), "# Design\n");
}

const partial = summary("partial");
assert.equal(partial.remaining, 1);
assert.equal(partial.next.id, "apply");
assert.equal(partial.next.state, "ready");
assert.equal(
    partial.next.instruction,
    JSON.parse(run("instructions", "apply", "--change", "partial", "--json"))
        .instruction,
);
const checked = summary("checked");
assert.deepEqual(checked.evidence, ["acceptance.md"]);
assert.equal(checked.next.state, "all_done");
assert.match(run("summary", "checked"), /confirming acceptance/);
writeFileSync(path.join(changes, "partial/tasks.md"), "# Tasks\n");
assert.equal(summary("partial").next.state, "blocked");

// Directory names for existing changes can contain spaces.
mkdirSync(path.join(changes, "old draft"));
assert.match(run("summary", "old draft"), /--change 'old draft' --json/);
for (const name of [
    "missing",
    ".hidden",
    "archive",
    "archive/old",
    "../changes/draft",
    "alias",
]) {
    assert.throws(() => run("summary", name), /active change/i);
}
// A filesystem error other than a missing changes directory must propagate.
renameSync(changes, path.join(owner, "saved"));
writeFileSync(changes, "Invalid workspace\n");
assert.throws(() => run("list-work"), /ENOTDIR/);
assert.throws(() => run("summary", "draft"), /ENOTDIR/);
// A launcher pointed outside the checkout must not present unrelated work.
process.env.BUILD_WORKSPACE_DIRECTORY = path.join(owner, "saved");
assert.throws(() => run("summary", "draft"), /outside.*workspace/i);
