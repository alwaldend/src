"""Match the Harbor mirror inventory to the pinned upstream Helm release."""

import json
import pathlib
import subprocess
import sys
import unittest

import yaml


class _InventoryTest(unittest.TestCase):
    """Check all container references without pulling or pushing images."""

    def test_inventory(self) -> None:
        """Cover every enabled workload including initialization containers."""
        helm, archive, inventory = sys.argv[1:]
        self.assertEqual(pathlib.Path(archive).name, "harbor.tgz")
        rendered: bytes = subprocess.check_output(
            [
                helm,
                "template",
                "harbor",
                archive,
                "--set",
                "trivy.enabled=false",
            ],
            timeout=15,
        )
        expected: set[str] = set()
        for obj in yaml.safe_load_all(rendered):
            if obj["kind"] not in {"Deployment", "StatefulSet", "Job"}:
                continue
            pod = obj["spec"]["template"]["spec"]
            for container in pod.get("initContainers", []) + pod["containers"]:
                expected.add(container["image"].removeprefix("docker.io/"))

        pins: list[dict[str, str]] = json.loads(
            pathlib.Path(inventory).read_text()
        )["images"]
        self.assertCountEqual(
            [f"{pin['repository']}:{pin['tag']}" for pin in pins],
            [f"docker.io/{image}" for image in expected],
        )
        for pin in pins:
            self.assertRegex(pin["digest"], r"^sha256:[0-9a-f]{64}$")


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
