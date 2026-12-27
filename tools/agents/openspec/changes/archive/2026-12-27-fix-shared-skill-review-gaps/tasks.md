## 1. Address review findings

- [x] 1.1 Check local and mixed DNS declarations against the Terraform view selection and update the guidance and evaluations.
- [x] 1.2 Confirm the Vault fixture catches a missing read guard and accepts the documented command.
- [x] 1.3 Package the replay guide and verify the site link and destination heading.

## Verification

- The offline Terraform normalization test and skill configuration check passed. A fresh agent given the two prompts and the infrastructure guidance identified the local access requirements and the missing Cloudflare credential for the mixed root. This was a focused exercise without live provider calls.
- Removing the read guard from a scratch copy left the previous test green. The partial-line case caught that change. The documented example passed all five cases with a stub consumer.
- The site dependency query initially returned no path and now reaches the replay README through the agent docs target. The release build linked to the paired comparison heading on the rendered replay page.
