{ config, pkgs }:
let
  bundle = config.environment.etc."ssl/certs/ca-certificates.crt".source;
in
pkgs.runCommand "check-alwaldend-ca" { nativeBuildInputs = [ pkgs.openssl ]; } ''
  # Verify against the system bundle alone, including a public CA from Nixpkgs.
  openssl x509 -in ${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt -out public.pem
  openssl verify -no-CApath -no-CAstore -CAfile ${bundle} \
    public.pem ${./pki_ca_servers.crt} > "$out"
''
