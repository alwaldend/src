"""Render the Flux registrations and their local MetalLB inputs offline."""

import json
import pathlib
import shutil
import subprocess
import sys
import tempfile
import unittest

import yaml


class _MetalLBTest(unittest.TestCase):
    """Check the single-node deployment against the DNS and image owners."""

    def test_platform_sync(self) -> None:
        """Follow both Flux paths with Kustomize load restrictions enabled."""
        kubectl, inventory, dns, *manifests = sys.argv[1:]
        tree: pathlib.Path = pathlib.Path(
            self.enterContext(tempfile.TemporaryDirectory())
        )
        # Bazel runfile symlinks would point outside the staged base.
        for manifest in manifests:
            target: pathlib.Path = tree / manifest
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(manifest, target)

        def render(path: str) -> list[dict]:
            """Build from the same directory layout as the Git artifact."""
            output: bytes = subprocess.check_output(
                [kubectl, "kustomize", tree / path], timeout=15
            )
            return list(yaml.safe_load_all(output))

        sync: dict[str, dict] = {
            obj["metadata"]["name"]: obj["spec"]
            for obj in render("infra/flux/sync")
            if obj["apiVersion"] == "kustomize.toolkit.fluxcd.io/v1"
            and obj["kind"] == "Kustomization"
            and obj["metadata"]["namespace"] == "flux-system"
        }
        self.assertIn("metallb", sync)
        install: dict = sync["metallb"]
        config: dict = sync["metallb-config"]
        for stage in (install, config):
            self.assertEqual(
                stage["sourceRef"],
                {"kind": "GitRepository", "name": "flux-system"},
            )
            self.assertNotIn("kubeConfig", stage)
        self.assertTrue(install["wait"])
        self.assertIn({"name": "metallb"}, config["dependsOn"])

        self._check_install(render(install["path"]), pathlib.Path(inventory))
        self._check_pool(render(config["path"]), pathlib.Path(dns))

    def _check_install(
        self, resources: list[dict], inventory: pathlib.Path
    ) -> None:
        """Check the webhook, native workloads and single-node exceptions."""
        objects: dict[tuple[str, str], dict] = {
            (obj["kind"], obj["metadata"]["name"]): obj for obj in resources
        }
        namespace: dict = objects["Namespace", "metallb-system"]
        self.assertEqual(
            namespace["metadata"]["labels"][
                "pod-security.kubernetes.io/enforce"
            ],
            "privileged",
        )
        for crd in ("ipaddresspools", "l2advertisements"):
            self.assertIn(
                ("CustomResourceDefinition", f"{crd}.metallb.io"), objects
            )
        self.assertIn(
            (
                "ValidatingWebhookConfiguration",
                "metallb-webhook-configuration",
            ),
            objects,
        )
        self.assertFalse(
            any(
                obj["kind"] in {"IPAddressPool", "L2Advertisement"}
                for obj in resources
            )
        )
        for obj in resources:
            if obj["kind"] == "Secret":
                self.assertFalse(obj.get("data") or obj.get("stringData"))

        pins: list[dict[str, str]] = json.loads(inventory.read_text())[
            "images"
        ]
        images: dict[str, str] = {
            pathlib.PurePosixPath(pin["repository"]).name: pin["digest"]
            for pin in pins
        }
        for kind, name in (
            ("Deployment", "controller"),
            ("DaemonSet", "speaker"),
        ):
            workload: dict = objects[kind, name]
            self.assertEqual(
                workload["metadata"]["namespace"], "metallb-system"
            )
            pod: dict = workload["spec"]["template"]["spec"]
            self.assertEqual(len(pod["containers"]), 1)
            container: dict = pod["containers"][0]
            self.assertEqual(
                container["image"],
                f"forgejo.alwaldend.com/alwaldend/{name}@{images[name]}",
            )
            self.assertFalse(
                any(
                    env["name"].startswith("METALLB_ML_")
                    for env in container["env"]
                )
            )
            if name == "speaker":
                self.assertTrue(pod["hostNetwork"])
                self.assertIn("--ignore-exclude-lb", container["args"])
                self.assertEqual(
                    [port["name"] for port in container["ports"]],
                    ["metricshttps"],
                )
                self.assertFalse(
                    any(
                        volume["name"].startswith("memberlist")
                        for volume in pod["volumes"]
                    )
                )
                self.assertEqual(
                    {mount["name"] for mount in container["volumeMounts"]},
                    {volume["name"] for volume in pod["volumes"]},
                )

    def _check_pool(self, resources: list[dict], dns: pathlib.Path) -> None:
        """Allow only an explicit request for the reserved ingress IP."""
        self.assertCountEqual(
            [obj["kind"] for obj in resources],
            ["IPAddressPool", "L2Advertisement"],
        )
        pool_objects: dict[str, dict] = {obj["kind"]: obj for obj in resources}
        pool: dict = pool_objects["IPAddressPool"]
        advertisement: dict = pool_objects["L2Advertisement"]
        for obj in (pool, advertisement):
            self.assertEqual(obj["metadata"]["namespace"], "metallb-system")
        address: str = json.loads(dns.read_text())["records"]["ingress"]["A"][
            "address"
        ]
        self.assertEqual(pool["spec"]["addresses"], [f"{address}/32"])
        self.assertFalse(pool["spec"]["autoAssign"])
        self.assertEqual(
            pool["spec"]["serviceAllocation"], {"namespaces": ["traefik"]}
        )
        self.assertEqual(
            advertisement["spec"],
            {"ipAddressPools": [pool["metadata"]["name"]]},
        )


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
