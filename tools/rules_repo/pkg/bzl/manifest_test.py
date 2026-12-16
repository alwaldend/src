"""Check the supported native Repo configuration and lock projection."""

import pathlib
import tempfile
import unittest
from xml.etree import ElementTree

from tools.rules_repo.pkg.bzl import manifest


class _ManifestTest(unittest.TestCase):
    """Cover single-child placement and immutable revision requirements."""

    def test_parent(self) -> None:
        """Reject mutable, ambiguous or nested child selections."""
        with tempfile.TemporaryDirectory() as work:
            directory: pathlib.Path = pathlib.Path(work)
            commit: str = "ab" * 20
            child: str = (
                '<submanifest remote="r" project="p" path="os" '
                f'revision="{commit}" name="os"/>'
            )
            for invalid in (
                child.replace(commit, "main"),
                child.replace('path="os"', 'path="../os"'),
                child + child,
                child + '<project name="unexpected"/>',
            ):
                (directory / "default.xml").write_text(
                    f"<manifest>{invalid}</manifest>", encoding="utf-8"
                )
                with (
                    self.subTest(invalid=invalid),
                    self.assertRaises(ValueError),
                ):
                    manifest._parent(directory)

    def test_generate(self) -> None:
        """Preserve project pins and remove only the synthetic group and selectors."""
        with tempfile.TemporaryDirectory() as work:
            source: pathlib.Path = pathlib.Path(work) / "child.xml"
            lock: pathlib.Path = pathlib.Path(work) / "lock.xml"
            commit: str = "cd" * 20
            source.write_text(
                f"""<manifest path="os">
                  <remote name="r" fetch="https://example.org" revision="main"/>
                  <default revision="main" remote="r"/>
                  <project name="p" revision="{commit}" groups="a,submanifest::path:os,b">
                    <linkfile src="file" dest="link"/>
                  </project>
                  <superproject name="meta" revision="main"/>
                </manifest>""",
                encoding="utf-8",
            )
            manifest._generate(source, commit, lock)
            root: ElementTree.Element = ElementTree.parse(lock).getroot()
            self.assertNotIn("path", root.attrib)
            self.assertEqual(root[2].get("revision"), commit)
            self.assertEqual(root[2].get("groups"), "a,b")
            self.assertEqual(root[2][0].get("dest"), "link")
            self.assertIsNone(root.find("superproject"))
            self.assertIsNone(root[0].get("revision"))
            self.assertIsNone(root[1].get("revision"))


if __name__ == "__main__":
    unittest.main()
