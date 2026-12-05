## 1. Remove the course destination

- [x] 1.1 Remove the Module 3 catalog entry and retire its activation instructions. Verify that only the GitHub and GitLab.com mirror entries remain for `alwaldend/src`.
- [x] 1.2 Apply the reviewed plan for the single Module 3 mirror and verify that the mirror Terraform root has no further changes.

On 2026-12-05, the mirror Terraform apply removed the Module 3 entry from
Forgejo and its Terraform state. The follow-up plan refreshed the GitHub and
GitLab.com entries and reported no changes.
