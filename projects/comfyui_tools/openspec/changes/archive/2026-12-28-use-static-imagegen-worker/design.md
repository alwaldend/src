## Context

The evaluator sends installation scripts and node sources to each new rental.

## Goals / Non-Goals

Launch the versioned worker with the selected profile and update rental instructions and retained-run checks. No live changes.

## Decisions

Keep controller limits and reuse validation. Use the same startup template as the rental.

## Risks / Trade-offs

Release tags must change with the packaged code. Previous installations require fresh rentals.

## Verification

The offline configuration, workload, evaluation, skill fixture and routing tests passed. A retained-run test exposed an absent installation field changing after a JSON round trip. Decoding the optional object as a map kept the fingerprint stable. The launch test exercises public and gated profiles against a local standard-input receiver.

The local startup test verified bcrypt authentication for public and gated profiles. The runner sends the login hash and keeps the plaintext password out of the provider launch request.
