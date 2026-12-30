"""Exercise the FluxInstance patches against the Operator's namespace."""

import pathlib
import subprocess
import sys
import tempfile
import unittest

import yaml


class _NamespaceTest(unittest.TestCase):
    """Keep the bootstrap namespace out of the Operator's apply set."""

    def test_namespace_ownership(self) -> None:
        """Only the bootstrap namespace should disappear from the inner build."""
        kubectl, manifest = sys.argv[1:]
        instance: dict = yaml.safe_load(pathlib.Path(manifest).read_text())
        tree: pathlib.Path = pathlib.Path(
            self.enterContext(tempfile.TemporaryDirectory())
        )
        namespaces: list[dict] = [
            {
                "apiVersion": "v1",
                "kind": "Namespace",
                "metadata": {"name": name},
            }
            for name in ("flux-system", "other")
        ]
        (tree / "namespaces.yaml").write_text(yaml.safe_dump_all(namespaces))
        (tree / "kustomization.yaml").write_text(
            yaml.safe_dump(
                {
                    "resources": ["namespaces.yaml"],
                    "patches": instance["spec"]["kustomize"]["patches"],
                }
            )
        )
        output: bytes = subprocess.check_output(
            [kubectl, "kustomize", tree], timeout=15
        )
        self.assertEqual(list(yaml.safe_load_all(output)), namespaces[1:])


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
