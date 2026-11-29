"""Deploy the Module 3 build artifact and model through Ansible."""

import base64
import json
import logging
import os
import pathlib
import platform
import shlex
import subprocess
import tempfile

from ci import _archive, _storage

_LOGGER: logging.Logger = logging.getLogger(__name__)
"""Logger for deployment and recovery status."""


def _inventory(directory: pathlib.Path) -> pathlib.Path:
    """Write one SSH target, its private key, and its pinned host key."""
    host: str = os.environ["MODULE_3_DEPLOY_HOST"]
    private_key: pathlib.Path = directory / "deploy_key"
    private_key.touch(mode=0o600)
    private_key.write_bytes(
        base64.b64decode(os.environ["MODULE_3_DEPLOY_SSH_KEY"], validate=True)
    )
    known_hosts: pathlib.Path = directory / "known_hosts"
    host_key: str = os.environ["MODULE_3_DEPLOY_HOST_KEY"]
    known_hosts.write_text(f"{host} {host_key}\n", encoding="utf-8")
    ssh_args: str = (
        "-o StrictHostKeyChecking=yes -o IdentitiesOnly=yes "
        "-o GlobalKnownHostsFile=/dev/null "
        f"-o UserKnownHostsFile={shlex.quote(str(known_hosts))}"
    )
    inventory: pathlib.Path = directory / "inventory.json"
    inventory.write_text(
        json.dumps(
            {
                "module_3": {
                    "hosts": {
                        host: {
                            "ansible_user": os.environ["MODULE_3_DEPLOY_USER"],
                            "ansible_ssh_private_key_file": str(private_key),
                            "ansible_ssh_common_args": ssh_args,
                        }
                    }
                }
            }
        ),
        encoding="utf-8",
    )
    return inventory


def run() -> int:
    """Deploy the build artifact using Ansible and temporary credentials."""
    archive: pathlib.Path = _archive.find()
    log: pathlib.Path = pathlib.Path("out/ansible.log").resolve()
    log.parent.mkdir(parents=True, exist_ok=True)
    uv_version: str = subprocess.check_output(
        ["uv", "--version"], text=True
    ).split()[1]
    with tempfile.TemporaryDirectory() as directory:
        inventory: pathlib.Path = _inventory(pathlib.Path(directory))
        previous: pathlib.Path = pathlib.Path(directory) / "previous_release"
        model_url: str = _storage.client().generate_presigned_url(
            ClientMethod="get_object",
            Params={
                "Bucket": os.environ["AWS_S3_BUCKET"],
                "Key": _storage.model_key(),
            },
            ExpiresIn=3600,
        )
        environment: dict[str, str] = {
            key: value
            for key, value in os.environ.items()
            if not key.startswith("AWS_") and key != "MODULE_3_DEPLOY_SSH_KEY"
        }
        environment.update(
            ANSIBLE_HOST_KEY_CHECKING="true",
            ANSIBLE_LOG_PATH=str(log),
            MODULE_3_ARCH=platform.machine(),
            MODULE_3_MODEL_URL=model_url,
            MODULE_3_PYTHON=platform.python_version(),
            MODULE_3_PREVIOUS_RELEASE_FILE=str(previous),
            MODULE_3_RESTORE_RELEASE="",
            MODULE_3_SOURCE_ARCHIVE=str(archive),
            MODULE_3_UV_VERSION=uv_version,
        )
        command: list[str] = [
            "ansible-playbook",
            "--inventory",
            str(inventory),
            "playbook_deploy.yaml",
        ]
        status: int = subprocess.run(
            command, env=environment, check=False
        ).returncode
        if status and previous.is_file():
            _LOGGER.info("Checking whether to restore the previous release")
            environment["MODULE_3_RESTORE_RELEASE"] = previous.read_text(
                encoding="utf-8"
            )
            rollback: int = subprocess.run(
                [*command, "--tags", "rollback"], env=environment, check=False
            ).returncode
            if rollback:
                _LOGGER.error("Rollback failed with status %d", rollback)
        return status
