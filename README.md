# GoSpec

[Website](https://alexali29.github.io/gospec/) · [Documentation](https://alexali29.github.io/gospec/docs/) · [Video overview (1:35)](https://alexali29.github.io/gospec/watch/) · [Swagger UI](https://alexali29.github.io/gospec/swagger/) · [Compatibility](https://alexali29.github.io/gospec/compatibility/) · [Download the CLI](https://github.com/AlexAli29/gospec/releases/latest) · [Go API](docs/api.md)

GoSpec reads Go packages and generates an OpenAPI document without starting the application. You can also [embed Swagger UI](https://alexali29.github.io/gospec/docs/swaggerui/) on your API's own port. The [v0.2.0 checks](STATUS.md) covered 968 combinations of 44 HTTP server configurations and 22 client variants. The [native Go tests](https://github.com/AlexAli29/gospec/actions/runs/50636233182) passed on Linux, macOS and Windows. See the [test plan](PLAN.md) and [client matrix](https://alexali29.github.io/gospec/compatibility/) for the scope and limitations.

## Quick start

Use Go 1.26 or newer. From a trusted Go module with its dependencies available, run

```sh
go install github.com/AlexAli29/gospec/cmd/gospec@v0.2.0
gospec generate -strict -o openapi.json
gospec validate openapi.json
```

To try the included Gin example from a checkout of this repository, run

```sh
go build -o .work/gospec ./cmd/gospec
go -C integration/gin mod download
.work/gospec generate -dir integration/gin -o .work/items.json -strict
.work/gospec validate .work/items.json
.work/gospec explain -dir integration/gin 'POST /api/v1/items'
```

For installation on PATH, run `go install ./cmd/gospec` in this repository. In the target project run `gospec generate`. The default destination is `openapi.json` relative to the current directory. Use `-o -` for stdout. Source comments and ordinary JSON and validation tags supply descriptions and constraints.

|Command|Behavior|
|---|---|
|generate|Accepts package patterns after flags, or use `-packages ./api/...,./models/...`.|
|validate FILE|Checks JSON or YAML structure, path parameters, statuses, references and uniqueness locally. Add the external validators for release checks.|
|explain FILTER|Prints matching route, request, response and field decisions as JSON.|
|diff OLD NEW|Reports structural changes by area. Exit 3 indicates changes requiring review.|
|watch|Polls Go files under the target directory. Keeps the last output on failure.|
|serve|Builds once and serves a local reader at `http://127.0.0.1:8080/`, read-only Swagger UI at `/docs/`, JSON at `/openapi.json` and the original document at `/spec`. Stop with Ctrl+C.|
|init|Creates `cmd/openapi/main.go` using exclusive create. Add the library to the tools module before compiling it.|

Use `-tags archive`, `-tests`, `-timeout 1m`, `-source-bytes 134217728`, `-spec 3.1`, `-format yaml` and `-report diagnostics.json` as needed. The CLI uses exit 0 on success, 1 on analysis, validation or I/O failure and 2 for usage errors. Use `-strict` to reject detected gaps and empty output. Review the coverage boundaries below even when strict generation succeeds.

## Swagger UI in your application

Use **one binary and one HTTP listener** for the API, Swagger UI and the contract. Generate `openapi.json` before building your service. Add `go get github.com/AlexAli29/gospec/swaggerui@v0.2.0` and import `_ "embed"` and `"github.com/AlexAli29/gospec/swaggerui"`.

```go
//go:embed openapi.json
var spec []byte

func mountDocs(mux *http.ServeMux) error {
    return swaggerui.Mount(mux, spec)
}
```

Call `mountDocs(mux)` during startup and handle the error. Open `/docs/` to send requests directly to your API. Download the contract at `/openapi.json`. For Gin or another `http.Handler`, use `handler, err := swaggerui.Wrap(router, spec)` and serve the returned handler. Apply shared authentication outside it.

Try the [runnable example](examples/swaggerui/) with `go run ./examples/swaggerui` and visit [Swagger UI](http://127.0.0.1:8080/docs/). See the [embedding guide](docs/swaggerui.md) for the full setup, read-only mode and regeneration.

## Library

```go
spec := gospec.New().
    Title("Inventory").Version("1.0.0").
    Requests(gospec.RequiredByDefault(false), gospec.NullablePointers(true)).
    Responses(gospec.RequiredByDefault(true), gospec.RespectOmitEmpty(true),
        gospec.NullablePointers(true), gospec.NullableSlices(false), gospec.NullableMaps(false)).
    ValidationTags("binding", "validate").
    Output("docs/openapi.json")
err := spec.Generate(ctx)
```

Import `github.com/AlexAli29/gospec`. [The separate tool](examples/tool/main.go) uses a local module replacement and never adds GoSpec to the Gin module. Run `go -C examples/tool run .` from this checkout. See [API and extensions](docs/api.md) and [verification](docs/testing.md).

## Moving from Swaggo

1. Keep the current Swagger document and annotations for comparison. Identify build tags and entry packages used to register the deployed handlers.
2. Generate to a new path with `gospec generate -strict -o candidate.json`. Check registered methods, auth, binding, response statuses and actual bytes against the candidate. Use `explain` to locate the source. GoSpec does not interpret Swaggo directives.
3. Express missing application-specific semantics in an explicitly invoked Go tool. Review the generated SDK and compile the existing consumers. Treat the built-in diff as a change inventory.
4. Retire annotations only after the application-specific contract and compatibility checks pass.

## Boundaries

The analyzer follows typed syntax in the selected packages. Calls across unselected packages, reflection, conditional registrations, interface dispatch, middleware, non-JSON codecs and custom marshalers can be missed or misclassified. A strict success does not prove completeness. Authorization must be reviewed independently. Never expose an API based solely on inferred security. The CLI runs the Go build tools for package metadata and compiled exports. It does not run application entry points, tests, code generators or discovered configuration. Use a sandbox without credentials for untrusted code, especially for CGO. The default loader uses readonly module mode or a detected vendor tree. Set `GOPROXY=off` for offline operation with a populated module cache.

|Dialect|Current scope|
|---|---|
|3.1.2|Primary JSON Schema output, explicit null branches and directional components.|
|3.2.1|Common operation subset. No 3.2-specific streaming guarantees.|
|3.0.4|Simple nullable types, bounds and base64. Unsupported null unions return errors.|
|Swagger 2.0|Basic bodies, parameters and responses. Mixed media by status and nullable unions are rejected.|

Unsupported feature detection is incomplete. Schema keywords injected by plugins need a separate dialect-aware review. The common matrix covers 44 HTTP stacks and 22 client variants. See [the results and outstanding scope](reports/verification.md) before relying on any particular deployment profile.
