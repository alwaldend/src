import { execFileSync } from "node:child_process";
import { copyFile, mkdir, mkdtemp, rm } from "node:fs/promises";
import path from "node:path";

const [cli, browser, output, options, ...inputs] = process.argv.slice(2);
const scratch = await mkdtemp(path.resolve(".hyperframes-render-"));
const project = path.join(scratch, "project");
try {
    for (let i = 0; i < inputs.length; i += 2) {
        const source = inputs[i];
        const destination = path.join(project, inputs[i + 1]);
        await mkdir(path.dirname(destination), { recursive: true });
        await copyFile(source, destination);
    }
    execFileSync(
        path.resolve(cli),
        [
            "render",
            project,
            ...JSON.parse(options),
            "--output",
            path.resolve(output),
        ],
        {
            env: {
                ...process.env,
                HOME: scratch,
                TMPDIR: scratch,
                XDG_CACHE_HOME: path.join(scratch, "cache"),
                HYPERFRAMES_BROWSER_PATH: path.resolve(browser),
            },
            stdio: "inherit",
        },
    );
} finally {
    await rm(scratch, { recursive: true, force: true });
}
