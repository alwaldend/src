"""BUILD targets for Android Repo manifests."""

load("@aspect_bazel_lib//lib:write_source_files.bzl", "write_source_file")

def repo_lock(name, src, out = "repo.lock.xml", tags = []):
    """Expose a resolved lock, a runnable .update target and a freshness test.

    Args:
        name: Target providing the resolved XML without modifying the workspace.
        src: Lock label exported by the repo extension.
        out: Checked-in lock path relative to the current package.
        tags: Bazel tags for the lock, updater and freshness checks.
    """
    native.filegroup(
        name = name,
        srcs = [src],
        tags = tags,
    )
    write_source_file(
        name = name + ".update",
        in_file = ":" + name,
        out_file = out,
        tags = tags,
    )
    native.test_suite(
        name = name + "_test",
        tags = tags,
        tests = [":" + name + ".update_test"],
    )
