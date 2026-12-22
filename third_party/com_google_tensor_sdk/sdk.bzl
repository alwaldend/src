"""Verify the Tensor compiler and expose it beside the uv-managed wrapper."""

def _fetch_archive(ctx, url_file):
    # curl reads the secret file directly. Keep the URL out of command lines,
    # progress events, error messages and the Bazel downloader's URL metadata.
    result = ctx.execute([
        "curl",
        "--disable",
        "--silent",
        "--fail",
        "--location",
        "--proto",
        "=https",
        "--proto-redir",
        "=https",
        "--globoff",
        "--max-time",
        "180",
        "--variable",
        "link@" + url_file,
        "--expand-url",
        "{{link:trim}}",
        "--output",
        "compiler.tar.gz",
    ], timeout = 190, quiet = True)
    if result.return_code != 0:
        ctx.delete("compiler.tar.gz")
        fail("Tensor SDK download failed. Check the private URL and curl version (8.3+).")
    return str(ctx.path("compiler.tar.gz"))

def _tensor_compiler(ctx):
    archive = ctx.getenv("GOOGLE_TENSOR_SDK_BETA")
    url_file = ctx.getenv("GOOGLE_TENSOR_ML_SDK_URL_FILE")
    digest = ctx.getenv("GOOGLE_TENSOR_SDK_SHA256")
    if archive or url_file or digest:
        if bool(archive) == bool(url_file) or not digest:
            fail("Set exactly one of GOOGLE_TENSOR_SDK_BETA or GOOGLE_TENSOR_ML_SDK_URL_FILE and supply GOOGLE_TENSOR_SDK_SHA256.")
        if url_file:
            if not url_file.startswith("/"):
                fail("GOOGLE_TENSOR_ML_SDK_URL_FILE must be an absolute path.")
            ctx.watch(url_file)
            archive = _fetch_archive(ctx, url_file)
        else:
            if not archive.startswith("/"):
                fail("GOOGLE_TENSOR_SDK_BETA must be an absolute archive path.")
            ctx.watch(archive)
            if not ctx.path(archive).exists or ctx.path(archive).is_dir:
                fail("GOOGLE_TENSOR_SDK_BETA must name a local archive.")
        ctx.download_and_extract(
            url = "file://" + archive.replace("%", "%25").replace(" ", "%20").replace("#", "%23").replace("?", "%3F"),
            sha256 = digest,
            output = "data",
            stripPrefix = "google_tensor_ml_sdk",
        )
        if url_file:
            ctx.delete(archive)
        compiler = ctx.path("data/liblitert_plugin_compiler.so")
        if not compiler.exists or compiler.is_dir:
            fail("Expected google_tensor_ml_sdk/liblitert_plugin_compiler.so in the Tensor SDK archive.")
    ctx.file("BUILD.bazel", ctx.read(ctx.attr._build_file))

tensor_compiler = repository_rule(
    implementation = _tensor_compiler,
    attrs = {
        "_build_file": attr.label(default = "//third_party/com_google_tensor_sdk:sdk.BUILD.bazel"),
    },
)

def _compiler_runfiles(ctx):
    # The SDK looks for data/ next to its own __init__.py. Resolve the
    # installed package from the wheel instead of guessing its repository name.
    links = {}
    if ctx.files.compiler:
        package = [f.short_path for f in ctx.files.wheel if f.short_path.endswith("/ai_edge_litert_sdk_google_tensor/__init__.py")]
        if len(package) != 1:
            fail("Expected one Google Tensor SDK Python package")
        root = package[0].removeprefix("../").removesuffix("/__init__.py")
        for f in ctx.files.compiler:
            links[root + "/" + f.short_path.removeprefix("../" + f.owner.repo_name + "/")] = f
    return [DefaultInfo(runfiles = ctx.runfiles(root_symlinks = links))]

compiler_runfiles = rule(
    implementation = _compiler_runfiles,
    attrs = {
        "compiler": attr.label(mandatory = True),
        "wheel": attr.label(mandatory = True),
    },
)
