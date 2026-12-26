## 1. Public ingress

- [x] Match the exact hostname on all paths and inherit mandatory mTLS.
- [x] Verify authenticated and unauthenticated requests on two paths.

## Local validation

Render the public templates with an empty service map, loopback entry points
and an offline ACME URL. Load a test server certificate for the ingress domain
and configure a test client CA. Run the repository's Traefik 3.8.0 binary with
HTTPS on port 28493. Use a client certificate signed by the test CA.

```sh
for path in / /another/path; do
  url="https://ingress.alwaldend.com:28493$path"
  curl --noproxy '*' --cacert ca.crt --resolve ingress.alwaldend.com:28493:127.0.0.1 \
    --cert client.crt --key client.key -sS -o /dev/null -w '%{response_code} %{size_download}\n' "$url"
  curl --noproxy '*' --cacert ca.crt --resolve ingress.alwaldend.com:28493:127.0.0.1 -i "$url"
done
```

Both authenticated requests returned 418 with zero bytes. Both requests
without a client certificate failed during TLS authentication. This test
does not exercise public certificate issuance.

## Archive review

The host router uses noop@internal with verified client authentication. The
fixture checks an empty 418 response and refusal without a certificate.
