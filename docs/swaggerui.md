# Swagger UI in one process

Run your Go application once. The API, Swagger UI at `/docs/` and the OpenAPI document at `/openapi.json` share the same server, port and shutdown lifecycle. The optional `swaggerui` package embeds the official Swagger UI 5.36.0 bundle and stylesheet. You can build the service on CI and copy just its binary to the target machine.

## Try the complete example

From a GoSpec v0.2.0 checkout with Go 1.26 or newer, run

```sh
go generate ./examples/swaggerui
go run ./examples/swaggerui
```

Visit [Swagger UI](http://127.0.0.1:8080/docs/), expand `GET /hello/{name}`, select **Try it out**, enter `Ada` and click **Execute**. Expect HTTP 200 and `{"message":"Hello, Ada!"}`. The [raw contract](http://127.0.0.1:8080/openapi.json) and [the API request](http://127.0.0.1:8080/hello/Ada) use the same origin. Pass `-addr 127.0.0.1:0` to the example to pick a free port.

The [application](../examples/swaggerui/main.go) registers the [API handlers](../examples/swaggerui/api/api.go) and adds Swagger UI before accepting requests. The [test](../examples/swaggerui/main_test.go) compares the embedded document with a fresh strict build.

## Add it to an existing service

In your application module, install the generator and add the runtime package.

```sh
go install github.com/AlexAli29/gospec/cmd/gospec@v0.2.0
go get github.com/AlexAli29/gospec/swaggerui@v0.2.0
```

Generate your first document before adding a `go:embed` directive. The file must exist when Go loads the package containing that directive. For a service with a root `main.go` and separate HTTP handlers under `./api`, run

```sh
gospec generate -strict -o openapi.json ./api
gospec validate openapi.json
```

Choose the actual registration packages for your service. If your handlers live in `main`, run generation at the module root without the `./api` argument before adding the directive and keep the resulting file in source control. Include all local packages needed to trace request and response types.

## Mount on net/http

This complete example assumes the service package `example.org/catalog/api` exports `Register(*http.ServeMux)`. Replace that import and call with your existing routes. Put `openapi.json` beside this Go file.

```go
package main

import (
    _ "embed"
    "log"
    "net/http"
    "time"

    "example.org/catalog/api"
    "github.com/AlexAli29/gospec/swaggerui"
)

//go:embed openapi.json
var spec []byte

func main() {
    mux := http.NewServeMux()
    api.Register(mux)
    if err := swaggerui.Mount(mux, spec); err != nil {
        log.Fatal(err)
    }

    server := &http.Server{
        Addr:              "127.0.0.1:8080",
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
    }
    log.Fatal(server.ListenAndServe())
}
```

Call `Mount` once before serving. Keep the documentation paths available. Conflicting ServeMux registrations panic as they do with `mux.Handle`. An invalid document returns an error before routes are installed. The package never opens a listener, starts a file watcher or invokes the Go toolchain.

## Wrap Gin, chi or another http.Handler

When your application already has a router, wrap the router and pass the result to the existing HTTP server. For example, in a Gin service with an initialized engine named `router`, the server setup becomes

```go
handler, err := swaggerui.Wrap(router, spec)
if err != nil {
    log.Fatal(err)
}
server := &http.Server{
    Addr:              "127.0.0.1:8080",
    Handler:           handler,
    ReadHeaderTimeout: 5 * time.Second,
}
log.Fatal(server.ListenAndServe())
```

Keep just one call that starts the server. Calling `router.Run` would bypass the wrapper. `Wrap` reserves `/docs`, `/docs/` and its children, and `/openapi.json`. Other requests reach the original router unchanged. Frameworks with a different native HTTP interface need their own net/http adapter.

## Access and request controls

For documentation that should only display the contract, use `swaggerui.Mount(mux, spec, swaggerui.ReadOnly())` or `swaggerui.Wrap(router, spec, swaggerui.ReadOnly())`. This hides interactive execution in the UI. Your API still needs its own authorization checks.

Place shared authentication around the final handler to cover both the document and the UI. Middleware registered inside a wrapped router only sees requests forwarded to that router. If documentation is private, check anonymous requests to both paths before deployment. Omit the integration on deployments where the contract should stay private to the build.

The UI loads the spec using a relative URL, disables the remote validator and ignores query-string configuration. Its content policy restricts requests to the same origin. Use same-origin server URLs for interactive calls. Behind a reverse proxy, forward both documentation paths and the API, then check the public base path in the contract.

## Keep the document current

The package validates a snapshot once at startup. JSON bytes are preserved. YAML input is converted to JSON for `/openapi.json`. When using the Go library directly, pass the bytes returned by a successful `Build(ctx)`. Runtime generation requires Go tooling and the source tree, so pre-generation is the portable option for a standalone executable.

Regenerate whenever routes or DTOs change, then rebuild the executable. In CI, check the generated document against the committed file and type-check affected clients. The standalone `gospec serve` command remains available for previewing a project without running its API. It provides a read-only Swagger UI at `/docs/`, the original document at `/spec` and a local reader at `/`.
