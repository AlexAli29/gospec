# GoSpec v0.2.0

Serve the official Swagger UI and your API in a single process. The optional [swaggerui package](swaggerui.md) embeds the pinned Swagger UI 5.36.0 distribution. Use `Mount` with a Go ServeMux or `Wrap` with Gin and other HTTP handlers. See the [one-port example](../examples/swaggerui/).

- Visit `/docs/` for Swagger UI and `/openapi.json` for the contract. The application can enable `ReadOnly()` to hide request controls. Protect the documentation and specification with your own access policy.
- Generate the contract at build time and embed it with `go:embed`. The server needs no source checkout, Go installation, Node.js, CDN or background GoSpec service.
- `gospec serve` exposes a read-only Swagger UI alongside the existing local reader and raw `/spec` endpoint.
- Local Go module replacements keep the documentation package out of application route discovery.

Use the [v0.2.0 checksum list](../reports/v0.2.0/SHA256SUMS) for release binaries. Existing CLI and builder integrations require no changes.

## GoSpec v0.1.0

**Release checks passed for the registered HTTP profile.** The clean Linux release run on 2026-12-20 passed 968 of 968 SDK combinations. All eight [GitHub Actions jobs for a2ceeab](https://github.com/AlexAli29/gospec/actions/runs/50619677618) triggered by the push passed. See the [verification report](../reports/verification.md) and [production boundaries](../STATUS.md#regression-and-production-boundaries).

## CLI and library

- Generate a document from typed Go source with `gospec generate -strict`. Use `-report` for structured diagnostics, `explain` to trace decisions and `diff` to inspect two contracts. The local `serve` viewer uses only embedded resources.
- Select modules, workspace members, tests and build constraints. The bounded evaluator follows common registration helpers, closures, groups, generated dispatch and supplied dependencies. The default aggregate source limit is 128 MiB. External Go tools have independent resource usage.
- Configure directional field policies, aliases, stable identities, custom wire representations, symbol adapters, operation rules and document plugins in Go. Callback panics abort generation and omit the panic value. See the [extension guide](api.md).
- Review explicit diagnostics for unresolved statuses, route collisions, security and detected wire conflicts. Distinct paths that normalize to the same SDK identifier receive deterministic suffixes. Pin public identifiers when adding a colliding operation.
- Workspace cache lookups preserve the logical directory when a workspace is accessed through a symbolic link. Dialect conversion walks schemas, fields, operations and responses in lexical order, so a document with multiple unsupported constructs reports a consistent first error.

## Compatibility

The common suite covers 44 server targets and 22 SDK variants. OpenAPI 3.1.2 is the default. RTK Query and NSwag use separately generated 3.0.4 documents with equivalence checks. JSON and YAML agreed for all 44 targets in 3.0.4, 3.1.2 and 3.2.1. Swagger 2.0 supports a separate compatible sample. The common fixtures need nullable schemas, so strict conversion to Swagger 2.0 fails explicitly. Use OpenAPI 3.1.2 for those models. See [testing](testing.md) for the [comparison data](../reports/formats.json), browser checks and migration controls.

Fixes include precision-preserving YAML numbers, strict local reference handling, omission and nullability on promoted fields, and loss checks for nullable byte strings and composition during dialect conversion. The boundary application exercises negative recursive examples, ISO timestamps with offsets, large integer strings and exact optional properties. Keep the pinned configuration when reproducing client results.

## Release boundaries

- The local report records cross-compilation of the CLI and six test packages. Native execution is recorded separately by GitHub Actions.
- The historical chi 5.4.0 fixture is retained for version compatibility. Keep it isolated. Use the separate chi 5.5.0 profile for current comparisons. See [dependency checks](../reports/dependencies.json).
- Runtime-only registration, custom validation semantics, arbitrary data flow, authentication and streaming require application-specific review. An expected diagnostic is evidence of detection only. Inspect [the external corpus](../reports/corpus.md) and independently validate the actual wire examples before adopting a generated contract.

Build locally with `make build`. Check all five binaries using `(cd dist && sha256sum -c SHA256SUMS)` on Linux. The complete local gate is `make release-check`.
