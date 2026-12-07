## Verification

The packaged dev Ansible play ran against a loopback HTTPS fixture with dummy
credentials and a locally issued certificate. It required Basic authentication,
installed the profile for the dev1 inventory selection, and reported zero
changes on reapplication. Codex completed a text response and a local
tool-call round trip. The generated controller configuration uses the dev
AppRole for SSH and the named llama AppRole for Vault reads. Live deployment
remains unverified.
