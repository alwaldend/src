"""Write a deterministic ISO with named files in its root directory."""

import argparse
import re
from unittest import mock

import pycdlib


def _main() -> None:
    """Build the requested volume from input name and path pairs."""
    parser: argparse.ArgumentParser = argparse.ArgumentParser(
        description=__doc__
    )
    parser.add_argument("output")
    parser.add_argument("volume_id")
    parser.add_argument("files", nargs="+")
    arguments: argparse.Namespace = parser.parse_args()
    if len(arguments.files) % 2:
        parser.error("Provide name and input path pairs")

    image: pycdlib.PyCdlib = pycdlib.PyCdlib()
    # PyCdlib uses the clock for directory records and volume descriptors.
    with mock.patch("time.time", return_value=946684800.0):
        image.new(
            interchange_level=3,
            joliet=3,
            rock_ridge="1.09",
            vol_ident=arguments.volume_id,
        )
        try:
            index: int
            for index in range(0, len(arguments.files), 2):
                name: str = arguments.files[index]
                source: str = arguments.files[index + 1]
                if (
                    name in (".", "..")
                    or re.fullmatch(r"[A-Za-z0-9_.-]+", name) is None
                ):
                    parser.error(f"Invalid ISO root filename: {name!r}")
                image.add_file(
                    source,
                    iso_path=f"/FILE{index // 2:08d}.;1",
                    rr_name=name,
                    joliet_path=f"/{name}",
                    file_mode=0o100644,
                )
            image.write(arguments.output)
        finally:
            image.close()


if __name__ == "__main__":
    _main()
