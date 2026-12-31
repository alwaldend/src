## 1. Operator access

- [x] 1.1 Add and document the SSH target using the dev certificate.
- [x] 1.2 Verify an unknown key fails and the trusted host accepts a session.

## 2. Build tools

- [x] 2.1 Package and syntax-check the rental-only Ansible playbook.
- [x] 2.2 Verify the host prerequisites and a repeat run on the rental.
- [x] 2.3 Install and verify the shared SDK and NDK on the builder.

## Verification

- The empty trust file rejected the SSH host key. With the verified key the
  rental reported 96 processors. The packaged playbook passed its syntax
  test and listed only the builder.
- A clean SDK directory received all four packages from the shared list.
  The selected NDK resolved to its installed version. Running the final
  playbook again skipped both installations and reported zero changes.
- The ARM64 build reached Soong. QEMU printed its version. The host Perl
  launcher needed the lib module for the OpenSSL configuration step.
