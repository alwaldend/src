import { readdir, realpath, stat } from "node:fs/promises";
import path from "node:path";
import {
    program,
    runCli,
} from "./node_modules/@fission-ai/openspec/dist/cli/index.js";
import { generateApplyInstructions } from "./node_modules/@fission-ai/openspec/dist/commands/workflow/instructions.js";
import { getAvailableChanges } from "./node_modules/@fission-ai/openspec/dist/commands/workflow/shared.js";
import {
    formatChangeStatus,
    loadChangeContext,
} from "./node_modules/@fission-ai/openspec/dist/core/artifact-graph/index.js";
import { getTaskProgressDetailForChange } from "./node_modules/@fission-ai/openspec/dist/utils/task-progress.js";

const afterTasksChecked =
    "Review the evidence and any matching pull request for this candidate. Archive after confirming acceptance.";
const evidenceFile =
    /(?:^|-)(?:acceptance|assessment|evidence|review|validation|verification)\.md$/;

async function listWork(name) {
    const root = process.cwd();
    const directory = "openspec/changes";
    await stat("openspec");
    const entries = await getAvailableChanges(root);
    const changes = [];
    const schemas = new Map();
    for (const entry of entries) {
        if (name !== undefined && entry !== name) continue;
        const change = path.join(directory, entry);
        const { completed, total, unreadable } =
            await getTaskProgressDetailForChange(
                path.resolve(directory),
                entry,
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
            name: entry,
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

async function nextAction(context, artifacts) {
    const ready = artifacts.find((item) => item.status === "ready");
    if (ready) {
        const { instruction, description } = context.graph.getArtifact(
            ready.id,
        );
        const lead = (instruction?.trim() || description).split("\n\n")[0];
        return {
            id: ready.id,
            outputPath: ready.outputPath,
            instruction: lead.length > 320 ? lead.slice(0, 317) + "..." : lead,
        };
    }
    const { state, instruction } = await generateApplyInstructions(
        context.projectRoot,
        context.changeName,
        context.schemaName,
    );
    return {
        id: "apply",
        state,
        instruction: state === "all_done" ? afterTasksChecked : instruction,
    };
}

function shellWord(value) {
    return /^[a-z0-9-]+$/i.test(value)
        ? value
        : `'${value.replaceAll("'", "'\\''")}'`;
}

async function showWork(name, { json }) {
    const report = await listWork(name);
    if (name !== undefined) {
        const [change] = report.changes;
        if (!change) program.error(`No active change named "${name}".`);
        const context = loadChangeContext(process.cwd(), name);
        const { schemaName, artifacts } = formatChangeStatus(context);
        change.schemaName = schemaName;
        change.artifacts = artifacts;
        change.next = await nextAction(context, artifacts);
        change.next.command = `instructions ${shellWord(change.next.id)} --change ${shellWord(name)} --json`;
    }
    if (json) {
        console.log(JSON.stringify(report, null, 2));
        return;
    }
    const prefix =
        name === undefined ? `${report.changes.length} active changes. ` : "";
    console.log(`${prefix}Acceptance unverified.`);
    for (const change of report.changes) {
        const progress = change.remaining
            ? `${change.remaining} of ${change.total} tasks remaining`
            : change.taskState;
        console.log(
            [change.directory, progress, ...change.evidence].join("  "),
        );
        if (change.next) {
            const { next, artifacts, schemaName } = change;
            const states = artifacts.map(
                ({ id, status }) => `${id}=${status}`,
            );
            console.log([schemaName, ...states].join("  "));
            console.log(
                next.id,
                next.outputPath ?? next.state,
                next.instruction,
            );
            console.log("For details, run the launcher with", next.command);
        }
    }
    if (
        name === undefined &&
        report.changes.some(
            (change) => change.taskState === "all tasks checked",
        )
    )
        console.log(afterTasksChecked);
}

program
    .command("list-work")
    .description(
        "List owner-local task progress and evidence files for resuming work",
    )
    .option("--json", "Output as JSON")
    .action((options) => showWork(undefined, options));

program
    .command("summary [change]")
    .description(
        "List active work or show one change's status and next action",
    )
    .option("--json", "Output as JSON")
    .action(async (name, options) => {
        const workspace = process.env.BUILD_WORKSPACE_DIRECTORY;
        if (workspace) {
            const owner = path.relative(
                await realpath(workspace),
                process.cwd(),
            );
            if (path.isAbsolute(owner) || owner.split(path.sep)[0] === "..")
                program.error(
                    "Selected owner is outside the Bazel workspace.",
                );
        }
        await showWork(name, options);
    });

runCli();
