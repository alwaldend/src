# Router1 NTP

This Terraform root manages the NTP client and server on
`router1.dc1.alwaldend.com`. It reuses the router administrator credential and
uses an independent Vault-backed Terraform state. The wired LAN uses the
router's existing UDP 123 firewall allowance.

```sh
bazel run //infra/mikrotik/ntp:tf.plan
bazel run //infra/mikrotik/ntp:tf.apply
```

On the first apply the two resources appear as additions to Terraform state.
The provider configures the existing RouterOS singleton settings in place.
Review the interactive plan before applying.

After applying, confirm that `/system ntp client print` reports
`status: synchronized` and a selected upstream. From the wired LAN, query
Router1 on UDP 123 and check the reply's synchronization indicator and stratum.
