"""Dispatch Module 3 GitLab CI jobs."""

import argparse
import collections.abc
import contextlib
import logging
import sys

import ci._lint

_LOGGER: logging.Logger = logging.getLogger(__name__)
"""Logger for job status messages."""


def _run_lint() -> int:
    """Run the Python lint checks and return their combined status."""
    return ci._lint.run()


def _run_test() -> int:
    """Run the Module 3 suite and return pytest's exit status."""
    import pytest

    with contextlib.redirect_stdout(sys.stderr):
        return pytest.main(["tests"])


def _run_train() -> int:
    """Produce the model artifact for the training job."""
    import ci._train

    _LOGGER.info("Training the Module 3 fare model")
    ci._train.run()
    return 0


def _run_deploy() -> int:
    """Report the deployment placeholder and return success."""
    _LOGGER.info("deploy placeholder")
    return 0


def main() -> int:
    """Run the selected job and return its exit status."""
    jobs: dict[str, collections.abc.Callable[[], int]] = {
        "lint": _run_lint,
        "test": _run_test,
        "train": _run_train,
        "deploy": _run_deploy,
    }
    parser: argparse.ArgumentParser = argparse.ArgumentParser(
        description=__doc__
    )
    parser.add_argument(
        "--job_name",
        required=True,
        choices=jobs,
    )
    arguments: argparse.Namespace = parser.parse_args()
    logging.basicConfig(level=logging.INFO, format="%(levelname)s %(message)s")
    return jobs[arguments.job_name]()


if __name__ == "__main__":
    raise SystemExit(main())
