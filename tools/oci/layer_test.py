"""Verify the archive formats and file attributes produced by oci_layer."""

import os
import pathlib
import tarfile
import typing
import unittest


class LayerTest(unittest.TestCase):
    """Read each output with a decoder that requires the requested format."""

    def test_compression(self) -> None:
        """Check that changing compression preserves packaged content and permissions."""
        expected: bytes = pathlib.Path(os.environ["SOURCE"]).read_bytes()
        for layer, mode in (
            ("DEFAULT_LAYER", "r:zst"),
            ("GZIP_LAYER", "r:gz"),
            ("PLAIN_LAYER", "r:"),
        ):
            with (
                self.subTest(layer=layer),
                tarfile.open(os.environ[layer], mode) as archive,
            ):
                member: tarfile.TarInfo = archive.getmember(
                    "example/README.md"
                )
                self.assertEqual(member.mode, 0o640)
                stream: typing.IO[bytes] | None = archive.extractfile(member)
                if stream is None:
                    self.fail("Expected a regular file")
                with stream:
                    self.assertEqual(stream.read(), expected)


if __name__ == "__main__":
    unittest.main()
