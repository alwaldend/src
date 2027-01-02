"""Check the accounts rendered directly by platform Git sync."""

import pathlib
import sys
import unittest

import yaml

from infra.flux.sync import render


class _DeployersTest(unittest.TestCase):
    """Check that the shared overlays produce the identities trusted by Talos."""

    def test_deployers(self) -> None:
        """Build the real sync, then add a second overlay in the staged tree."""
        kubectl: str = sys.argv[1]
        tree: pathlib.Path = render.stage(self, sys.argv[2:])
        sync: list[dict] = render.build(kubectl, tree / "infra/flux/sync")
        root: pathlib.Path = tree / "infra/flux/sync/deployers"
        index: pathlib.Path = root / "kustomization.yaml"
        parent: dict = yaml.safe_load(index.read_text())
        targets: list[str] = parent["resources"]
        self.assertIn("harbor", targets)
        objects: list[dict] = render.build(kubectl, root)
        for obj in objects:
            self.assertIn(obj, sync)
        self._check_accounts(targets, objects)

        extra: str = "test-lab"
        overlay: dict = yaml.safe_load(
            (root / "harbor/kustomization.yaml").read_text()
        )
        overlay.update(namespace=extra, namePrefix=f"{extra}-")
        (root / extra).mkdir()
        (root / extra / "kustomization.yaml").write_text(
            yaml.safe_dump(overlay)
        )
        targets.append(extra)
        index.write_text(yaml.safe_dump(parent))
        self._check_accounts(targets, render.build(kubectl, root))

    def _check_accounts(self, targets: list[str], objects: list[dict]) -> None:
        """Require one protected namespace and one unprivileged account per target."""
        self.assertEqual(len(objects), 2 * len(targets))
        namespaces: dict[str, dict] = {
            obj["metadata"]["name"]: obj["metadata"]
            for obj in objects
            if obj["kind"] == "Namespace"
        }
        accounts: dict[str, dict] = {
            obj["metadata"]["namespace"]: obj
            for obj in objects
            if obj["kind"] == "ServiceAccount"
        }
        self.assertCountEqual(namespaces, targets)
        self.assertCountEqual(accounts, targets)
        for name in targets:
            self.assertRegex(name, r"^[a-z0-9]([-a-z0-9]{0,52}[a-z0-9])?$")
            self.assertNotIn(name, ("default", "flux-system"))
            self.assertFalse(name.startswith("kube-"))
            self.assertEqual(
                namespaces[name]["annotations"][
                    "kustomize.toolkit.fluxcd.io/prune"
                ],
                "Disabled",
            )
            self.assertEqual(
                accounts[name]["metadata"]["name"], f"{name}-deployer"
            )
            self.assertIs(
                accounts[name]["automountServiceAccountToken"], False
            )


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
