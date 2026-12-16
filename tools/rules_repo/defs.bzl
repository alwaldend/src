"""BUILD targets for Android Repo manifests."""

load("@aspect_bazel_lib//lib:write_source_files.bzl", "write_source_file")

def repo_lock(name, src, out = "repo.lock.xml"):
    """Expose a resolved lock, a runnable .update target and a freshness test.

    Args:
        name: Target providing the resolved XML without modifying the workspace.
        src: Lock label exported by the repo extension.
        out: Checked-in lock path relative to the current package.
    """
    native.filegroup(
        name = name,
        srcs = [src],
    )
    write_source_file(
        name = name + ".update",
        in_file = ":" + name,
        out_file = out,
    )
    native.test_suite(
        name = name + "_test",
        tests = [":" + name + ".update_test"],
    )
