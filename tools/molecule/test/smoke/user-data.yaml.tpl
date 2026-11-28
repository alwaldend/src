#cloud-config
ssh_pwauth: false
write_files:
  - path: /etc/ssh/molecule_ca.pub
    owner: root:root
    permissions: "0644"
    content: |
      {{ index (index .DataFiles 0).Lines 0 }}
  - path: /etc/ssh/sshd_config.d/00-molecule.conf
    owner: root:root
    permissions: "0644"
    content: |
      TrustedUserCAKeys /etc/ssh/molecule_ca.pub
      AuthorizedKeysFile none
      AuthenticationMethods publickey
