## 1. Independent DNS

- [x] 1.1 Test delegation with and without a public address.
- [x] 1.2 Separate the global credential policy, parent records and Yandex zone from hosting.
- [x] 1.3 Apply only the policy and DNS, verify authority and record the results.

## 2. Instance group alias

- [x] 2.1 Test the alias, both NS records and independent origin zone.
- [x] 2.2 Remove static address management and document the staged migration.
- [x] 2.3 Drop the empty site zone and verify that the mock plan creates only the origin.
- [x] 2.4 Move the delegation, publish the CNAME to the static origin, retire the empty old zone and verify both DNS plans.

## Archive review

The parent CNAME targets the delegated yc.static-site zone. The site DNS root
manages the origin separately from VM capacity.
