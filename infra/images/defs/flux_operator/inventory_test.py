"""Verify the Flux Operator mirror against the local Kustomize inputs."""

import json
import pathlib
import shutil
import subprocess
import sys
import tempfile
import unittest

import yaml


class _InventoryTest(unittest.TestCase):
    """Render the operator offline with the same loader used for local builds."""

    def test_operator_image(self) -> None:
        """Check the upstream release tag and the digest used by the overlay."""
        kubectl, inventory, *manifests = sys.argv[1:]
        # Kustomize rejects runfile symlinks that point outside the base.
        tree: pathlib.Path = pathlib.Path(
            self.enterContext(tempfile.TemporaryDirectory())
        )
        for manifest in manifests:
            target: pathlib.Path = tree / manifest
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(manifest, target)

        pins: list[dict[str, str]] = json.loads(
            pathlib.Path(inventory).read_text()
        )["images"]
        (pin,) = pins
        self.assertRegex(pin["digest"], r"^sha256:[0-9a-f]{64}$")
        for directory, expected in (
            (
                "third_party/io_controlplane_flux_operator",
                f"{pin['repository']}:{pin['tag']}",
            ),
            (
                "projects/kustomization/flux-operator",
                f"forgejo.alwaldend.com/alwaldend/flux-operator@{pin['digest']}",
            ),
        ):
            with self.subTest(directory=directory):
                rendered: bytes = subprocess.check_output(
                    [kubectl, "kustomize", tree / directory], timeout=15
                )
                images: list[str] = [
                    container["image"]
                    for obj in yaml.safe_load_all(rendered)
                    if obj["kind"] == "Deployment"
                    and obj["metadata"]["name"] == "flux-operator"
                    for container in obj["spec"]["template"]["spec"][
                        "containers"
                    ]
                ]
                self.assertEqual(images, [expected])


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
