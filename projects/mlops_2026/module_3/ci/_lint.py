"""Run the Module 3 Python checks with each tool's own file discovery."""

import concurrent.futures
import logging
import subprocess

_LOGGER: logging.Logger = logging.getLogger(__name__)
"""Logger for lint results and tool diagnostics."""


def _check(command: tuple[str, ...]) -> bool:
    """Run one checker and log its result and diagnostics."""
    result: subprocess.CompletedProcess[str] = subprocess.run(
        command,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        check=False,
    )
    passed: bool = result.returncode == 0
    diagnostics: str = result.stdout.rstrip()
    _LOGGER.log(
        logging.INFO if passed else logging.ERROR,
        "%s %s%s",
        command[0],
        "passed" if passed else "failed",
        f"\n{diagnostics}" if diagnostics else "",
    )
    return passed


def run() -> int:
    """Check the current project directory with three concurrent tools."""
    commands: tuple[tuple[str, ...], ...] = (
        ("flake8", "--extend-exclude", ".venv", "."),
        ("black", "--check", "."),
        ("ruff", "check", "--no-cache", "."),
    )
    with concurrent.futures.ThreadPoolExecutor(
        max_workers=len(commands)
    ) as executor:
        results: list[bool] = list(executor.map(_check, commands))
    return int(not all(results))
