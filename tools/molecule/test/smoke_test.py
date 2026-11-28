"""Stage and exercise the Ansible-native Molecule QEMU smoke scenario."""

import argparse
import contextlib
import hashlib
import os
import pathlib
import shutil
import signal
import subprocess
import tempfile
import time

from python.runfiles import runfiles


def _runfile(resolver: runfiles.Runfiles, name: str) -> pathlib.Path:
    """Resolve a declared file in the Bazel runfiles tree."""
    location: str | None = resolver.Rlocation(name)
    if location is None:
        raise FileNotFoundError(f"Bazel runfile is missing: {name}")
    return pathlib.Path(location)


def _cancel_at_verification(
    process: subprocess.Popen[bytes], log: pathlib.Path
) -> None:
    """Send SIGINT to the test invocation once the guest reaches verification."""
    deadline: float = time.monotonic() + 420
    while process.poll() is None and time.monotonic() < deadline:
        if "Wait for cancellation" in log.read_text():
            os.killpg(process.pid, signal.SIGINT)
            return
        time.sleep(0.5)
    raise RuntimeError("Molecule did not reach the cancellation checkpoint")


def _exercise(
    resolver: runfiles.Runfiles,
    work: pathlib.Path,
    image: pathlib.Path,
    seed: pathlib.Path,
    log: pathlib.Path,
    mode: str,
) -> None:
    """Supply the test inputs and observe the native Molecule lifecycle."""
    scenario: pathlib.Path = work / "molecule/default"
    scenario.mkdir(parents=True)
    source: str
    for source in (
        "internal/create.yml",
        "internal/destroy.yml",
        "test/smoke/molecule.yml",
        "test/smoke/prepare.yml",
        "test/smoke/converge.yml",
        "test/smoke/verify.yml",
    ):
        path: pathlib.Path = _runfile(
            resolver, f"_main/tools/molecule/{source}"
        )
        shutil.copyfile(path, scenario / path.name)

    home: pathlib.Path = work / "home"
    home.mkdir()
    qemu: str | None = shutil.which("qemu-system-x86_64", path=os.defpath)
    qemu_img: str | None = shutil.which("qemu-img", path=os.defpath)
    if qemu is None or qemu_img is None:
        raise RuntimeError(
            "The smoke test requires the local QEMU system and image executables"
        )
    if shutil.which("ssh", path=os.defpath) is None:
        raise RuntimeError("The smoke test requires OpenSSH client tools")
    cli: pathlib.Path = _runfile(resolver, "_main/tools/ansible/molecule")
    qmp: pathlib.Path = _runfile(resolver, "_main/tools/molecule/qmp")

    key_filename: str | None = os.environ.get("MOLECULE_SSH_PRIVATE_KEY_FILE")
    if not key_filename:
        raise RuntimeError(
            "Set MOLECULE_SSH_PRIVATE_KEY_FILE to a signed test key"
        )
    key: pathlib.Path = pathlib.Path(key_filename).absolute()
    certificate: pathlib.Path = key.with_name(key.name + "-cert.pub")
    if not key.is_file() or not certificate.is_file():
        raise RuntimeError(
            "The test key and its -cert.pub certificate must be readable"
        )
    environment: dict[str, str] = resolver.EnvVars() | {
        "HOME": str(home),
        "PATH": os.defpath,
        "LANG": "C.UTF-8",
        "TMPDIR": str(work),
        "ANSIBLE_HOST_PATTERN_MISMATCH": "error",
        "ANSIBLE_SSH_ARGS": "-F /dev/null -o ControlMaster=no",
        "ANSIBLE_SSH_USETTY": "false",
        "MOLECULE_QEMU_ACCELERATOR": "tcg",
        "MOLECULE_QEMU_IMAGE": str(image),
        "MOLECULE_QEMU_IMG": qemu_img,
        "MOLECULE_QEMU_SEED_ISO": str(seed),
        "MOLECULE_SSH_PRIVATE_KEY_FILE": str(key),
        "MOLECULE_QEMU_SYSTEM": qemu,
        "MOLECULE_QEMU_TOOLS": str(qmp),
        "MOLECULE_QEMU_WORK_DIRECTORY": str(work),
        "MOLECULE_SMOKE_MODE": mode,
    }
    qemu_version: str = subprocess.check_output(
        [qemu, "--version"], env=environment, text=True, timeout=10
    ).splitlines()[0]
    print(f"{qemu_version}, using TCG")
    guest: pathlib.Path = work / "guest"
    try:
        with log.open("wb") as output:
            with subprocess.Popen(
                [cli, "test"],
                cwd=work,
                env=environment,
                stdout=output,
                stderr=subprocess.STDOUT,
                start_new_session=True,
            ) as process:
                try:
                    if mode == "cancellation":
                        _cancel_at_verification(process, log)
                    code: int = process.wait(
                        timeout=35 if mode == "cancellation" else 450
                    )
                finally:
                    if process.poll() is None:
                        with contextlib.suppress(ProcessLookupError):
                            os.killpg(process.pid, signal.SIGKILL)
        native_cleanup: bool = not guest.exists()
        print(
            f"Molecule exit status {code}, native guest cleanup {native_cleanup}"
        )
        if (
            mode == "failure"
            and "Smoke acceptance failure" not in log.read_text()
        ):
            raise RuntimeError(
                "The injected verification failure was not reached"
            )
        if mode == "cancellation" and not native_cleanup:
            with log.open("ab") as output:
                subprocess.run(
                    [cli, "destroy"],
                    cwd=work,
                    env=environment,
                    stdout=output,
                    stderr=subprocess.STDOUT,
                    check=True,
                    timeout=35,
                )
            print("Ran the native destroy action after interruption")
        if (
            (code == 0) != (mode == "success")
            or guest.exists()
            or (work / "inventory.yml").exists()
        ):
            raise RuntimeError(f"Unexpected lifecycle result in {mode} mode")
    finally:
        if guest.is_dir():
            subprocess.run(
                [qmp, "quit"],
                cwd=guest,
                env=environment,
                check=True,
                timeout=20,
            )


def _main() -> None:
    """Run the requested acceptance case and retain the Molecule phase log."""
    parser: argparse.ArgumentParser = argparse.ArgumentParser(
        description=__doc__
    )
    parser.add_argument("image")
    parser.add_argument("seed")
    parser.add_argument(
        "mode",
        choices=("success", "failure", "cancellation"),
    )
    arguments: argparse.Namespace = parser.parse_args()
    resolver: runfiles.Runfiles | None = runfiles.Create()
    if resolver is None:
        raise RuntimeError("Bazel runfiles are unavailable")
    image: pathlib.Path = _runfile(resolver, arguments.image).resolve(
        strict=True
    )
    seed: pathlib.Path = _runfile(resolver, arguments.seed).resolve(
        strict=True
    )
    with image.open("rb") as source:
        print(
            f"Guest image SHA-256 {hashlib.file_digest(source, 'sha256').hexdigest()}"
        )
    log: pathlib.Path = (
        pathlib.Path(os.environ["TEST_UNDECLARED_OUTPUTS_DIR"])
        / "molecule.log"
    )
    with tempfile.TemporaryDirectory(
        prefix="smoke-", dir=os.environ["TEST_TMPDIR"]
    ) as directory:
        try:
            _exercise(
                resolver,
                pathlib.Path(directory),
                image,
                seed,
                log,
                arguments.mode,
            )
        finally:
            if log.exists():
                print(log.read_text())


if __name__ == "__main__":
    _main()
