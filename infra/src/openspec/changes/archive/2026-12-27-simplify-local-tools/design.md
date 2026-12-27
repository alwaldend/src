## Context

A BUILD caller previously loaded a generated helper factory under its own
alias. The module named a private target whose package the factory ignored.

## Goals / Non-Goals

Keep one toolchain per binary and a stable BUILD interface. Preserve the
private source boundary and standalone installer. Exclude runfile caching.

## Decisions

Bind the module declaration to the actual local binary label. Derive the
source implementation inside its owning package. Keep installation tied
to source, and keep the AL execution toolchain distinct from runtime
selection. Check the real wrapper and source-only modes.

## Risks / Trade-offs

An installation can lag a checkout. Keep refresh explicit and exercise a
replacement and a missing file in an isolated directory.

## Review and verification

The host opts in with a single absolute `LOCAL_TOOL_DIR` in its user
bazelrc. The workstation record is `configure-local-tool-directory` in
`infra/dev`. The unconfigured test initially observed a home lookup.
It now passes without checking home or PATH. Querying the generated
repository with no setting, the workstation setting and an isolated
directory returned zero, one and three distinct host binaries, respectively.
The local tools guide includes repeatable commands for both availability
and the configured login dependencies.

Review found that watching a special file could read it. The eligibility
test now rejects it before opening it. An isolated named pipe selected
source and a regular replacement selected the installed tool.

With an installed AL, both command and injector test configurations
initially selected that installation. Only opted-in command data now
enables installed generators. The shared configuration and both source
fixtures use the original AL toolchain. An unconditional transition also
duplicated compiler work for ARM. Keeping the original configuration for
source builds restored action reuse. The wrapper and all three binaries
built for ARM and their ELF headers reported ARM.

In a temporary directory the installers populated all three tools.
Removing the login helper rebuilt that tool from source. Replacing it
changed the selected bytes and reinstalling restored the original binary.
The offline wrapper reached login help from a fresh output base with
repository downloads disabled and no LLVM distribution. No authentication
was attempted.

The installed login graph had 45 configured entries with no Go or LLVM
dependencies. Clearing the directory, CI, release and ARM each selected
all source implementations. The affected tests and semantic lint passed.
