"""Exercise the platform sync from the pinned release to the web configuration."""

import json
import pathlib
import sys
import unittest

import yaml

from infra.flux.sync import render


class _ExternalSecretsTest(unittest.TestCase):
    """Check webhook wiring, Vault identity and the Secret exposed to Flux."""

    def test_operator(self) -> None:
        """Render the installation and the separate credential reconciliation."""
        kubectl, inventory, issuer, dns, *manifests = sys.argv[1:]
        installation, credentials = render.local_stages(
            self, kubectl, manifests, "external-secrets", "operator-oidc"
        )
        pin: dict = json.loads(pathlib.Path(inventory).read_text())["images"][
            0
        ]
        roles: dict = json.loads(pathlib.Path(issuer).read_text())
        records: dict = json.loads(pathlib.Path(dns).read_text())["records"]
        objects: dict = {o["kind"]: o for o in credentials}
        namespace: str = roles["namespace"]
        account: str = objects["ServiceAccount"]["metadata"]["name"]
        for obj in credentials:
            if not obj["kind"].startswith("Cluster"):
                self.assertEqual(obj["metadata"]["namespace"], namespace)
        self.assertNotIn("Secret", objects)
        self.assertNotEqual(account, roles["name"])
        self.assertFalse(
            objects["ServiceAccount"]["automountServiceAccountToken"]
        )
        generator: dict = objects["VaultDynamicSecret"]
        spec: dict = generator["spec"]
        self.assertEqual(spec["method"], "GET")
        self.assertEqual(
            spec["path"], "identity/oidc/client/src_infra_flux_provider"
        )
        provider: dict = spec["provider"]
        self.assertEqual(
            provider["caProvider"],
            {
                "type": "ConfigMap",
                "name": "alwaldend-server-ca",
                "key": "ca.crt",
            },
        )
        auth: dict = provider["auth"]["kubernetes"]
        self.assertEqual(set(provider["auth"]), {"kubernetes"})
        self.assertEqual(auth["mountPath"], roles["vaultAuth"])
        self.assertEqual(auth["role"], account)
        api: str = records["ha1"]["A"]["name"]
        self.assertEqual(auth["serviceAccountRef"]["name"], account)
        self.assertCountEqual(
            auth["serviceAccountRef"]["audiences"],
            [
                f"vault://{namespace}/{account}",
                f"https://{api}.alwaldend.com:6443",
            ],
        )
        self.assertEqual(
            objects["ClusterRoleBinding"]["subjects"],
            [
                {
                    "kind": "ServiceAccount",
                    "name": account,
                    "namespace": namespace,
                }
            ],
        )
        external: dict = objects["ExternalSecret"]["spec"]
        self.assertEqual(external["target"]["name"], "flux-operator-web")
        self.assertEqual(
            external["dataFrom"],
            [
                {
                    "sourceRef": {
                        "generatorRef": {
                            "apiVersion": generator["apiVersion"],
                            "kind": generator["kind"],
                            "name": generator["metadata"]["name"],
                        }
                    }
                }
            ],
        )
        template: dict = external["target"]["template"]
        self.assertEqual(template["mergePolicy"], "Replace")
        self.assertEqual(list(template["data"]), ["config.yaml"])
        config: str = template["data"]["config.yaml"]
        for key in ("client_id", "client_secret"):
            token: str = "{{ ." + key + " | quote }}"
            self.assertIn(token, config)
            config = config.replace(token, json.dumps(key))
        web: dict = yaml.safe_load(config)["spec"]
        self.assertEqual(
            web["baseURL"], "https://" + records["operator"]["CNAME"]["name"]
        )
        oidc: dict = web["authentication"]["oauth2"]
        self.assertEqual(web["authentication"]["type"], "OAuth2")
        self.assertEqual(oidc["provider"], "OIDC")
        self.assertIn("groups", oidc["scopes"])
        self.assertEqual(
            oidc["impersonation"],
            {
                "username": "'flux-ui:' + claims.sub",
                "groups": "claims.groups.map(group, 'flux-ui:' + group)",
            },
        )
        self.assertEqual(oidc["clientID"], "client_id")
        self.assertEqual(oidc["clientSecret"], "client_secret")
        self.assertEqual(
            oidc["issuerURL"],
            provider["server"]
            + "/v1/identity/oidc/provider/"
            + spec["path"].split("/")[-1],
        )
        self._check_installation(
            installation, namespace, account, pin["digest"]
        )

    def _check_installation(
        self, resources: list[dict], namespace: str, account: str, digest: str
    ) -> None:
        """Follow actual bindings and webhook Service references after relocation."""
        deployments: dict = {
            o["metadata"]["name"]: o["spec"]["template"]["spec"]
            for o in resources
            if o["kind"] == "Deployment"
        }
        self.assertEqual(len(deployments), 3)
        containers: dict = {
            name: pod["containers"][0] for name, pod in deployments.items()
        }
        for container in containers.values():
            self.assertEqual(
                container["image"],
                f"forgejo.alwaldend.com/alwaldend/external-secrets@{digest}",
            )
        controller: dict = containers["external-secrets"]
        self.assertIn(f"--namespace={namespace}", controller["args"])
        service: dict = next(
            o["metadata"] for o in resources if o["kind"] == "Service"
        )
        ns: str = service["namespace"]
        self.assertEqual(ns, "external-secrets")
        hooks: list[dict] = [
            h
            for o in resources
            if o["kind"] == "ValidatingWebhookConfiguration"
            for h in o["webhooks"]
        ]
        self.assertEqual(len(hooks), 3)
        for hook in hooks:
            client: dict = hook["clientConfig"]["service"]
            self.assertEqual(
                (client["name"], client["namespace"]), (service["name"], ns)
            )
        cert: list[str] = containers["external-secrets-cert-controller"][
            "args"
        ]
        self.assertIn(f"--service-namespace={ns}", cert)
        self.assertIn(f"--secret-namespace={ns}", cert)
        self.assertIn(
            f"--dns-name={service['name']}.{ns}.svc",
            containers["external-secrets-webhook"]["args"],
        )
        roles: dict = {
            o["metadata"]["name"]: o["rules"]
            for o in resources
            if o["kind"] == "ClusterRole"
        }
        for binding in [
            o for o in resources if o["kind"].endswith("RoleBinding")
        ]:
            for subject in binding["subjects"]:
                self.assertEqual(subject["namespace"], ns)
        bindings: list[dict] = [
            o
            for o in resources
            if o["kind"].endswith("RoleBinding")
            and o["roleRef"]["name"] == "external-secrets-controller"
        ]
        self.assertEqual(
            [o["metadata"].get("namespace") for o in bindings], [namespace]
        )
        rules: list[dict] = roles["external-secrets-controller"]
        self.assertEqual(
            [
                r["resourceNames"]
                for r in rules
                if "serviceaccounts/token" in r["resources"]
            ],
            [[account]],
        )
        for rule in roles["external-secrets-cert-controller"]:
            self.assertNotIn("secrets", rule["resources"])
        tls: dict = next(
            o
            for o in resources
            if o["kind"] == "Role"
            and o["metadata"]["name"] == "external-secrets-webhook-tls"
        )
        self.assertEqual(tls["metadata"]["namespace"], ns)
        self.assertEqual(tls["rules"][0]["resourceNames"], [service["name"]])


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
