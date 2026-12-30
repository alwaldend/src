"""Verify the cert-manager release and the operator's Vault access offline."""

import json
import pathlib
import sys
import unittest

from infra.flux.sync import render


class _CertManagerTest(unittest.TestCase):
    """Check the rendered workload against the image, DNS and Vault owners."""

    def test_platform_sync(self) -> None:
        """Follow both registrations and inspect the controller and issuer."""
        kubectl, inventory, settings, dns, *manifests = sys.argv[1:]
        install, config = render.local_stages(
            self, kubectl, manifests, "cert-manager", "cert-manager-issuer"
        )
        for obj in install + config:
            self.assertNotIn(
                obj["kind"], {"Secret", "Certificate", "ClusterIssuer"}
            )
        objects: dict[tuple[str, str], dict] = {
            (obj["kind"], obj["metadata"]["name"]): obj for obj in install
        }
        self.assertIn(("Namespace", "cert-manager"), objects)
        for name in (
            "certificates",
            "certificaterequests",
            "issuers",
            "clusterissuers",
            "orders.acme",
            "challenges.acme",
        ):
            self.assertIn(
                ("CustomResourceDefinition", f"{name}.cert-manager.io"),
                objects,
            )
        for kind in ("Role", "RoleBinding"):
            leader: dict = objects[kind, "cert-manager:leaderelection"]
            self.assertEqual(leader["metadata"]["namespace"], "kube-system")
        for kind in (
            "MutatingWebhookConfiguration",
            "ValidatingWebhookConfiguration",
        ):
            self.assertIn((kind, "cert-manager-webhook"), objects)
        pins: list[dict[str, str]] = json.loads(
            pathlib.Path(inventory).read_text()
        )["images"]
        digests: dict[str, str] = {
            pathlib.PurePosixPath(pin["repository"]).name: pin["digest"]
            for pin in pins
        }

        def image(name: str) -> str:
            """Use the same upstream image names as the mirror publisher."""
            return f"forgejo.alwaldend.com/alwaldend/{name}@{digests[name]}"

        for name in (
            "cert-manager",
            "cert-manager-webhook",
            "cert-manager-cainjector",
        ):
            deployment: dict = objects["Deployment", name]
            self.assertEqual(
                deployment["metadata"]["namespace"], "cert-manager"
            )
            containers: list[dict] = deployment["spec"]["template"]["spec"][
                "containers"
            ]
            expected: str = (
                "cert-manager-controller" if name == "cert-manager" else name
            )
            self.assertEqual(
                [container["image"] for container in containers],
                [image(expected)],
            )
        pod: dict = objects["Deployment", "cert-manager"]["spec"]["template"][
            "spec"
        ]
        controller: dict = pod["containers"][0]
        self.assertEqual(
            [
                arg
                for arg in controller["args"]
                if arg.startswith("--acme-http01-solver-image=")
            ],
            [f"--acme-http01-solver-image={image('cert-manager-acmesolver')}"],
        )
        ca: dict = objects["ConfigMap", "alwaldend-server-ca"]
        self.assertEqual(ca["metadata"]["namespace"], "cert-manager")
        self.assertIn("-----BEGIN CERTIFICATE-----", ca["data"]["ca.crt"])
        volume: str = next(
            v["name"]
            for v in pod["volumes"]
            if v.get("configMap", {}).get("name") == ca["metadata"]["name"]
        )
        mount: dict = next(
            m for m in controller["volumeMounts"] if m["name"] == volume
        )
        self.assertTrue(mount["readOnly"])
        self.assertIn(
            {
                "name": "SSL_CERT_DIR",
                "value": f"/etc/ssl/certs:{mount['mountPath']}",
            },
            controller["env"],
        )

        records: dict = json.loads(pathlib.Path(dns).read_text())["records"]
        self._check_issuer(
            config,
            json.loads(pathlib.Path(settings).read_text()),
            f"https://{records['ha1']['A']['name']}.alwaldend.com:6443",
            pod["serviceAccountName"],
        )

    def _check_issuer(
        self, config: list[dict], settings: dict, api: str, controller: str
    ) -> None:
        """Require one scoped token request and only TokenReview for Vault."""
        objects: dict[str, dict] = {obj["kind"]: obj for obj in config}
        self.assertCountEqual(
            [obj["kind"] for obj in config],
            [
                "Issuer",
                "ServiceAccount",
                "Role",
                "RoleBinding",
                "ClusterRole",
                "ClusterRoleBinding",
            ],
        )
        account: str = settings["name"]
        namespace: str = settings["namespace"]
        for kind in ("ServiceAccount", "Issuer", "Role", "RoleBinding"):
            self.assertEqual(objects[kind]["metadata"]["namespace"], namespace)
        self.assertFalse(
            objects["ServiceAccount"]["automountServiceAccountToken"]
        )
        for kind in ("ServiceAccount", "Issuer"):
            self.assertEqual(objects[kind]["metadata"]["name"], account)
        vault: dict = objects["Issuer"]["spec"]["vault"]
        role: str = settings["vaultRole"]
        self.assertEqual(vault["server"], "https://vault.alwaldend.com:8200")
        self.assertEqual(
            vault["path"], f"{settings['vaultPKI']}/issuer/default/sign/{role}"
        )
        self.assertEqual(
            vault["auth"],
            {
                "kubernetes": {
                    "mountPath": f"/v1/auth/{settings['vaultAuth']}",
                    "role": role,
                    "serviceAccountRef": {"name": account, "audiences": [api]},
                }
            },
        )
        self.assertEqual(
            objects["Role"]["rules"],
            [
                {
                    "apiGroups": [""],
                    "resources": ["serviceaccounts/token"],
                    "resourceNames": [account],
                    "verbs": ["create"],
                }
            ],
        )
        self.assertEqual(
            objects["ClusterRole"]["rules"],
            [
                {
                    "apiGroups": ["authentication.k8s.io"],
                    "resources": ["tokenreviews"],
                    "verbs": ["create"],
                }
            ],
        )
        for kind, name, ns in (
            ("Role", controller, "cert-manager"),
            ("ClusterRole", account, namespace),
        ):
            binding: dict = objects[kind + "Binding"]
            self.assertEqual(binding["roleRef"]["kind"], kind)
            self.assertEqual(
                binding["roleRef"]["name"], objects[kind]["metadata"]["name"]
            )
            self.assertEqual(
                binding["subjects"],
                [{"kind": "ServiceAccount", "name": name, "namespace": ns}],
            )


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
