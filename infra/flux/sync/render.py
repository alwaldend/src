"""Stage the Git tree and follow a local Flux installation and its dependent configuration."""

import pathlib
import shutil
import subprocess
import tempfile
import unittest

import yaml


def stage(test: unittest.TestCase, manifests: list[str]) -> pathlib.Path:
    """Copy the local Kustomize inputs into a temporary Git tree."""
    tree: pathlib.Path = pathlib.Path(
        test.enterContext(tempfile.TemporaryDirectory())
    )
    # Bazel runfile symlinks would point outside the staged base.
    for manifest in manifests:
        target: pathlib.Path = tree / manifest
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(manifest, target)
    return tree


def build(kubectl: str, path: pathlib.Path) -> list[dict]:
    """Keep normal load restrictions on the staged manifests."""
    output: bytes = subprocess.check_output(
        [kubectl, "kustomize", path], timeout=15
    )
    return list(yaml.safe_load_all(output))


def local_stages(
    test: unittest.TestCase,
    kubectl: str,
    manifests: list[str],
    prerequisite: str,
    dependent: str,
    *,
    wait_for: str | None = None,
    also_requires: tuple[str, ...] = (),
) -> tuple[list[dict], list[dict]]:
    """Render two ordered Kustomizations from the platform Git source."""
    tree: pathlib.Path = stage(test, manifests)
    sync: dict[str, dict] = {
        obj["metadata"]["name"]: obj["spec"]
        for obj in build(kubectl, tree / "infra/flux/sync")
        if obj["apiVersion"] == "kustomize.toolkit.fluxcd.io/v1"
        and obj["kind"] == "Kustomization"
        and obj["metadata"]["namespace"] == "flux-system"
    }
    for name in (prerequisite, dependent):
        test.assertIn(name, sync)
        test.assertEqual(
            sync[name]["sourceRef"],
            {"kind": "GitRepository", "name": "flux-system"},
        )
        test.assertNotIn("kubeConfig", sync[name])
    test.assertTrue(sync[wait_for or prerequisite]["wait"])
    for requirement in (prerequisite, *also_requires):
        test.assertIn(requirement, sync)
        test.assertIn({"name": requirement}, sync[dependent]["dependsOn"])
    return (
        build(kubectl, tree / sync[prerequisite]["path"]),
        build(kubectl, tree / sync[dependent]["path"]),
    )
