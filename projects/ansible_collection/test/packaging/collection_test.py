"""Verify the collection mappings and Galaxy discovery in Bazel runfiles."""

import json
import os
import pathlib
import subprocess
import sys
import unittest

import yaml


class _CollectionTest(unittest.TestCase):
    """Exercise the same package providers as the playbook binaries."""

    def test_nested_readme(self) -> None:
        """Resolve the README relative to the installed Galaxy metadata."""
        source: pathlib.Path = pathlib.Path("example/nested")
        readme: str = yaml.safe_load((source / "galaxy.yml").read_text())[
            "readme"
        ]
        self.assertTrue((source / readme).is_file(), readme)

    def test_sources(self) -> None:
        """Check that the runtime preserves the source tree and role renames."""
        source: pathlib.Path = pathlib.Path("alwaldend/main")
        runtime: pathlib.Path = (
            pathlib.Path("collections/ansible_collections") / source
        )
        metadata: dict[str, object] = yaml.safe_load(
            (source / "galaxy.yml").read_text()
        )
        self.assertEqual(metadata["namespace"], "alwaldend")
        self.assertEqual(metadata["name"], "main")
        for directory in (source, runtime):
            self.assertFalse((directory / "roles/facts/BUILD.bazel").exists())
        for path in (
            "galaxy.yml",
            str(metadata["readme"]),
            "playbooks/host.yaml",
            "plugins/filter/traefik_config.py",
            "roles/facts/tasks/main.yml",
            "roles/traefik/files/traefik",
        ):
            with self.subTest(path=path):
                self.assertTrue((source / path).is_file(), path)
                self.assertTrue((runtime / path).samefile(source / path))

    def test_discovery(self) -> None:
        """Compare installed names and direct pins with the packaged inputs."""
        root: pathlib.Path = pathlib.Path.cwd() / "collections"
        result: str = subprocess.check_output(
            [sys.argv[1], "collection", "list", "--format", "json"],
            env={
                **os.environ,
                "ANSIBLE_HOME": os.environ["TEST_TMPDIR"],
                "ANSIBLE_COLLECTIONS_PATH": str(root),
                "ANSIBLE_COLLECTIONS_SCAN_SYS_PATH": "false",
            },
            text=True,
            timeout=30,
        )
        installed: dict[str, dict[str, str]] = json.loads(result)[
            str(root / "ansible_collections")
        ]
        output: pathlib.Path = pathlib.Path(
            os.environ["TEST_UNDECLARED_OUTPUTS_DIR"]
        )
        (output / "collections.json").write_text(
            json.dumps(installed, indent=2, sort_keys=True) + "\n"
        )
        lock: dict[str, list[dict[str, str]]] = json.loads(
            pathlib.Path(sys.argv[2]).read_text()
        )
        expected: set[str] = {
            entry["name"].replace("-", ".")
            for entry in lock["remote_collections"]
        }
        self.assertEqual(set(installed), expected | {"alwaldend.main"})
        for name in expected:
            directory: pathlib.Path = (
                root / "ansible_collections" / name.replace(".", "/")
            )
            with self.subTest(collection=name):
                self.assertTrue((directory / "MANIFEST.json").is_file())
                self.assertFalse((directory / "BUILD.bazel").exists())
                self.assertFalse((directory / "REPO.bazel").exists())
        dependencies: dict[str, str] = yaml.safe_load(
            pathlib.Path("alwaldend/main/galaxy.yml").read_text()
        )["dependencies"]
        for name, version in dependencies.items():
            with self.subTest(collection=name):
                self.assertEqual(installed[name]["version"], version)


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
