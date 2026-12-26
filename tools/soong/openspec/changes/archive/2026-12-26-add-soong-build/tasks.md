## 1. Soong action

- [x] 1.1 Exercise product selection, environment isolation and output handling with a fixture.
- [x] 1.2 Implement the action and reject failed builds and missing outputs.
- [x] 1.3 Document the source and execution platform requirements and validate the targets.

The fixture ran in the Linux sandbox after a source edit. An unchanged build
skipped execution and restoring the original input produced a disk cache hit.
The Go tests cover a missing artifact, a symlink and a failed driver. No
full Android build was run.

## 2. Incremental worker

- [x] 2.1 Test reuse across edits, configuration changes, failure and restart.
- [x] 2.2 Retain private Soong output only in serial worker mode.
- [x] 2.3 Verify real Bazel worker requests and clean builds.

Bazel's execution log recorded worker execution for a source edit. The driver
found its intermediate, the artifact reflected the edit, and an unchanged
request skipped execution. Changing the declared probe tool produced a
fresh directory. Forcing the sandboxed strategy also produced a clean result.

## 3. Default worker

- [x] 3.1 Make incremental execution the default and verify the clean override.
- [x] 3.2 Compare the warm and clean fixture artifacts for an edited source.

Both the default and CI configurations executed the fixture through a
worker. After a source edit the warm output matched the clean sandboxed
output byte for byte. This comparison covers the fixture only.

## 4. Linux bootstrap tools

- [x] 4.1 Declare the utilities used by the Linux shell and Microfactory bootstrap.
- [x] 4.2 Exercise the commands on the private PATH in worker and clean builds.

The fixture failed on missing chrt before the tool set was declared. All
eight commands ran alongside the custom probe in both worker and sandbox
builds. Git remained unavailable on PATH. The full Android tree was not built.

## 5. Microfactory

- [x] 5.1 Build selected commands through the upstream Microfactory functions.
- [x] 5.2 Verify bootstrap execution separately from the normal driver.

The fixture verified command selection without a product or platform
driver. GrapheneBook also exercised the upstream library in worker and
clean modes with the pinned bootstrap sources.

## 6. Blueprint

- [x] 6.1 Generate the bootstrap graph and request only the primary builder.
- [x] 6.2 Check worker and clean builds against the release inputs.

The GrapheneBook smoke test exercised the release's Blueprint library
and Ninja with pinned inputs. A worker rebuild picked up three additional
plugins and produced the same executable as a clean sandbox build.

## 7. Product graph

- [x] 7.1 Accept a complete immutable Repo checkout with its lock.
- [x] 7.2 Verify a graph-only request and its published Ninja includes.

The pinned Ninja queried systemimage in a fixture graph. A reduced
checkout reached real product configuration and stopped at the missing
Virtualization product makefile. Full checkout validation remains pending.

## 8. Product execution

- [x] 8.1 Use the same Ninja and local Go settings for graph generation and product execution.

The fixture exercised both image goals and artifact export. The initial
reduced checkout lacked the Virtualization product makefile.

## 9. Complete Repo checkout

- [x] 9.1 Resolve a verified checkout through its lock and cover sandbox links.

The clean sandbox ran Microfactory on all 1,062 projects. The worker
built the release's Blueprint primary builder and passed the plugin test.

## 10. Retry after driver failure

- [x] 10.1 Keep compatible intermediates across driver failures and patch edits and verify that failed artifacts cannot be reused.

The Go test rejected partial outputs and compared a warm retry with a
clean build. A Bazel fixture failed the image driver, changed a patch
input and reused its intermediate.

- [x] 10.2 Reopen compatible state after a worker restart, exclude concurrent writers and verify reuse across processes.

A process test interrupted the worker while the pinned Ninja packaged a
C object. A competing writer was rejected until Ninja exited. A new
worker packaged the object successfully with one total compiler invocation.

- [x] 10.3 Retain compatible state across manifest edits and verify selective recompilation with Ninja.

Two Bazel invocations used separate workers and the pinned Ninja binary.
Changing the manifest and one of two compiler wrappers rebuilt its object
while reusing the other. Before the change both objects were rebuilt.

- [x] 10.4 Pass the requested job count to Soong without switching worker state.

The worker tests covered both forms of the Soong jobs option and a
goal change. Separate Bazel workers passed eight and four jobs to Ninja
and reused the object whose compiler had not changed.

## Archive review

Worker, locking and failed-build tests cover reuse and recovery. Later records
show 1,062 GrapheneBook projects and Blueprint loading.
