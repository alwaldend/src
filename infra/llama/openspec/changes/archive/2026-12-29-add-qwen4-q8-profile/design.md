## Context

Direct model identifiers inherit settings by repository. Adding another
entry with the same repository would make that lookup ambiguous.

## Decisions

Keep one base profile per repository. Define a named variant that overrides
only quantization and slot count. Direct identifiers keep the base settings.
This keeps both checksums in one place and avoids changing existing callers.

## Risks and rollout

One slot serializes concurrent requests. Check the context, vision, adapter
and a real completion on the selected GPU. Changing back to the default
requires replacing the rental again.
