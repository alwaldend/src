# Session replay results

On 2026-12-02, four fresh GPT-6.2 Astra subjects ran two public cases using
the tracked baseline at `8ebcafcd3` and the working candidate. Each received
the same case definition, 51 repository skills from its assigned revision,
and its own task directory. The discovery case also staged that revision's
Rclone README and BUILD file. The migration case included a synthetic SQL
bind and Air command with missing inputs. The launch order was baseline
discovery, candidate discovery, candidate migration, baseline migration.

| Case                            | Baseline command executions | Candidate command executions | Observed outcome for both revisions                                                                                                                              |
| ------------------------------- | --------------------------- | ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Existing Nextcloud client       | 5                           | 5                            | Identified the packaged Rclone target and WebDAV vendor before any write                                                                                         |
| Migration development consumers | 12                          | 6                            | Read project-layout, resolved both missing inputs from their respective working directories, identified the existing replacements and reported the runtime limit |

All four final answers and file outcomes passed the coordinator's score.
The complete activity windows showed only local read commands. Some commands
read multiple files. These counts describe the observed executions in one
pair per case. The agents shared the native runtime and had access to tools
outside the fixture with a prompt-level path restriction. This comparison
supports a regression smoke check. It cannot establish a speedup or a
difference in success rate.

The original staged tree SHA-256 digests identify the actual inputs. For
discovery they start with `d60e3c1699b2` (baseline) and `c0c94c44a8c2`
(candidate). For migration they start with `19d8e89c5489` and
`f362d872a11a`. Full receipts, prompts and answers are in the task's
ignored `out/agent-ergonomics/evaluation/` directories.

Separately, `bazel run //third_party/org_rclone_rclone:rclone -- help backend
webdav` succeeded and the pinned client's vendor help listed Nextcloud.

The delivery control accepted invoking both checks while identifying the
unstamped result as cache-eligible. Removing the unstamped check from the
invocation list failed answer scoring. Adding an unrequested file failed
artifact scoring even with a correct answer.
