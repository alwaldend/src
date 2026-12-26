"""Check the identity and permissions rendered by the FluxInstance chart."""

import json
import pathlib
import subprocess
import sys
import unittest

import yaml


def _render(targets: list[str], release: str = "flux-instance") -> str:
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
        ],
        stderr=subprocess.PIPE,
        text=True,
        timeout=15,
    )


class _FluxInstanceTest(unittest.TestCase):
    """Check the operator patch and the local identity for each target."""

    def test_identity(self) -> None:
        """Grant no local roles and retain the namespace on uninstall."""
        docs: list[dict] = list(yaml.safe_load_all(_render(["harbor"])))
        self.assertCountEqual(
            [doc["kind"] for doc in docs],
            [
                "Namespace",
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

        spec: dict = by_kind["FluxInstance"]["spec"]
        self.assertNotIn("sync", spec)
        patch: dict
        (patch,) = spec["kustomize"]["patches"]
        self.assertEqual(
            patch["target"], {"kind": "Deployment", "name": "helm-controller"}
        )
        self.assertEqual(
            yaml.safe_load(patch["patch"]),
            [
                {
                    "op": "add",
                    "path": "/spec/template/spec/containers/0/args/-",
                    "value": "--feature-gates=ObjectLevelWorkloadIdentity=true",
                }
            ],
        )

    def test_no_targets(self) -> None:
        """Remove discovery permissions with the final target."""
        docs: list[dict] = list(yaml.safe_load_all(_render([])))
        self.assertEqual([doc["kind"] for doc in docs], ["FluxInstance"])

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
