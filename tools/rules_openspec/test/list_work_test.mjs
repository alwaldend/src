import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const owner = process.env.TEST_TMPDIR;
const cli = fileURLToPath(new URL("../openspec_cli.mjs", import.meta.url));
const changes = path.join(owner, "openspec", "changes");
for (const name of ["draft", "partial", "checked", "archive/old"]) {
    mkdirSync(path.join(changes, name), { recursive: true });
}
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
