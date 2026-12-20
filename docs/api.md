# Go API and extension guide

Configure a fresh builder for each policy set. Finish configuration before calling it from concurrent goroutines. Supply concurrency-safe callbacks. Use `Build(ctx)` to obtain bytes, diagnostics and an error without a document write. `Generate(ctx)` writes to the selected `io.Writer` or atomically replaces the destination file. A writer takes precedence. An arbitrary writer can expose a partial write.

## Source and policies

- `Dir`, `Packages`, `BuildTags` and `Tests` select source. Set GOOS, GOARCH and CGO_ENABLED in the calling environment. The default workspace-root pattern expands the modules listed in go.work. Starting from a member follows the imported workspace packages and local replacements. Tests(true) uses the augmented package once even if both package variants are available.
- `Limits` bounds parsing and interpretation. Zero selects one million steps, depth 40, 16,384 range rows and an aggregate source budget of 128 MiB. Exceeding `Limits.SourceBytes` (CLI `-source-bytes`) discards the package set with LIMIT. Context deadlines apply to loading and evaluation. No hard heap budget is enforced.
- `Cache` optionally keeps one successful document in memory. It uses package build IDs and configuration. Cache hits still invoke go list. Rules, operation callbacks, evidence tracing and document plugins disable reuse. A damaged cache entry is discarded after a failed digest check. `Metrics` counts evaluation steps on fresh builds.
- An unset option inherits its default. Explicit true and false are distinct. Later setters in the same direction win. Response properties default to required, subject to omission and promoted pointer rules. Inputs default to optional. Validation can add requirements. The request body has its own required flag. Path parameters always require a value.
- Nil collections encode as null under encoding/json. A false nullability policy constrains the contract and leaves the actual serialization unchanged. Initialize the slice or map before sending, or allow null. WIRE_NULL recognizes some explicit zero-valued struct literals. Review indirect construction separately.
- `Alias(packagePath, typeName, publicName)` pins a name. Pin both sides of collisions before moving types. Shared DTOs receive Input and Output suffixes. Recursive references point to the same directional component.

## Integrating application functions

```go
b.Adapters(gospec.Adapter{
    Symbol: gospec.Selector{Package: "example.org/app/transport", Receiver: "Registry", Name: "Add"},
    Action: gospec.Register, Method: "GET", Path: 1, Handler: 0,
})
```

Indexes start at zero after the receiver, including for method expressions. A method value carries its receiver. Explicit variadic arguments are indexed separately and known slice expansions are flattened. Handler -1 selects the last argument. Use Group with Path, Bind with Body and Media, Getter with Path and In, Respond with Body and Code or a fixed Status, and Wrap with Handler. Authorize associates a middleware symbol with explicit credential alternatives. Unknown access checks returning 401 or 403 produce SECURITY and fail strict generation. Selectors require the declaration package and receiver base name. Use `TypeOf[T]()` for accessible named types. `Method[T](name, expr)` checks the signature of the named method. It cannot disambiguate two expressions with identical types by itself.

Rules run from broad to specific within package, type, operation and field scopes. Registration order breaks ties. A callback can inspect the field, keep its existing decision, replace properties, or return an error. The same context must be passed through nested callbacks to trigger the recursion guard. Plugins edit a normalized document in registration order after dialect conversion and before validation. Use them for operation IDs, tags, parameters and reviewed security requirements. See the [compiling example](../examples/tool/main.go).

## In-process Swagger UI

The optional [swaggerui package](swaggerui.md) embeds Swagger UI 5.36.0 for applications that want to serve their own contract. Pass a generated document to `swaggerui.Mount(mux, data)` during startup or wrap a router with `swaggerui.Wrap(router, data)`. Both accept an optional `swaggerui.ReadOnly()`. The application owns the listener and its lifecycle.

## Runtime evidence

Wrap a handler in `observe.Inventory.Handler` in a trusted test. Pass the registered template. Do not pass raw URLs or identifying values. `Events` returns only method, supplied template and status. `Compare` accepts registered and statically found method-template strings. One observed response cannot establish the complete response set.

## Stable identifiers

```go
b.Identities(gospec.Identity{
    ID: "product-group.v1", Name: "ProductGroup",
    Symbols: []gospec.Selector{
        {Package: "example.org/api/models", Name: "ProductGroup"},
        {Package: "example.org/contracts/groups", Name: "ProductGroup"},
    },
})
```

Only one of the listed definitions may be active at a time. A conflict produces IDENTITY. Other packages using that short name acquire deterministic suffixes. Choose `Naming(gospec.QualifiedNames)` for hash-qualified names up front, or reserve the public names you intend to keep. `WireType` associates a JSON schema with an exact named codec type. Supply a schema verified against client and server samples. The storage fixture uses it for a decimal money string and a nullable string.

## Middleware and operation overrides

```go
b.Adapters(gospec.Adapter{
    Symbol: gospec.Selector{Package: "example.org/routes", Name: "protect"},
    Action: gospec.Authorize,
    Security: []gospec.Requirement{
        {{ID: "Token", Definition: gospec.Object{"type":"http", "scheme":"bearer"}}},
        {{ID: "Session", Definition: gospec.Object{
            "type":"apiKey", "in":"cookie", "name":"session",
        }}},
    },
})
```

The two alternatives accept either credential. Credentials in a single requirement must all be present. Nested middleware composes with AND. An empty conjunction permits an anonymous request. The security example in security_test.go includes scopes, conflicting declarations, inherited headers and intentionally unknown access checks.

Use `MethodArg: gospec.Argument(2)` for a router receiving the verb as its third argument. `WithoutAdapters(symbol)` lets an application compare the underlying wrapper implementation with a symbol adapter. See unknown_test.go for four modes on five targets.

A field callback receives its original presence and nullability decision, type chain, symbol, source, tags, operation, media type and response status. Rules are ordered by specificity and then registration order. Operation rules receive the normalized operation object before dialect conversion. Document plugins run after conversion. The library checks local invariants again before output. Return an error to reject an override. A panic from a named field, operation or document callback aborts generation without reporting the panic value. Avoid putting secrets into returned errors. For full validation run the independent dialect tools on the emitted document.

The bounded interpreter can keep correlated scalar statuses and payloads across conditionals in the same handler. It diagnoses unsupported security, unknown custom codecs and ambiguous registration. The Fx path follows supplied values and direct constructors. Complex containers, reflection, cross-process dependencies and arbitrary user-defined codecs still need independent checks. Stream media are described with a string representation and an x-gospec-stream annotation. The annotation makes no promise about per-event framing.

## Diagnostics

Each Diagnostic records Code, Severity, Source, Message, Operation and Recommendation. Operation may be empty for a loader or registration failure. CLI `-report` writes machine-readable diagnostics. Strict generation also rejects warnings. A dynamically computed status produces STATUS and a default response in permissive mode. An intermediate 103 leaves the final status open. Use a fixed-status response adapter only when every call to that symbol has the same status on the wire.

## Operation identity and wire conflicts

Distinct paths may produce the same normalized operation name, for example `/items`, `/items/` and `/Items`. GoSpec adds deterministic suffixes to colliding names, using the HTTP method and normalized path. Two registrations for the same method and path fail. Review SDK imports when introducing a new collision. Set an explicit operation ID through an OperationRule for long-lived public APIs.

A fixed response status and media type are checked when an adapter is configured. Indexes are checked against the expanded arguments of matching calls. ADAPTER indicates an out-of-range argument. A rule that prohibits null cannot change how Go serializes a nil slice. For directly observed zero-value literals such a rule produces WIRE_NULL. Validate indirect construction with a running server.
