"""Lazy, digest-pinned repository bucket downloads."""

def rclone_object_key(path, integrity):
    """Returns the bucket key with a single unpadded Base64URL version directory."""
    version = integrity.removesuffix("=").replace("+", "-").replace("/", "_")
    return "src/" + path + "/" + version + "/" + path.split("/")[-1]

def _valid_integrity(value):
    # A SHA-256 digest encodes to 43 Base64 characters and one padding byte.
    digest = value.removeprefix("sha256-")
    return (
        value.startswith("sha256-") and
        len(digest) == 44 and
        digest.endswith("=") and
        digest[-2] in "AEIMQUYcgkosw048" and
        all([c in "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/" for c in digest[:-1].elems()])
    )

def rclone_fetch(ctx):
    """Materializes one digest-pinned asset in a repository.

    Args:
        ctx: Repository context for a declared bucket file.

    Returns:
        The original filename for the filegroup.
    """
    digest = ctx.attr.integrity
    filename = ctx.attr.path.split("/")[-1]
    output = "file/" + filename

    # Empty URLs restrict the first lookup to Bazel's content-addressed cache.
    if not ctx.download(url = [], output = output, integrity = digest, allow_fail = True).success:
        key = rclone_object_key(ctx.attr.path, digest)
        client = ctx.path(ctx.attr._rclone)
        config = ctx.getenv("REPO_BUCKET_CONFIG", "/etc/repo-bucket.conf")
        ctx.report_progress("Fetching " + key)
        result = ctx.execute(
            [client, "copyto", "--config", config, "--ask-password=false", "--no-traverse", "--", "repo:" + key, "download"],
            timeout = 600,
        )
        if result.return_code:
            fail("rclone failed to fetch {} (exit {}). Check the repo remote in REPO_BUCKET_CONFIG or /etc/repo-bucket.conf".format(key, result.return_code))

        # Let Bazel verify the bytes and populate its cache before exposing them.
        ctx.download(url = "file://" + str(ctx.path("download")), output = output, integrity = digest)
        ctx.delete("download")

    return filename

def _fetch(ctx):
    filename = rclone_fetch(ctx)
    ctx.file("file/BUILD.bazel", """filegroup(
    name = "file",
    srcs = [{}],
    visibility = ["//visibility:public"],
)
""".format(repr(filename)), executable = False)
    return ctx.repo_metadata(reproducible = True)

_file = repository_rule(
    implementation = _fetch,
    attrs = {
        "path": attr.string(mandatory = True),
        "integrity": attr.string(mandatory = True),
        "_rclone": attr.label(default = "@org_rclone_rclone_linux_x86_64//:out/rclone"),
    },
)

def _validate_pin(path, integrity):
    parts = path.split("/")
    if any([p in ["", ".", ".."] for p in parts]) or any([c in path for c in ["\\", "\n", "\r"]]):
        fail("expected a checkout-relative asset path without traversal")
    if parts[-1] in ["BUILD", "BUILD.bazel", "file"]:
        fail("reserved Bazel file target name: " + parts[-1])
    if type(integrity) != "string" or not _valid_integrity(integrity):
        fail("expected a SHA-256 SRI value for " + path)

def rclone_manifest_files(package, content):
    """Expand a JSON integrity map relative to its owning Bazel package.

    Args:
        package: Checkout-relative path of the manifest's Bazel package.
        content: JSON text containing the integrity map.

    Returns:
        Relative paths mapped to pins with checkout-relative paths and SRI values.
    """
    data = json.decode(content)
    if type(data) != "dict" or type(data.get("integrity")) != "dict" or not data["integrity"]:
        fail("expected a nonempty integrity object in the rclone manifest")
    files = {}
    for relative, digest in data["integrity"].items():
        _validate_pin(relative, digest)
        path = package + "/" + relative if package else relative
        files[relative] = struct(path = path, integrity = digest)
    return files

def _index_impl(ctx):
    ctx.file("BUILD.bazel", "")
    ctx.file("files.bzl", "FILES = {\n" + "".join([
        "    %s: Label(%s),\n" % (repr(path), repr("@%s//file" % repo))
        for path, repo in ctx.attr.repos.items()
    ]) + "}\n")
    return ctx.repo_metadata(reproducible = True)

_index = repository_rule(
    implementation = _index_impl,
    attrs = {"repos": attr.string_dict(mandatory = True)},
)

def _rclone(ctx):
    for mod in ctx.modules:
        if (mod.tags.file or mod.tags.manifest) and not mod.is_root:
            fail("only the root module can declare repository bucket assets")
        for pin in mod.tags.file:
            _validate_pin(pin.path, pin.integrity)
            _file(name = pin.name, path = pin.path, integrity = pin.integrity)
        for manifest in mod.tags.manifest:
            files = rclone_manifest_files(manifest.src.package, ctx.read(manifest.src))
            repos = {}
            for i, relative in enumerate(sorted(files.keys())):
                pin = files[relative]
                name = "%s_file_%d" % (manifest.name, i)
                _file(name = name, path = pin.path, integrity = pin.integrity)
                repos[relative] = name
            _index(name = manifest.name, repos = repos)
    return ctx.extension_metadata(reproducible = True)

rclone = module_extension(
    implementation = _rclone,
    tag_classes = {
        "manifest": tag_class(
            doc = "Expose a package-relative JSON integrity map through files.bzl.",
            attrs = {
                "name": attr.string(mandatory = True, doc = "Index repository name."),
                "src": attr.label(mandatory = True, doc = "JSON file containing the integrity map."),
            },
        ),
        "file": tag_class(
            doc = "Expose one repository asset as @name//file.",
            attrs = {
                "name": attr.string(mandatory = True, doc = "Repository name."),
                "path": attr.string(mandatory = True, doc = "Checkout-relative file path printed by the project upload target."),
                "integrity": attr.string(mandatory = True, doc = "SHA-256 in Subresource Integrity format."),
            },
        ),
    },
)
