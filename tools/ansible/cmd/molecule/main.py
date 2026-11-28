"""Run Molecule with Ansible commands from the same Bazel dependency lock."""

import os
import pathlib
import tempfile

import molecule.__main__
from python.runfiles import runfiles


def _main() -> None:
    """Expose the packaged Ansible commands and run the Molecule CLI."""
    resolver: runfiles.Runfiles | None = runfiles.Create()
    if resolver is None:
        raise RuntimeError("Bazel runfiles are unavailable")
    os.environ.update(resolver.EnvVars())
    work_directory: str | None = os.environ.get("BUILD_WORKING_DIRECTORY")
    if work_directory:
        os.chdir(work_directory)

    with tempfile.TemporaryDirectory(prefix="molecule-bin-") as bin_directory:
        command: str
        for command in (
            "ansible",
            "ansible-config",
            "ansible-galaxy",
            "ansible-inventory",
            "ansible-playbook",
        ):
            label: str = command.replace("-", "_")
            source: str | None = resolver.Rlocation(
                f"_main/tools/ansible/{label}"
            )
            if source is None or not pathlib.Path(source).is_file():
                raise FileNotFoundError(
                    f"Packaged command {command} is unavailable"
                )
            (pathlib.Path(bin_directory) / command).symlink_to(source)
        os.environ["PATH"] = os.pathsep.join(
            (bin_directory, os.environ.get("PATH", os.defpath))
        )
        molecule.__main__.main(prog_name="molecule")


if __name__ == "__main__":
    _main()
