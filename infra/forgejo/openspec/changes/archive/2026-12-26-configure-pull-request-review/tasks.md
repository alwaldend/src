## 1. Configure Forgejo

- [x] 1.1 Set the branch deletion default in service Terraform and the diff page size in Ansible.
- [x] 1.2 Package the mobile stylesheet and configure the deployed header.

## 2. Verify review behavior

- [x] 2.1 Check the infrastructure packages and exercise a large pull request at narrow and desktop widths.

## Archive review

Repository defaults delete eligible branches. The INI sets 100 files per page
and the packaged custom header includes mobile diff styles.
