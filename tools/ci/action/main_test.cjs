const assert = require("node:assert/strict");
const { run } = require("./main.cjs");

// Treat the workspace as an opaque path, including shell metacharacters.
const workspace = "/checkout/repository with spaces; $(ignored)";
for (const status of [0, 7, 36]) {
    let launcher;
    const exitCode = run(workspace, (command, args, options) => {
        assert.deepEqual(options, {
            cwd: workspace,
            stdio: "inherit",
            shell: false,
        });
        if (!launcher) {
            assert.equal(command, "bazel");
            const [runCommand, config, scriptFlag, target] = args;
            assert.deepEqual(
                [runCommand, config, target],
                ["run", "--config=ci", "//tools/ci"],
            );
            assert.match(scriptFlag, /^--script_path=.+\/ci$/);
            launcher = scriptFlag.slice("--script_path=".length);
            return { status: 0 };
        }
        assert.equal(command, launcher);
        assert.deepEqual(args, []);
        return { status };
    });
    assert.equal(exitCode, status);
}
assert.equal(
    run(workspace, () => ({ status: null, signal: "SIGTERM" })),
    1,
);
assert.equal(
    run(workspace, () => ({ error: new Error("missing executable") })),
    1,
);
assert.equal(
    run(undefined, () => assert.fail("must not start Bazel")),
    1,
);

process.env.FORGEJO_ACTIONS = "true";
for (const status of [0, 7]) {
    const output = [];
    const { log, error } = console;
    let exitCode;
    try {
        console.log = console.error = (line) => output.push(line.trim());
        exitCode = run(workspace, (command) => {
            output.push(command === "bazel" ? "Bazel output" : "CI output");
            return { status: command === "bazel" ? status : 0 };
        });
    } finally {
        Object.assign(console, { log, error });
    }
    assert.equal(exitCode, status);
    assert.deepEqual(output, [
        "##[group]Build repository CI command",
        "##[group]Bazel launcher diagnostics",
        "Bazel output",
        "##[endgroup]",
        ...(status
            ? ["Repository CI launcher build exited with status 7"]
            : []),
        "##[endgroup]",
        ...(status ? [] : ["CI output"]),
    ]);
}

// Bazel can lose its new server before connecting. Retry only the build,
// never a launched CI process, and propagate a second failure.
for (const secondStatus of [0, 36]) {
    const commands = [];
    const result = run(workspace, (command) => {
        commands.push(command === "bazel" ? "build" : "launch");
        return { status: commands.length === 1 ? 36 : secondStatus };
    });
    assert.equal(result, secondStatus);
    assert.deepEqual(
        commands,
        secondStatus ? ["build", "build"] : ["build", "build", "launch"],
    );
}
