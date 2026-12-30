"""Check the cluster-local HTTPS listener and effective discovery permissions."""

import json
import pathlib
import sys
import unittest

from infra.flux.sync import render


class _TraefikTest(unittest.TestCase):
    """Trace the load balancer through to the digest-pinned controller."""

    def test_platform_sync(self) -> None:
        """Check MetalLB selection, workload routing and isolation together."""
        kubectl, inventory, *manifests = sys.argv[1:]
        config, resources = render.local_stages(
            self,
            kubectl,
            manifests,
            "metallb-config",
            "traefik",
            wait_for="traefik",
        )
        pool: dict = next(
            obj for obj in config if obj["kind"] == "IPAddressPool"
        )
        objects: dict[str, dict] = {obj["kind"]: obj for obj in resources}
        self.assertFalse(
            {
                "Ingress",
                "Certificate",
                "Secret",
                "IngressRoute",
                "CustomResourceDefinition",
            }
            & objects.keys()
        )
        service: dict = objects["Service"]
        namespace: str = objects["Namespace"]["metadata"]["name"]
        self.assertEqual(service["metadata"]["namespace"], namespace)
        self.assertIn(
            namespace, pool["spec"]["serviceAllocation"]["namespaces"]
        )
        self.assertEqual(
            service["metadata"]["annotations"]["metallb.io/address-pool"],
            pool["metadata"]["name"],
        )
        self.assertEqual(service["spec"]["type"], "LoadBalancer")
        self.assertFalse(service["spec"]["allocateLoadBalancerNodePorts"])
        self.assertEqual(
            service["spec"]["ports"],
            [
                {
                    "name": "websecure",
                    "protocol": "TCP",
                    "port": 443,
                    "targetPort": "websecure",
                }
            ],
        )
        deployment: dict = objects["Deployment"]
        self.assertEqual(deployment["metadata"]["namespace"], namespace)
        template: dict = deployment["spec"]["template"]
        self.assertEqual(
            service["spec"]["selector"], template["metadata"]["labels"]
        )
        pod: dict = template["spec"]
        account: dict = objects["ServiceAccount"]["metadata"]
        self.assertEqual(account["name"], pod["serviceAccountName"])
        self.assertEqual(account["namespace"], namespace)
        self.assertFalse(pod.get("hostNetwork"))
        self.assertTrue(pod["securityContext"]["runAsNonRoot"])
        self.assertGreater(pod["securityContext"]["runAsUser"], 0)
        container: dict = pod["containers"][0]
        pin: dict = json.loads(pathlib.Path(inventory).read_text())["images"][
            0
        ]
        self.assertEqual(
            container["image"],
            f"forgejo.alwaldend.com/alwaldend/traefik@{pin['digest']}",
        )
        security: dict = container["securityContext"]
        self.assertFalse(security["allowPrivilegeEscalation"])
        self.assertEqual(security["capabilities"], {"drop": ["ALL"]})
        ports: dict[str, int] = {}
        for port in container["ports"]:
            self.assertNotIn("hostPort", port)
            self.assertGreaterEqual(port["containerPort"], 1024)
            ports[port["name"]] = port["containerPort"]
        args: list[str] = container["args"]
        self.assertIn(
            f"--entrypoints.websecure.address=:{ports['websecure']}", args
        )
        self.assertIn("--entrypoints.websecure.http.tls=true", args)
        self.assertIn(f"--entrypoints.health.address=:{ports['health']}", args)
        self.assertIn("--ping.entrypoint=health", args)
        for probe in ("livenessProbe", "readinessProbe"):
            self.assertEqual(
                container[probe]["httpGet"],
                {"path": "/ping", "port": "health"},
            )
        self.assertIn("--providers.kubernetesingress=true", args)
        ingress_class: dict = objects["IngressClass"]
        self.assertEqual(
            ingress_class["spec"]["controller"],
            "traefik.io/ingress-controller",
        )
        self.assertNotIn(
            "ingressclass.kubernetes.io/is-default-class",
            ingress_class["metadata"].get("annotations", {}),
        )
        self.assertIn(
            f"--providers.kubernetesingress.ingressclass={ingress_class['metadata']['name']}",
            args,
        )
        self.assertIn(
            f"--providers.kubernetesingress.ingressendpoint.publishedservice={namespace}/{service['metadata']['name']}",
            args,
        )
        self.assertIn(
            "--providers.kubernetesingress.namespaces=$(WATCH_NAMESPACES)",
            args,
        )
        watched: str = next(
            item["value"]
            for item in container["env"]
            if item["name"] == "WATCH_NAMESPACES"
        )
        self.assertCountEqual(watched.split(","), [namespace, "flux-system"])
        self._check_access(resources, namespace, pod["serviceAccountName"])

    def _check_access(
        self, resources: list[dict], namespace: str, account: str
    ) -> None:
        """Ensure namespaced permissions cannot be used across the cluster."""
        roles: dict[str, list[dict]] = {
            obj["metadata"]["name"]: obj["rules"]
            for obj in resources
            if obj["kind"] == "ClusterRole"
        }
        bindings: list[dict] = [
            obj for obj in resources if obj["kind"].endswith("RoleBinding")
        ]
        self.assertCountEqual(
            [b["metadata"].get("namespace") for b in bindings],
            [None, namespace, "flux-system"],
        )
        for binding in bindings:
            self.assertEqual(
                binding["subjects"],
                [
                    {
                        "kind": "ServiceAccount",
                        "name": account,
                        "namespace": namespace,
                    }
                ],
            )
            self.assertEqual(binding["roleRef"]["kind"], "ClusterRole")
            rules: list[dict] = roles[binding["roleRef"]["name"]]
            allowed: dict[str, set[str]] = {
                resource: set(rule["verbs"])
                for rule in rules
                for resource in rule["resources"]
            }
            if binding["kind"] == "ClusterRoleBinding":
                self.assertEqual(set(allowed), {"nodes", "ingressclasses"})
            else:
                self.assertEqual(allowed.pop("ingresses/status"), {"update"})
                self.assertEqual(
                    set(allowed),
                    {"services", "secrets", "endpointslices", "ingresses"},
                )
            for verbs in allowed.values():
                self.assertEqual(verbs, {"get", "list", "watch"})


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
