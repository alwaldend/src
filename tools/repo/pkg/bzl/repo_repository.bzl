"""Fetch an Android Repo manifest as a Bazel external repository."""

def _run(ctx, name, args):
    ctx.report_progress(name)
    result = ctx.execute(
        args,
        working_directory = str(ctx.path("checkout")),
        environment = {
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_NOSYSTEM": "1",
            "GIT_TERMINAL_PROMPT": "0",
            "PYTHONDONTWRITEBYTECODE": "1",
            "REPO_TRACE": "0",
        },
        timeout = ctx.attr.timeout,
    )
    if result.return_code:
        fail("{} failed (exit {}): {}".format(name, result.return_code, result.stderr[-2048:]))
    return result.stdout.strip()

def _overlay_files(ctx, paths):
    """Fetch pinned files relative to verified projects before patching."""
    downloads = {}
    for dest, (project, url, integrity) in ctx.attr.overlays.items():
        if project not in paths or not dest.startswith(project + "/"):
            fail("not a locked project: " + project)
        if not integrity:
            fail("missing integrity for " + dest)
        path = ctx.path("checkout").realpath
        for other in paths:
            if other.startswith(project + "/") and (dest == other or dest.startswith(other + "/")):
                fail("overlay crosses into another project: " + dest)
        for part in dest.split("/"):
            if part in ["", ".", "..", ".git", ".repo"]:
                fail("invalid overlay path: " + dest)
            child = path.get_child(part)

            # A dangling symlink appears in its directory but fails exists.
            if child.exists:
                if child.realpath != child:
                    fail("invalid overlay path: " + dest)
            elif path.is_dir and child in path.readdir():
                fail("invalid overlay path: " + dest)
            path = child
        if path.is_dir:
            fail("overlay destination is a directory: " + dest)
        downloads[dest] = ctx.download(url, path, integrity = integrity, block = False)
    return {dest: download.wait().integrity for dest, download in downloads.items()}

def _repo_repository_impl(ctx):
    if ctx.attr.jobs < 1 or ctx.attr.timeout < 1:
        fail("jobs and timeout must be positive")

    launcher = ctx.path(ctx.attr._repo)
    overlay = ctx.read(ctx.attr.build_file) if ctx.attr.build_file else ""
    lock = ctx.read(ctx.attr.manifest_lock)
    if ctx.attr.generated_lock and lock != ctx.read(ctx.attr.generated_lock):
        fail("stale Repo lock {}: run the repo_lock.update target".format(ctx.attr.manifest_lock))
    ctx.file("manifest.xml", lock, executable = False)
    validate = ["python3", ctx.path(ctx.attr._validator), ctx.path("manifest.xml")]

    # The launcher discovers this packaged client instead of fetching itself.
    ctx.symlink(launcher.dirname, "checkout/.repo/repo")
    uri = _run(ctx, "validate lock", validate)
    init = [
        launcher,
        "init",
        "--standalone-manifest",
        "--manifest-url=" + uri,
        "--groups=all",
        "--platform=none",
        "--no-use-superproject",
    ]
    sync = [launcher, "sync", "--jobs=" + str(ctx.attr.jobs), "--fail-fast"]
    if ctx.attr.shallow:
        init.extend(["--depth=1", "--no-clone-bundle"])
        sync.extend(["--current-branch", "--no-tags", "--no-clone-bundle"])
    _run(ctx, "repo init", init)
    _run(ctx, "repo sync", sync)
    actual = ctx.path("actual.xml")
    _run(ctx, "repo manifest", [launcher, "manifest", "-r", "-o", actual])
    paths = json.decode(_run(ctx, "verify checkout", validate + [actual]))
    for path in paths:
        ctx.delete("checkout/" + path + "/.git")
    ctx.delete("checkout/.repo")
    ctx.delete(actual)

    # Keep the upstream manifest intact. Consumers tracking the entire verified
    # checkout also need patch changes to invalidate their action keys.
    identity = [lock]
    if ctx.attr.overlays:
        identity.append(_overlay_files(ctx, paths))
    for patch in ctx.attr.patches:
        identity.append(ctx.read(patch))
        ctx.patch(patch, strip = 1)
    project = ctx.attr.build_file_project
    if project:
        if not ctx.attr.build_file:
            fail("build_file_project requires build_file")
        if project not in paths:
            fail("{} is not a locked project".format(project))
        build_path = "checkout/" + project + "/BUILD.bazel"
        identity.append([build_path, overlay])
        ctx.delete(build_path)
        ctx.file(build_path, overlay, executable = False)
        overlay = ""
    ctx.file("checkout.lock", json.encode(identity), executable = False)
    ctx.file("BUILD.bazel", overlay + '\nexports_files(["manifest.xml", "checkout.lock"])\n', executable = False)
    return ctx.repo_metadata(reproducible = True)

repo_repository = repository_rule(
    implementation = _repo_repository_impl,
    doc = "Fetch the pinned projects of a standalone Repo lock into checkout/.",
    attrs = {
        "build_file": attr.label(allow_single_file = True, doc = "Optional BUILD file defining targets over checkout/."),
        "build_file_project": attr.string(doc = "Install build_file in this locked project path instead of the repository root."),
        "generated_lock": attr.label(allow_single_file = True, doc = "Expected lock generated from a parent manifest."),
        "jobs": attr.int(default = 8, doc = "Parallel sync jobs."),
        "manifest_lock": attr.label(mandatory = True, allow_single_file = True, doc = "Standalone Repo XML with full project commit IDs."),
        "overlays": attr.string_list_dict(doc = "Checkout paths mapped to locked project path, source URL and integrity."),
        "patches": attr.label_list(allow_files = True, doc = "Ordered -p1 patches relative to the repository root."),
        "shallow": attr.bool(doc = "Request shallow project history for the pinned revisions."),
        "timeout": attr.int(default = 7200, doc = "Time limit in seconds for each Repo command."),
        "_repo": attr.label(default = "@com_googlesource_gerrit_git_repo//:repo"),
        "_validator": attr.label(default = Label(":manifest.py")),
    },
)

def _repo_lock_impl(ctx):
    launcher = ctx.path(ctx.attr._repo)
    validator = ctx.path(ctx.attr._validator)
    ctx.file("parent/default.xml", ctx.read(ctx.attr.manifest), executable = False)
    ctx.symlink(launcher.dirname, "checkout/.repo/repo")
    parent = ctx.path("parent")
    child = json.decode(_run(ctx, "validate parent", ["python3", validator, "--parent", parent]))

    # A standalone URL would also put the child in standalone mode. Give
    # Repo an isolated Git parent so it resolves the child's Git revision.
    git = ["git", "-C", parent]
    _run(ctx, "initialize parent", git + ["init", "-q", "-b", "main"])
    _run(ctx, "stage manifest", git + ["add", "default.xml"])
    _run(ctx, "commit manifest", git + [
        "-c",
        "user.name=Repo",
        "-c",
        "user.email=repo@example.invalid",
        "commit",
        "-qm",
        "Manifest",
    ])
    _run(ctx, "repo init", [
        launcher,
        "init",
        "--manifest-url=" + child["url"],
        "--manifest-branch=main",
        "--manifest-depth=1",
        "--no-clone-bundle",
        "--groups=" + child["groups"],
        "--platform=none",
        "--no-use-superproject",
    ])
    path = child["path"]
    actual = _run(ctx, "verify child", ["git", "-C", ".repo/submanifests/" + path + "/manifests", "rev-parse", "HEAD"])
    if actual != child["revision"]:
        fail("Repo fetched a different child manifest commit")
    _run(ctx, "repo manifest", [launcher, "manifest", "-o", "resolved.xml"])
    _run(ctx, "generate lock", [
        "python3",
        validator,
        "--generate",
        "resolved.xml:" + path,
        child["revision"],
        ctx.path("repo.lock.xml"),
    ])
    ctx.delete("checkout")
    ctx.delete("parent")
    ctx.file("BUILD.bazel", 'exports_files(["repo.lock.xml"])\n', executable = False)
    return ctx.repo_metadata(reproducible = True)

repo_lock_repository = repository_rule(
    implementation = _repo_lock_impl,
    doc = "Export a standalone lock for the single pinned child of a Repo manifest.",
    attrs = {
        "manifest": attr.label(mandatory = True, allow_single_file = True),
        "timeout": attr.int(default = 300),
        "_repo": attr.label(default = "@com_googlesource_gerrit_git_repo//:repo"),
        "_validator": attr.label(default = Label(":manifest.py")),
    },
)
