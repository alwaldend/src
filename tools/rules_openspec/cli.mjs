import { readdir, stat } from "node:fs/promises";
import path from "node:path";
import {
    program,
    runCli,
} from "./node_modules/@fission-ai/openspec/dist/cli/index.js";
import { getTaskProgressDetailForChange } from "./node_modules/@fission-ai/openspec/dist/utils/task-progress.js";

const afterTasksChecked =
    "Review the evidence and any matching pull request for this candidate. Archive after confirming acceptance.";
const evidenceFile =
    /(?:^|-)(?:acceptance|assessment|evidence|review|validation|verification)\.md$/;

async function listWork() {
    const root = process.cwd();
    const directory = "openspec/changes";
    await stat("openspec");
    const entries = await readdir(directory, { withFileTypes: true }).catch(
        (error) => {
            if (error.code === "ENOENT") return [];
            throw error;
        },
    );
    const changes = [];
    const schemas = new Map();
    for (const entry of entries) {
        if (
            !entry.isDirectory() ||
            entry.name === "archive" ||
            entry.name.startsWith(".")
        )
            continue;
        const change = path.join(directory, entry.name);
        const { completed, total, unreadable } =
            await getTaskProgressDetailForChange(
                path.resolve(directory),
                entry.name,
                root,
                schemas,
            );
        if (unreadable.length)
            throw new Error(
                `Cannot read task records: ${unreadable.join(", ")}`,
            );
        const remaining = total - completed;
        const files = await readdir(change, { withFileTypes: true });
        const evidence = files
            .filter((file) => file.isFile() && evidenceFile.test(file.name))
            .map((file) => file.name)
            .sort();
        let taskState = "all tasks checked";
        if (total === 0) taskState = "no tasks recorded";
        else if (remaining > 0) taskState = "tasks remaining";
        changes.push({
            name: entry.name,
            directory: change,
            taskState,
            total,
            completed,
            remaining,
            evidence,
        });
    }
    // Surface unfinished tasks first, then changes with no recorded tasks.
    const order = [
        "tasks remaining",
        "no tasks recorded",
        "all tasks checked",
    ];
    changes.sort(
        (a, b) =>
            order.indexOf(a.taskState) - order.indexOf(b.taskState) ||
            a.name.localeCompare(b.name),
    );
    return { acceptance: "unverified", afterTasksChecked, changes };
}

program
    .command("list-work")
    .description(
        "List owner-local task progress and evidence files for resuming work",
    )
    .option("--json", "Output as JSON")
    .action(async ({ json }) => {
        const report = await listWork();
        if (json) {
            console.log(JSON.stringify(report, null, 2));
        } else {
            console.log(
                `${report.changes.length} active changes. Acceptance unverified.`,
            );
            for (const change of report.changes) {
                const progress = change.remaining
                    ? `${change.remaining} of ${change.total} tasks remaining`
                    : change.taskState;
                console.log(
                    [change.directory, progress, ...change.evidence].join(
                        "  ",
                    ),
                );
            }
            if (
                report.changes.some(
                    (change) => change.taskState === "all tasks checked",
                )
            )
                console.log(afterTasksChecked);
        }
    });

runCli();
