"""Build and locate the Module 3 source archive passed between CI jobs."""

import pathlib
import subprocess

_DIRECTORY: pathlib.Path = pathlib.Path("out/source-archive")
"""Directory published by the GitLab build job and restored for deploy."""


def build() -> int:
    """Build the source distribution and return uv's exit status."""
    return subprocess.run(
        ["uv", "build", "--sdist", "--out-dir", str(_DIRECTORY)], check=False
    ).returncode


def find() -> pathlib.Path:
    """Resolve the single source archive downloaded from the build job."""
    archives: list[pathlib.Path] = list(_DIRECTORY.glob("*.tar.gz"))
    if len(archives) != 1:
        raise RuntimeError(
            f"Expected one archive in {_DIRECTORY}, found {len(archives)}"
        )
    return archives[0].resolve()
