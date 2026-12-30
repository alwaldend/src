"""Check Git sync, identity and permissions rendered by the FluxInstance chart."""

import base64
import json
import pathlib
import shutil
import subprocess
import sys
import tempfile
import unittest

import yaml


def _render(
    targets: list[str],
    release: str = "flux-instance",
    ca: str = "test-server-ca",
) -> str:
    """Render the packaged chart with offline distribution fixtures."""
    return subprocess.check_output(
        [
            sys.argv[1],
            "template",
            release,
            str(pathlib.Path(sys.argv[2]).parent),
            "--namespace=flux-system",
            "--set-string=distribution.version=2.8.5,"
            "distribution.registry=example.org,distribution.variant=upstream",
            "--set-json=deploymentTargets=" + json.dumps(targets),
            "--set-string=forgejoCA=" + ca,
        ],
        stderr=subprocess.PIPE,
        text=True,
        timeout=15,
    )


class _FluxInstanceTest(unittest.TestCase):
    """Check the operator patch and the local identity for each target."""

    def test_git_sync(self) -> None:
        """Bootstrap one operator-owned source with CA-only access to Forgejo."""
        for targets, release in (
            ([], "alternate"),
            (["harbor"], "flux-instance"),
        ):
            with self.subTest(targets=targets):
                docs: list[dict] = list(
                    yaml.safe_load_all(_render(targets, release))
                )
                (instance,) = [
                    doc for doc in docs if doc["kind"] == "FluxInstance"
                ]
                sync = instance["spec"]["sync"]
                self.assertEqual(
                    sync,
                    {
                        "kind": "GitRepository",
                        "url": "https://forgejo.alwaldend.com/alwaldend/src.git",
                        "ref": "refs/heads/master",
                        "path": "./infra/flux/sync",
                        "pullSecret": f"{release}-forgejo-ca",
                    },
                )
                (secret,) = [doc for doc in docs if doc["kind"] == "Secret"]
                self.assertEqual(
                    secret["metadata"]["name"], sync["pullSecret"]
                )
                self.assertEqual(
                    secret["metadata"]["namespace"], "flux-system"
                )
                self.assertEqual(set(secret["data"]), {"ca.crt"})
                self.assertEqual(
                    base64.b64decode(secret["data"]["ca.crt"]),
                    b"test-server-ca",
                )
                self.assertNotIn("stringData", secret)

    def test_sync_root(self) -> None:
        """Build the platform manifests from the actual path selected by Flux."""
        instance = next(
            doc
            for doc in yaml.safe_load_all(_render([]))
            if doc["kind"] == "FluxInstance"
        )
        # Kustomize rejects Bazel runfile symlinks pointing outside the root.
        with tempfile.TemporaryDirectory() as tmp:
            root = shutil.copytree(
                instance["spec"]["sync"]["path"], pathlib.Path(tmp) / "sync"
            )
            subprocess.run(
                [sys.argv[3], "kustomize", root],
                check=True,
                stdout=subprocess.DEVNULL,
                timeout=15,
            )

    def test_missing_ca(self) -> None:
        """Reject an empty Forgejo trust bundle before installing the instance."""
        with self.assertRaises(subprocess.CalledProcessError) as error:
            _render([], ca="")
        self.assertIn("forgejoCA", error.exception.stderr)

    def test_identity(self) -> None:
        """Grant no local roles and retain the namespace on uninstall."""
        docs: list[dict] = list(yaml.safe_load_all(_render(["harbor"])))
        self.assertCountEqual(
            [doc["kind"] for doc in docs],
            [
                "Namespace",
                "Secret",
                "ServiceAccount",
                "FluxInstance",
                "ClusterRoleBinding",
            ],
        )
        by_kind: dict[str, dict] = {doc["kind"]: doc for doc in docs}
        namespace: dict = by_kind["Namespace"]["metadata"]
        self.assertEqual(namespace["name"], "harbor")
        self.assertEqual(
            namespace["annotations"]["helm.sh/resource-policy"], "keep"
        )
        account: dict = by_kind["ServiceAccount"]
        self.assertEqual(account["metadata"]["namespace"], "harbor")
        self.assertEqual(account["metadata"]["name"], "harbor-deployer")
        self.assertIs(account["automountServiceAccountToken"], False)

        discovery: dict = by_kind["ClusterRoleBinding"]
        self.assertEqual(
            discovery["roleRef"],
            {
                "apiGroup": "rbac.authorization.k8s.io",
                "kind": "ClusterRole",
                "name": "system:service-account-issuer-discovery",
            },
        )
        self.assertEqual(
            discovery["subjects"],
            [
                {
                    "apiGroup": "rbac.authorization.k8s.io",
                    "kind": "User",
                    "name": "system:anonymous",
                }
            ],
        )

    def test_controller_arguments(self) -> None:
        """Require local Kustomize inputs and preserve Helm workload identity."""
        expected = {
            "kustomize-controller": "--no-remote-bases=true",
            "helm-controller": "--feature-gates=ObjectLevelWorkloadIdentity=true",
        }
        for targets in ([], ["harbor"]):
            with self.subTest(targets=targets):
                instance = next(
                    doc
                    for doc in yaml.safe_load_all(_render(targets))
                    if doc["kind"] == "FluxInstance"
                )
                patches = instance["spec"]["kustomize"]["patches"]
                self.assertCountEqual(
                    [patch["target"] for patch in patches],
                    [
                        {"kind": "Deployment", "name": name}
                        for name in expected
                    ],
                )
                for patch in patches:
                    (operation,) = yaml.safe_load(patch["patch"])
                    self.assertEqual(operation["op"], "add")
                    self.assertEqual(
                        operation["path"],
                        "/spec/template/spec/containers/0/args/-",
                    )
                    self.assertEqual(
                        operation["value"], expected[patch["target"]["name"]]
                    )

    def test_no_targets(self) -> None:
        """Remove discovery permissions with the final target."""
        docs: list[dict] = list(yaml.safe_load_all(_render([])))
        self.assertCountEqual(
            [doc["kind"] for doc in docs], ["FluxInstance", "Secret"]
        )

    def test_targets(self) -> None:
        """Use the target rather than the release for each OIDC subject."""
        docs: list[dict] = list(
            yaml.safe_load_all(_render(["one", "two"], "alternate"))
        )
        self.assertCountEqual(
            [
                (doc["metadata"]["namespace"], doc["metadata"]["name"])
                for doc in docs
                if doc["kind"] == "ServiceAccount"
            ],
            [("one", "one-deployer"), ("two", "two-deployer")],
        )

    def test_invalid_targets(self) -> None:
        """Reject conflicting, reserved and invalid target namespaces."""
        for targets in (
            ["a", "a"],
            ["kube-system"],
            ["default"],
            ["flux-system"],
            ["bad.name"],
        ):
            with self.subTest(targets=targets):
                with self.assertRaises(subprocess.CalledProcessError):
                    _render(targets)


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
