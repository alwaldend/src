"""Single-file transfers using the repository's pinned rclone."""

load("@bazel_skylib//lib:shell.bzl", "shell")
load("//infra:al_config.bzl", "infra_rclone_config", "infra_yc_bucket_auth")
load("//projects/al:defs.bzl", "al_binary_run", "al_vault_auth")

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

def rclone_copy_args(remote, path, content_addressed = False, local = False):
    """Constructs the arguments for uploading the runfiles input.

    Args:
        local: Accept the source file at run time.
        remote: Name of the injected rclone remote.
        path: Destination path or directory for digest-qualified uploads.
        content_addressed: Require conditional creation without read access.

    Returns:
        The copyto argument list with the source and destination last.
    """
    args = ["copyto", "--no-traverse", "--ask-password=false", "--copy-links"]
    if content_addressed:
        args.extend(["--no-check-dest", "--s3-no-head", "--s3-no-check-bucket", "--header-upload=If-None-Match: *"])
    return args + ["--", "--local" if local else "rclone_input", remote + ":" + path]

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
        content_addressed = False,
        **kwargs):
    """Publishes a single file with an AL-injected rclone remote.

    Args:
        name: Target to publish with bazel run.
        src: A single file label or None for a local repository upload.
        path: Destination including the bucket and filename for S3.
        configs: Project AL configurations supplying its AppRole, remote and credentials.
        remote: Remote name in the injected configuration.
        content_addressed: Create a new S3 object without destination probes or replacement.
        plugin_labels: Selectors for the AL injectors.
        **kwargs: Common executable rule attributes.
    """
    if not configs:
        fail("rclone_upload requires a nonempty list of project AL configs", attr = "configs")
    error = rclone_file_error(remote, path)
    if error:
        fail(error)
    if src == None:
        if not content_addressed:
            fail("local uploads require a digest-qualified destination")
        client = Label("//third_party/org_rclone_rclone:rclone")
    else:
        client = ":" + name + ".rclone"
        _client(
            name = name + ".rclone",
            src = src,
            visibility = ["//visibility:private"],
            **{k: kwargs[k] for k in ["testonly", "tags", "target_compatible_with"] if k in kwargs}
        )
    uploader = Label("//tools/rclone:upload.sh")
    al_binary_run(
        name = name,
        configs = configs,
        plugin_labels = plugin_labels,
        data = [client] + ([uploader] if content_addressed else []),
        args = (["$(rootpath {})".format(uploader)] if content_addressed else []) + ["$(rootpath {})".format(client)] + [
            shell.quote(arg.replace("$", "$$"))
            for arg in rclone_copy_args(remote, path, content_addressed, local = src == None)
        ],
        **kwargs
    )

def repo_bucket_path(package, path):
    """Builds the upload directory for a package-relative file.

    Args:
        package: Declaring Bazel package, empty for the workspace root.
        path: Relative file path or None for the package prefix.

    Returns:
        The bucket name and mirrored directory, including the source filename.
    """
    parts = ["com-alwaldend-src-infra-repo-bucket", "src"]
    if package:
        parts.append(package)
    if path != None:
        parts.append(path)
    return "/".join(parts)

def repo_bucket_upload(name, src = None, path = None, configs = None, **kwargs):
    """Publishes under src/<declaring package>/ in the repository bucket.

    Args:
        name: Target to publish with bazel run.
        src: A single file label or None to accept a local file at runtime.
        path: Logical file path relative to the declaring package. The uploader appends the SRI directory and basename.
        configs: The project's AL configurations for authenticated uploads.
        **kwargs: Additional rclone_upload attributes.
    """
    if (src == None) != (path == None):
        fail("provide both src and path for a fixed upload or neither for a local file")
    rclone_upload(
        name = name,
        src = src,
        path = repo_bucket_path(native.package_name(), path),
        content_addressed = True,
        configs = configs,
        **kwargs
    )

def repo_bucket(name, approle):
    """Declare a local file upload command for one repository writer.

    Args:
        name: Target to run with a local filename and optional --path.
        approle: Project-specific src_repo_writer_<name> Vault AppRole.
    """
    prefix = "src_repo_writer_"
    writer = approle.removeprefix(prefix)
    if writer == approle or not writer or not all([c in "abcdefghijklmnopqrstuvwxyz0123456789_" for c in writer.elems()]):
        fail("expected a project AppRole named src_repo_writer_<name>")
    labels = {"storage": "publish"}
    al_vault_auth(
        name = name + "_auth",
        approle = approle,
        extends = Label("//tools/al:auth"),
    )
    infra_yc_bucket_auth(
        name = name + "_credentials",
        labels = labels,
        path = "alwaldend.com/vault1/approles/src_infra_repo_bucket/writers/" + writer,
    )
    infra_rclone_config(
        name = name + "_remote",
        labels = labels,
    )
    repo_bucket_upload(
        name = name,
        configs = [
            ":" + name + "_auth",
            ":" + name + "_credentials",
            ":" + name + "_remote",
            Label("//tools/al:config"),
        ],
        plugin_labels = labels,
    )
