# Vast.ai rental access

For custom workers that need a shell, prefer Entrypoint (`args`) mode with
OpenSSH installed at image build time. Start it before model downloads.
Validate the account key from Vast’s `SSH_PUBLIC_KEY` environment variable.
Avoid duplicating it in Terraform. Generate host keys per rental and verify
the host fingerprint independently before sending credentials. Request a
direct port and connect to the public IP and mapped SSH port. Reserve room
for application ports when filtering offers.

Vast's SSH proxy changes routing. It still uses managed SSH startup, which
can require package downloads and overrides the image entrypoint. Use managed
modes when the workload needs them or direct access is unavailable.
