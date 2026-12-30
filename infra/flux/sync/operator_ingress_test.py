"""Check the Operator route against the credential, issuer and DNS configuration."""

import json
import pathlib
import sys
import unittest

from infra.flux.sync import render


class _OperatorIngressTest(unittest.TestCase):
    """Follow the HTTPS route from platform sync to the authenticated pod."""

    def test_operator_ingress(self) -> None:
        """Exclude unconfigured pods and grant the Vault group read-only access."""
        kubectl, issuer, dns, *manifests = sys.argv[1:]
        credentials, resources = render.local_stages(
            self,
            kubectl,
            manifests,
            "operator-oidc",
            "operator-ingress",
            also_requires=("traefik", "cert-manager-issuer"),
        )
        identity: dict = json.loads(pathlib.Path(issuer).read_text())
        records: dict = json.loads(pathlib.Path(dns).read_text())["records"]
        host: str = records["operator"]["CNAME"]["name"]
        web: str = next(
            obj["spec"]["target"]["name"]
            for obj in credentials
            if obj["kind"] == "ExternalSecret"
        )
        objects: dict = {obj["kind"]: obj for obj in resources}
        for obj in resources:
            if obj["kind"] != "ClusterRoleBinding":
                self.assertEqual(
                    obj["metadata"]["namespace"], identity["namespace"]
                )
        binding: dict = objects["ClusterRoleBinding"]
        self.assertEqual(binding["roleRef"]["kind"], "ClusterRole")
        self.assertEqual(binding["roleRef"]["name"], "view")
        (subject,) = binding["subjects"]
        self.assertEqual(subject["kind"], "Group")
        self.assertEqual(subject["name"], "flux-ui:" + identity["usersGroup"])

        cert: dict = objects["Certificate"]["spec"]
        self.assertEqual(
            cert["issuerRef"], {"name": identity["name"], "kind": "Issuer"}
        )
        self.assertEqual(cert["dnsNames"], [host])
        self.assertEqual(cert["commonName"], host)
        self.assertEqual(cert["duration"], "168h")
        self.assertNotEqual(cert["secretName"], web)
        ingress: dict = objects["Ingress"]["spec"]
        self.assertEqual(ingress["ingressClassName"], "traefik")
        self.assertEqual(
            ingress["tls"],
            [{"hosts": [host], "secretName": cert["secretName"]}],
        )
        (rule,) = ingress["rules"]
        self.assertEqual(rule["host"], host)
        (path,) = rule["http"]["paths"]
        self.assertEqual((path["path"], path["pathType"]), ("/", "Prefix"))
        service: dict = objects["Service"]
        backend: dict = path["backend"]["service"]
        self.assertEqual(backend["name"], service["metadata"]["name"])
        self.assertNotEqual(backend["name"], "flux-operator")
        selector: dict = service["spec"]["selector"]
        self.assertEqual(selector["alwaldend.com/web-config"], web)
        self.assertEqual(selector["app.kubernetes.io/name"], "flux-operator")
        (port,) = service["spec"]["ports"]
        self.assertEqual(backend["port"], {"name": port["name"]})
        self.assertEqual(port["targetPort"], "http-web")

        policy: dict = objects["NetworkPolicy"]["spec"]
        self.assertEqual(policy["podSelector"]["matchLabels"], selector)
        (allow,) = policy["ingress"]
        self.assertEqual(allow["ports"], [{"protocol": "TCP", "port": 9080}])
        (peer,) = allow["from"]
        self.assertEqual(
            peer["namespaceSelector"]["matchLabels"],
            {"kubernetes.io/metadata.name": "traefik"},
        )
        self.assertEqual(
            peer["podSelector"]["matchLabels"], {"app": "traefik"}
        )


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
