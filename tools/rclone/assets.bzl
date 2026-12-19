"""Package-relative build outputs for pinned repository assets."""

load("@bazel_skylib//rules:copy_file.bzl", "copy_file")

def bucket_files(name, files, visibility = None):
    """Expose individual outputs under their original names and group them.

    Args:
        name: Filegroup target.
        visibility: Visibility of the filegroup.
        files: Package-relative output paths mapped to rclone file labels.
    """
    for path, src in files.items():
        copy_file(
            name = name + "/" + path,
            src = src,
            out = path,
            allow_symlink = False,
        )
    native.filegroup(
        name = name,
        srcs = files.keys(),
        visibility = visibility,
    )
