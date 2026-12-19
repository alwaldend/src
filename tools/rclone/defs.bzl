"""Single-file transfers using the repository's pinned rclone."""

load("@bazel_skylib//lib:shell.bzl", "shell")
load("//projects/al:defs.bzl", "al_binary_run")

_LETTERS = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
_DIGITS = "0123456789"

def rclone_file_error(remote, path):
    """Checks a single-file transfer declaration.

    Args:
        remote: Configured rclone remote name.
        path: Path relative to that remote.

    Returns:
        An error message or None for a valid declaration.
    """
    if not remote or remote[0] not in _LETTERS or not all([c in _LETTERS + _DIGITS + "_-." for c in remote.elems()]):
        return "expected a named rclone remote without a colon or connection parameters"
    if any([part in ["", ".", ".."] for part in path.split("/")]) or any([c in path for c in ["\n", "\r", "\\"]]):
        return "expected a nonempty relative file path without traversal"
    return None

def rclone_copy_args(remote, path):
    """Returns the literal arguments for uploading the runfiles input."""
    return ["copyto", "--no-traverse", "--ask-password=false", "--copy-links", "--", "rclone_input", remote + ":" + path]

def _client_impl(ctx):
    if ctx.file.src.is_directory:
        fail("rclone uploads require one regular file", attr = "src")
    executable = ctx.actions.declare_file(ctx.label.name)
    ctx.actions.symlink(output = executable, target_file = ctx.executable._rclone, is_executable = True)
    return [DefaultInfo(
        executable = executable,
        runfiles = ctx.runfiles(symlinks = {"rclone_input": ctx.file.src}).merge(ctx.attr._rclone[DefaultInfo].default_runfiles),
    )]

_client = rule(
    implementation = _client_impl,
    executable = True,
    attrs = {
        "src": attr.label(mandatory = True, allow_single_file = True),
        "_rclone": attr.label(default = Label("//third_party/org_rclone_rclone:rclone"), executable = True, cfg = "target"),
    },
)

def rclone_upload(
        name,
        src,
        path,
        configs,
        remote = "remote",
        plugin_labels = {"storage": "publish"},
        **kwargs):
    """Publishes a single file with an AL-injected rclone remote.

    Args:
        name: Target to publish with bazel run.
        src: A single file label.
        path: Destination including the bucket and filename for S3.
        configs: Project AL configurations supplying its AppRole, remote and credentials.
        remote: Remote name in the injected configuration.
        plugin_labels: Selectors for the AL injectors.
        **kwargs: Common executable rule attributes.
    """
    if not configs:
        fail("rclone_upload requires a nonempty list of project AL configs", attr = "configs")
    error = rclone_file_error(remote, path)
    if error:
        fail(error)
    client = name + ".rclone"
    _client(
        name = client,
        src = src,
        visibility = ["//visibility:private"],
        **{k: kwargs[k] for k in ["testonly", "tags", "target_compatible_with"] if k in kwargs}
    )
    al_binary_run(
        name = name,
        configs = configs,
        plugin_labels = plugin_labels,
        data = [":" + client],
        args = ["$(rootpath :{})".format(client)] + [
            shell.quote(arg.replace("$", "$$"))
            for arg in rclone_copy_args(remote, path)
        ],
        **kwargs
    )

def repo_bucket_path(package, path):
    """Builds the destination for a package-relative file.

    Args:
        package: Declaring Bazel package, empty for the workspace root.
        path: Relative file path within that package.

    Returns:
        The bucket name and the mirrored object key, separated by a slash.
    """
    parts = ["com-alwaldend-src-infra-repo-bucket", "src"]
    if package:
        parts.append(package)
    return "/".join(parts + [path])

def repo_bucket_upload(name, src, path, configs, **kwargs):
    """Publishes under src/<declaring package>/ in the repository bucket.

    Args:
        name: Target to publish with bazel run.
        src: A single file label.
        path: File path relative to the declaring package.
        configs: The project's AL configurations for authenticated uploads.
        **kwargs: Additional rclone_upload attributes.
    """
    rclone_upload(
        name = name,
        src = src,
        path = repo_bucket_path(native.package_name(), path),
        configs = configs,
        **kwargs
    )
