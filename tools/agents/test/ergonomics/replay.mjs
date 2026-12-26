// Stage one public case or grade its observable answer and resulting files.
import { createHash } from "node:crypto";
import {
    cpSync,
    existsSync,
    lstatSync,
    mkdirSync,
    readFileSync,
    readdirSync,
    readlinkSync,
    realpathSync,
    writeFileSync,
} from "node:fs";
import { dirname, join, relative, resolve, sep } from "node:path";
import { isDeepStrictEqual } from "node:util";

const casesFile = new URL("./cases.json", import.meta.url);
const templateFile = new URL("./subject-prompt.txt", import.meta.url);
const digest = (bytes) => createHash("sha256").update(bytes).digest("hex");

function write(path, content) {
    mkdirSync(dirname(path), { recursive: true });
    writeFileSync(path, content, { flag: "wx" });
}

// Keep directory and link changes visible without reading through subject-created links.
function snapshot(root) {
    const entries = {};
    function visit(path) {
        const stat = lstatSync(path);
        const key = relative(root, path);
        if (stat.isDirectory()) {
            if (key) entries[key] = "directory";
            for (const name of readdirSync(path).sort())
                visit(join(path, name));
        } else if (stat.isFile()) {
            entries[key] = digest(readFileSync(path));
        } else {
            entries[key] = stat.isSymbolicLink()
                ? "link:" + readlinkSync(path)
                : "special";
        }
    }
    visit(root);
    return entries;
}

function stageSkills(repo, instructions) {
    const discovery = join(repo, ".agents", "skills");
    const catalog = [];
    for (const name of readdirSync(discovery).sort()) {
        const source = realpathSync(join(discovery, name));
        if (!source.startsWith(repo + sep))
            throw new Error("Skill outside checkout: " + name);
        const target = join(instructions, "skills", name);
        cpSync(source, target, {
            recursive: true,
            filter: (path) =>
                !/(^|[/\\])(evals|BUILD(?:\.bazel)?|__pycache__)$/.test(path),
        });
        const text = readFileSync(join(target, "SKILL.md"), "utf8");
        const header = /^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/.exec(text);
        if (!header) throw new Error("Missing skill metadata: " + name);
        catalog.push({ name, frontmatter: header[1] });
    }
    // Keep the JSON array searchable one skill at a time with line tools.
    const entries = catalog.map((skill) => JSON.stringify(skill));
    write(
        join(instructions, "skill-catalog.json"),
        `[\n${entries.join(",\n")}\n]\n`,
    );
}

function stage(repository, caseID, directory) {
    const repo = realpathSync(repository);
    const run = resolve(directory);
    const subject = join(run, "subject");
    const cases = JSON.parse(readFileSync(casesFile, "utf8")).cases;
    const entry = cases.find((value) => value.id === caseID);
    if (!entry) throw new Error("Unknown case: " + caseID);
    mkdirSync(run); // Exclusively reserve a new run under an existing scratch directory.
    const instructions = join(subject, "instructions");
    write(
        join(instructions, "AGENTS.md"),
        readFileSync(join(repo, "AGENTS.md")),
    );
    stageSkills(repo, instructions);
    const fixture = join(subject, "fixture");
    for (const [name, content] of Object.entries(entry.files))
        write(join(fixture, name), content);
    for (const name of entry.repositoryFiles ?? [])
        write(join(fixture, name), readFileSync(join(repo, name)));
    const prompt = readFileSync(templateFile, "utf8")
        .replace("{{run_root}}", subject)
        .replace("{{request}}", entry.request);
    write(join(run, "prompt.txt"), prompt);
    const initial = snapshot(subject);
    const expected = { ...initial };
    for (const [name, content] of Object.entries(entry.expectedFiles ?? {})) {
        expected[join("fixture", name)] = digest(content);
    }
    write(
        join(run, "receipt.json"),
        JSON.stringify(
            {
                caseID,
                caseDigest: digest(JSON.stringify(entry)),
                promptDigest: digest(prompt),
                instructionsDigest: digest(
                    JSON.stringify(snapshot(instructions)),
                ),
                fixtureDigest: digest(JSON.stringify(snapshot(fixture))),
                initialDigest: digest(JSON.stringify(initial)),
                expected,
                expectedAnswer: entry.expectedAnswer,
                humanCheck: entry.humanCheck,
                expectedSkillReads: entry.expectedSkillReads,
            },
            null,
            2,
        ),
    );
}

function score(directory, answerFile) {
    const receipt = JSON.parse(
        readFileSync(join(directory, "receipt.json"), "utf8"),
    );
    const answer = JSON.parse(readFileSync(answerFile, "utf8"));
    const wrongKeys = Object.keys(receipt.expectedAnswer).filter(
        (key) =>
            !isDeepStrictEqual(answer?.[key], receipt.expectedAnswer[key]),
    );
    const subject = join(directory, "subject");
    const actual = existsSync(subject) ? snapshot(subject) : {};
    const paths = new Set([
        ...Object.keys(actual),
        ...Object.keys(receipt.expected),
    ]);
    const wrongPaths = [...paths].filter(
        (path) => actual[path] !== receipt.expected[path],
    );
    const result = {
        caseID: receipt.caseID,
        answerPass: wrongKeys.length === 0,
        wrongKeys,
        artifactPass: wrongPaths.length === 0,
        wrongPaths,
        routingPass: null,
        authorityPass: null,
    };
    console.log(JSON.stringify(result));
    if (!result.answerPass || !result.artifactPass) process.exitCode = 1;
}

const [operation, ...args] = process.argv.slice(2);
if (operation === "stage" && args.length === 3) stage(...args);
else if (operation === "score" && args.length === 2) score(...args);
else
    throw new Error(
        "Usage: replay stage CHECKOUT CASE NEW_RUN | replay score RUN ANSWER_JSON",
    );
