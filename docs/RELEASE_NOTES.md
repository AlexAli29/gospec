# GoSpec development build

**Release blocked.** The resumed Linux release check passed on 2026-12-20. See [GitHub Actions](https://github.com/AlexAli29/gospec/actions/workflows/check.yml) for each revision’s platform checks. No binary or package has been published. Use the [verification report](../reports/verification.md) for completed checks and [STATUS.md](../STATUS.md) for the remaining acceptance work.

## CLI and library

- Generate a document from typed Go source with `gospec generate -strict`. Use `-report` for structured diagnostics, `explain` to trace decisions and `diff` to inspect two contracts. The local `serve` viewer uses only embedded resources.
- Select modules, workspace members, tests and build constraints. The bounded evaluator follows common registration helpers, closures, groups, generated dispatch and supplied dependencies. The default aggregate source limit is 128 MiB. External Go tools have independent resource usage.
- Configure directional field policies, aliases, stable identities, custom wire representations, symbol adapters, operation rules and document plugins in Go. Callback panics abort generation and omit the panic value. See the [extension guide](api.md).
- Review explicit diagnostics for unresolved statuses, route collisions, security and detected wire conflicts. Distinct paths that normalize to the same SDK identifier receive deterministic suffixes. Pin public identifiers when adding a colliding operation.

## Compatibility

The common suite covers 44 server targets and 22 SDK variants. OpenAPI 3.1.2 is the default. RTK Query and NSwag use separately generated 3.0.4 documents with equivalence checks. The 3.2.1 and Swagger 2.0 samples have narrower coverage. See [testing](testing.md) for browser checks, generated server sources, third-party generator regressions and migration controls.

Fixes include precision-preserving YAML numbers, strict local reference handling, omission and nullability on promoted fields, and loss checks for nullable byte strings and composition during dialect conversion. The boundary application exercises negative recursive examples, ISO timestamps with offsets, large integer strings and exact optional properties. Keep the pinned configuration when reproducing client results.

## Release boundaries

- The local report records cross-compilation of the CLI and six test packages. Native execution is recorded separately by GitHub Actions.
- The historical chi 5.4.0 fixture is retained for version compatibility. Keep it isolated. Use the separate chi 5.5.0 profile for current comparisons. See [dependency checks](../reports/dependencies.json).
- Runtime-only registration, custom validation semantics, arbitrary data flow, authentication and streaming require application-specific review. An expected diagnostic is evidence of detection only. Inspect [the external corpus](../reports/corpus.md) and independently validate the actual wire examples before adopting a generated contract.

Build locally with `make build`. Check all five binaries using `(cd dist && sha256sum -c SHA256SUMS)` on Linux. The complete local gate is `make release-check`.
