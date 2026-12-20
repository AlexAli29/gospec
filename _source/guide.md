@@First steps||Quick start|Go from a Go module to a validated OpenAPI document, then inspect the route that produced it.

## Install the CLI

Use Go 1.26 or newer. Run this once, from any directory. The version suffix pins the tool separately from your service.

```sh
go install github.com/AlexAli29/gospec/cmd/gospec@v0.2.0
gospec help
```

For a [prebuilt executable](/gospec/docs/install/#download-binaries) or help setting PATH, see [Installation](/gospec/docs/install/). Prefer a walkthrough first? [Watch the 95-second overview](/gospec/watch/).

## Generate a contract

Change into an existing, trusted service at its `go.mod`. Make sure its dependencies and generated files are present. Choose a new output name for your first run so you keep the existing API description.

```sh
gospec generate -strict -o candidate.json
gospec validate candidate.json
```

The first command reads typed Go source under `./...`. The second checks local document invariants. Success is quiet. Open `candidate.json` and look for `openapi`, `paths`, and `components.schemas`. The default dialect is OpenAPI 3.1.2.

> No service handy? [Run the standard library example](/gospec/docs/stdlib/) in an empty folder, or inspect the [five Gin operations in Swagger UI](/gospec/swagger/).

## Inspect a route

For the included Gin sample, the following request shows how the analyzer found the create operation and its body. Replace the filter with a path or field from your application.

```sh
gospec explain 'POST /api/v1/items'
gospec explain Create.name
```

Each record connects a decision to a symbol or source position. Compare one valid request and one invalid request with your handler. Pay particular attention to required fields, nulls and status codes.

## Serve Swagger UI in your app

[Embed Swagger UI](/gospec/docs/swaggerui/) with `swaggerui.Mount(mux, spec)` or use `swaggerui.Wrap(router, spec)` with Gin. Your application serves the UI at `/docs/` and the contract at `/openapi.json` on its existing port. Generate the document before you build the binary.

## Preview without the application

Generate YAML when reviewing a patch, or JSON for a downstream generator. The format flag controls serialization. A filename alone does not select a format.

```sh
gospec generate -strict -format yaml -o candidate.yaml
gospec serve -strict -addr 127.0.0.1:8080
```

Open the [read-only Swagger UI](http://127.0.0.1:8080/docs/) while the command runs. Visit `/spec` for the original document or `/` for the local reader. Use Ctrl+C to stop it. See [validation](/gospec/docs/swagger/) for downstream checks.

## Before merging

Check that the route list matches a trusted inventory. Compare a previous contract with [diff](/gospec/docs/diff/), compile a [typed client](/gospec/docs/orval/) and review any [diagnostics](/gospec/docs/diagnostics/). Strict mode stops on detected problems. It cannot prove that every conditional route or custom codec was understood.

@@First steps|install|Installation|Install GoSpec on Linux, macOS or Windows, verify the download and keep your application dependencies separate.
## Requirements

GoSpec uses the Go toolchain for package selection, types and compiled exports. Install Go 1.26 or newer on the analysis host even if you download a binary. The native test jobs cover Go 1.26.12 and 1.27.5. Node.js is only needed for the client examples.

```sh
go version
go env GOOS GOARCH GOPATH GOBIN
```

## Install with Go

```sh
go install github.com/AlexAli29/gospec/cmd/gospec@v0.2.0
```

When `GOBIN` is empty the default installation directory is usually the first GOPATH entry followed by `bin`. In a typical POSIX shell with a single GOPATH entry, add it for this session.

```sh
bin="$(go env GOBIN)"
if [ -z "$bin" ]; then bin="$(go env GOPATH)/bin"; fi
export PATH="$bin:$PATH"
gospec help
go version -m "$bin/gospec"
```

## Download binaries

Choose a [v0.2.0 release binary](https://github.com/AlexAli29/gospec/releases/tag/v0.2.0) for the machine that runs the analyzer. The server you are analyzing may have a different deployment target.

|Platform|Architecture|Download|
|---|---|---|
|Linux|x86-64|[gospec-linux-amd64](https://github.com/AlexAli29/gospec/releases/download/v0.2.0/gospec-linux-amd64)|
|Linux|ARM64|[gospec-linux-arm64](https://github.com/AlexAli29/gospec/releases/download/v0.2.0/gospec-linux-arm64)|
|macOS|Apple silicon|[gospec-darwin-arm64](https://github.com/AlexAli29/gospec/releases/download/v0.2.0/gospec-darwin-arm64)|
|macOS|Intel|[gospec-darwin-amd64](https://github.com/AlexAli29/gospec/releases/download/v0.2.0/gospec-darwin-amd64)|
|Windows|x86-64|[gospec-windows-amd64.exe](https://github.com/AlexAli29/gospec/releases/download/v0.2.0/gospec-windows-amd64.exe)|

Download [SHA256SUMS](https://github.com/AlexAli29/gospec/releases/download/v0.2.0/SHA256SUMS) from the same release. Check the matching line before running your file. For example, on Linux amd64, in the download directory, run

```sh
grep '  gospec-linux-amd64$' SHA256SUMS | sha256sum -c -
chmod +x gospec-linux-amd64
./gospec-linux-amd64 help
```

On macOS use `shasum -a 256` and compare the digest with the entry for your architecture. On Windows use `Get-FileHash .\gospec-windows-amd64.exe -Algorithm SHA256` in PowerShell.

## Build from a checkout

```sh
git clone --branch v0.2.0 --depth 1 https://github.com/AlexAli29/gospec.git
cd gospec
go build -o .work/gospec ./cmd/gospec
.work/gospec help
```

For library use, add `github.com/AlexAli29/gospec@v0.2.0` to a separate [tool module](/gospec/docs/library/). Installing the CLI by version leaves the target service's module requirements alone.

@@First steps|stdlib|Your first Go service|A small net/http example you can generate without any framework, server process or runtime dependency on GoSpec.
## Create the module

Start in a new folder with the CLI on PATH. This example uses the method-aware ServeMux syntax.

```sh
mkdir catalog-example
cd catalog-example
go mod init example.com/catalog
```

Save the following as `main.go`.

```go
package main

import (
    "encoding/json"
    "net/http"
)

type Product struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

// Look up a product.
func getProduct(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(Product{
        ID: r.PathValue("id"), Name: "Compass",
    })
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /products/{id}", getProduct)
    http.ListenAndServe("127.0.0.1:8081", mux)
}
```

## Run the analyzer

Leave the server stopped for this step.

```sh
gospec generate -strict -o openapi.json
gospec validate openapi.json
gospec explain 'GET /products/{id}'
```

Find `/products/{id}` under `paths`. There is one GET operation. The path parameter is required. The response uses an application/json schema that references `Product`. The struct fields become the JSON keys `id` and `name`.

## Check the wire

Run `go run .` in one terminal and send a request from another.

```sh
curl -i http://127.0.0.1:8081/products/42
```

The HTTP status should be 200. Compare the JSON body below with the generated response schema. Stop the server with Ctrl+C.

```json
{"id":"42","name":"Compass"}
```

## Try a change

Save the initial contract as a reference. In the source, change the JSON key on `ID` to `identifier`. Generate another document and compare the two.

```sh
gospec generate -strict -o changed.json
gospec diff openapi.json changed.json
```

A nonzero result is expected. The old client still reads `id`. Restore the original key before proceeding, or plan a client migration. See [Contract changes](/gospec/docs/diff/) for the exact exit statuses.

@@First steps|gin|Gin walkthrough|Trace a real Gin application from grouped routes and validation tags to generated models, five operations and an HTTP response.
## Reproduce the example

The sample is a separate Go module at [integration/gin](https://github.com/AlexAli29/gospec/tree/v0.2.0/integration/gin). It uses Gin 1.12.0 and ordinary Go declarations. From the root of a GoSpec checkout, run

```sh
go -C integration/gin mod download
gospec generate -dir integration/gin -strict -o openapi.json
gospec validate openapi.json
gospec explain -dir integration/gin 'POST /api/v1/items'
```

The command writes `openapi.json` relative to your current working directory. Inspect [the generated JSON](/gospec/assets/example/openapi.json), [YAML](/gospec/assets/example/openapi.yaml) or [Swagger UI](/gospec/swagger/).

## Follow the registration

The router first groups routes under `/api` and then `/v1`. The final GET route uses Gin's colon syntax.

```go
api := r.Group("/api", trace)
v := api.Group("/v1")
v.POST("/items", create)
v.GET("/items/:id", get)
v.GET("/items", list)
v.PATCH("/items/:id", patch)
v.DELETE("/items/:id", remove)
```

|Method|OpenAPI path|Expected results|
|---|---|---|
|GET|`/api/v1/items`|200 Page with an optional page query|
|GET|`/api/v1/items/{id}`|200 Item, 404 Problem|
|POST|`/api/v1/items`|201 Item, 400 Problem|
|PATCH|`/api/v1/items/{id}`|200 Item, 400 Problem|
|DELETE|`/api/v1/items/{id}`|204 without a response body|

## Understand required input

The request binder sees the name field and the required constraint.

```go
type Create struct {
    // Display name.
    Name string `json:"name" binding:"required"`
}
```

The emitted schema includes a string with a minimum length of one. The request body is required independently of the field.

```yaml
Create:
  type: object
  required: [name]
  properties:
    name:
      description: Display name.
      minLength: 1
      type: string
```

Read the [explanation records](/gospec/assets/example/explain.json) to trace this back to `main.go:12:2`. Switch to PATCH in the [interactive example](/gospec/examples/) to compare an optional pointer.

## Call the service

In a separate terminal from the checkout root, run `go -C integration/gin run .`. Copy its printed loopback URL into the variable below. The port is chosen at runtime.

```sh
curl -i "$BASE_URL/api/v1/items/42"
curl -i -X POST "$BASE_URL/api/v1/items" \
  -H 'Content-Type: application/json' -d '{}'
```

Expect `200` with `{"id":"42","name":"alpha"}` for the first call and `400` with `{"message":"name required"}` for the second. The response header `X-Route` echoes the actual method and request URI in this example.

@@First steps|swaggerui|Embedded Swagger UI|Ship your API, its OpenAPI document and the official Swagger UI in one Go binary. All three use the application's existing HTTP listener.

## See it running

This integration is available in **v0.2.0**. Start the [complete example](https://github.com/AlexAli29/gospec/tree/v0.2.0/examples/swaggerui) from a GoSpec checkout with Go 1.26 or newer.

```sh
git clone --branch v0.2.0 --depth 1 https://github.com/AlexAli29/gospec.git
cd gospec
go run ./examples/swaggerui
```

Open [Swagger UI on your machine](http://127.0.0.1:8080/docs/), expand `GET /hello/{name}` and choose **Try it out**. Enter `Ada` and select **Execute**. The application returns status 200 and this body.

```json
{"message":"Hello, Ada!"}
```

|Path|What the running application serves|
|---|---|
|[`/docs/`](http://127.0.0.1:8080/docs/)|Official Swagger UI 5.36.0. The scripts and stylesheet are embedded in the binary.|
|[`/openapi.json`](http://127.0.0.1:8080/openapi.json)|The OpenAPI document, also usable as input to a client generator.|
|[`/hello/Ada`](http://127.0.0.1:8080/hello/Ada)|A response from the real Go handler on the same port.|

Stop the example with Ctrl+C. If port 8080 is busy, pass `-addr 127.0.0.1:0` and use the printed URL instead. The [hosted Swagger UI sample](/gospec/swagger/) is read-only because the website serves static files.

## Add the runtime package

In your own application module install the generator and add the optional package. The CLI works independently. Only applications that want to serve the UI need this import.

```sh
go install github.com/AlexAli29/gospec/cmd/gospec@v0.2.0
go get github.com/AlexAli29/gospec/swaggerui@v0.2.0
```

Generate the initial contract **before** adding `go:embed`. Put it next to the Go file with the embed directive. For a root `main.go` and a separate package that registers the HTTP routes, run the following.

```sh
gospec generate -strict -o openapi.json ./api
gospec validate openapi.json
```

Replace `./api` with the packages containing your real routes and any helpers the analyzer needs. If all registration happens in the root package, omit the package argument and keep the generated file in source control. See [package selection](/gospec/docs/packages/).

## Mount on net/http

This example uses `example.org/catalog/api` for the application's existing route package. Substitute your own registration call. The crucial line is `swaggerui.Mount(mux, spec)` before starting the server.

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

The call validates a snapshot before it installs any routes. JSON input keeps its original bytes. YAML input becomes JSON for the browser. Invalid input returns an error. Call `Mount` once, before the server accepts requests. A conflicting registration panics just like a conflicting call to `mux.Handle`.

## Wrap Gin, chi or another HTTP handler

For a Gin engine named `router`, use the same `spec` variable and wrap the initialized engine. Pass the returned handler to the server that runs the application.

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

Keep a single server start. Calling `router.Run` would bypass the wrapper. The same pattern works with other routers that implement `http.Handler`. A framework with a different HTTP interface needs a suitable adapter.

`Wrap` reserves `/docs`, `/docs/` and its children, plus `/openapi.json`. All other requests reach the original handler unchanged. The [Gin walkthrough](/gospec/docs/gin/) shows how to generate the five-operation document used in the overview.

## Control access

For a documentation-only view, pass `swaggerui.ReadOnly()` when registering the handler.

```go
if err := swaggerui.Mount(mux, spec, swaggerui.ReadOnly()); err != nil {
    log.Fatal(err)
}
```

The wrapper accepts the same option as its third argument. Read-only mode hides the interactive execution controls. Your API must still enforce its own authentication and authorization rules.

Apply shared authentication around the final handler to protect the UI, assets and raw document. Middleware installed inside a wrapped Gin engine only receives the requests forwarded to that engine. Check unauthenticated access to both public paths before deployment. If the contract is internal, restrict access at the server or gateway, or leave the package out of the deployment.

## Deploy a single binary

This sequence works in the GoSpec checkout. The example generates the document from [the route package](https://github.com/AlexAli29/gospec/blob/v0.2.0/examples/swaggerui/api/api.go) separately from the program that embeds it. A clean build can therefore generate the contract even when the file is missing.

```sh
go generate ./examples/swaggerui
go test ./examples/swaggerui
go build -o ./greeting ./examples/swaggerui
./greeting -addr 127.0.0.1:8080
```

The test compares the checked-in JSON with a strict build of the API. For your own CI, generate and validate the contract, check the diff and build the application last. See [continuous integration](/gospec/docs/ci/). Only the resulting executable is required at runtime. The embedded setup does not start `gospec serve` or launch any background process.

## Troubleshoot the deployment

|Symptom|What to check|
|---|---|
|The build reports “no matching files found”|Generate the document first. Relative embed paths start at the Go source file's directory.|
|The UI opens but the document is missing|Visit `/openapi.json` directly. Confirm the proxy forwards both paths and uses consistent access rules.|
|The application responds but the docs return 404|Verify the HTTP server uses the wrapped handler. Check for a second server start or a conflicting route.|
|The operation has no Execute button|Expand the operation and select Try it out. Read-only mode and the standalone CLI preview disable this control.|
|A request points to another host|Use the same public origin for the UI, contract and API. Check the server URLs in the document and any proxy prefix.|
|A route still looks stale|Regenerate the contract, rebuild the binary and deploy the new build. Editing a file on disk cannot update an embedded snapshot.|

The embedded UI uses a relative document URL and same-origin requests. The remote Swagger validator and URL-based configuration overrides are disabled. To preview a project separately or validate other dialects, see [Swagger UI and validation](/gospec/docs/swagger/).


@@First steps|swagger|Swagger UI & validation|Choose a live application or a local preview and decide which checks belong in your build.

## Choose where to run it

|Goal|How to open the documentation|
|---|---|
|Send requests to a running service|Use [the embedded integration](/gospec/docs/swaggerui/) in your application and open `/docs/` on its port.|
|Review a contract without starting the service|Run `gospec serve -strict` from the Go module for a local, read-only preview.|
|Explore the example in this guide|Open the [hosted Swagger UI](/gospec/swagger/). It shows five operations from the [Gin API](/gospec/docs/gin/) without running a public demonstration server.|

## Preview your own contract

```sh
gospec serve -strict -addr 127.0.0.1:8080
```

Open [Swagger UI](http://127.0.0.1:8080/docs/) to view parameters, responses and schemas. The [local reader](http://127.0.0.1:8080/) also has search and schema navigation. The CLI builds a snapshot at startup. Keep the listener on loopback and restart after edits.

The CLI serves JSON at `/openapi.json`. The [original document](http://127.0.0.1:8080/spec) retains the format selected by `-format`, including YAML. You can load that file into an existing documentation system. Keep remote validation disabled for internal contracts.

## Validate in layers

1. Run `gospec validate openapi.json` for local invariants, operation IDs, parameters, response codes and references.
2. Run a dialect-aware validator. The release suite exercises Redocly on the four sample dialects and Swagger Parser on Swagger 2.0 and OpenAPI 3.0.4 and 3.1.2.
3. Validate known good and bad wire examples. Schema validation alone cannot tell you that a handler actually sends the described response.
4. Rebuild a real consumer. Compare the generated public names and paths as well as the JSON wire format.

@@Command line|cli|CLI reference|Seven commands, their flags and the exit codes you can use in local scripts and continuous integration.
## Commands

|Command|Behavior|
|---|---|
|`gospec generate [flags] [patterns]`|Analyze selected Go packages and write a document.|
|`gospec validate FILE`|Check one JSON or YAML document.|
|`gospec explain [flags] FILTER`|Print evidence matching an operation, field, type or source position.|
|`gospec diff OLD NEW`|Validate both inputs and print a structured change inventory.|
|`gospec watch [flags]`|Rebuild the document when watched Go inputs change.|
|`gospec serve [flags]`|Serve a read-only Swagger UI at `/docs/` and a snapshot at `/spec`.|
|`gospec init [flags]`|Write a small Go program that calls the library.|

Use `gospec COMMAND -h` for the flag descriptions. Put flags before positional arguments. The shared flag parser exposes controls that only some commands consume.

## Analysis flags

|Flag|Default|Effect|
|---|---|---|
|`-dir`|`.`|Directory used for package loading.|
|`-packages`|`./...`|Comma-separated Go package patterns. Positional patterns on generate, watch and serve take precedence.|
|`-tags`|empty|Comma-separated build tags.|
|`-tests`|false|Include Go test files in the type analysis.|
|`-timeout`|`2m`|Time allowed for one analysis or explanation.|
|`-source-bytes`|`0`|Source budget in bytes. Zero selects the default 128 MiB.|
|`-strict`|false|Reject diagnostics that indicate incomplete inference.|

## Output flags

|Flag|Default|Effect|
|---|---|---|
|`-format`|`json`|Select `json` or `yaml`.|
|`-spec`|`3.1`|Select `3.1`, `3.0`, `3.2` or `2.0`. See [dialects](/gospec/docs/dialects/).|
|`-o`|generated filename|Destination for generate and watch. Use `-` to write the document to stdout.|
|`-report`|empty|Write the analysis diagnostics as a separate JSON file during generate, watch or serve.|
|`-addr`|`127.0.0.1:8080`|Address for serve.|

With no `-o`, generate and watch write `openapi.json` or `openapi.yaml` in the current working directory. Init uses `cmd/openapi/main.go` under `-dir` unless you give it an explicit output path. It refuses to overwrite an existing file.

## Exit codes

|Code|Meaning|
|---|---|
|0|Command completed, or diff found no changes it reports.|
|1|An input, build, analysis, validation or output error occurred.|
|2|Invalid command, flag or argument usage.|
|3|Diff found changes to review.|

## Examples

```sh
gospec generate -dir ./service -tags production -strict ./cmd/api ./internal/http
gospec generate -spec 3.0 -format yaml -o api.yaml
gospec generate -report diagnostics.json -o -
gospec init -dir ./tools
```

The generated program is ordinary Go code. Review it, add the library to that module and run it explicitly. The CLI does not load or run that file as configuration.

@@Command line|packages|Packages & workspaces|Match the build context of the service so the analyzer sees the intended routes and types.
## Choose the entry points

Run in the directory containing the target module, or set `-dir`. Package patterns are interpreted in that directory. Include both the package that registers routes and any local helper packages that the analyzer needs to inspect.

```sh
gospec generate -dir services/catalog -strict \
  -packages ./cmd/server,./internal/api -o catalog.json
```

The default pattern `./...` follows Go package rules. Independent nested modules outside the selected workspace need their own invocation. If you only want one binary, avoid combining unrelated applications that register the same paths.

## Workspace selection

From the root of a `go.work` file, the default pattern expands across its listed members. Starting in a member keeps the scope there and follows the relevant local imports. Local replacements are considered during package selection.

```sh
GOWORK=off gospec generate -dir ./service -strict -o standalone.json
gospec generate -dir ./service -tags enterprise,postgres -o enterprise.json
```

Use `GOWORK=off` only to reproduce a standalone module build. A successful workspace build may rely on versions or replacements the standalone module lacks.

## Match the target

Build tags, GOOS, GOARCH and CGO_ENABLED affect which declarations exist. Make them explicit for generated files, platform handlers and deployment-specific code.

```sh
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  gospec generate -strict -tags production -o linux.json
```

GoSpec sets its subprocesses to the local toolchain with a clean GOFLAGS value. Choose the matching Go installation on PATH. It requests read-only module mode, or vendor mode when it detects a vendor manifest.

## Generated code and tests

Run your project's trusted code generators before analyzing generated servers. GoSpec does not invoke `go generate` or application initialization. Test files are excluded by default. Use `-tests` only when testing registrations that live there. GoSpec loads these files for analysis without starting the test binary.

Package analysis invokes Go build tooling and may need compiler access. For untrusted source, use a sandbox without credentials or network access and a pre-populated dependency cache.

@@Command line|diff|Contract changes|Review a real JSON field rename, interpret the exit status and catch changes that would break an existing SDK.
## Reproduce the video

Download the two snapshots from the Gin walkthrough. Both were generated by the released CLI. The second source changed the JSON tag for Item.ID from `id` to `identifier`.

```sh
curl -fsSLo before.json https://alexali29.github.io/gospec/assets/example/openapi.json
curl -fsSLo after.json https://alexali29.github.io/gospec/assets/example/after.json
gospec diff before.json after.json
```

This example intentionally exits with code 3. [Inspect the captured output](/gospec/assets/example/diff.json).

```json
{
  "Kind": "response",
  "Path": "Item",
  "Detail": "$.id no longer required (breaking), $.id removed (review SDK and wire compatibility), $.identifier now required (compatible)"
}
```

The overall rename breaks existing readers of `id` even though the new response property can be added compatibly on its own. The unchanged TypeScript consumer produced `TS2339` when recompiled against the new client.

## Interpret the result

Diff examines operations in the previous document and checks for removed operations, changed operation IDs, parameters, security, bodies and responses. It also examines previous component names and how their schemas are used in requests and responses.

|Kind|Review|
|---|---|
|request|Can an existing caller still send a valid request?|
|response|Can an existing consumer still read every response?|
|sdk|Have public method names or model names changed?|
|schema|Did a previously unreferenced component change?|

The result is a review inventory. A new operation on its own, a new unreferenced model or a purely descriptive change can be outside its scope. Code 0 does not guarantee byte-for-byte equality. Store both snapshots and use a separate text or semantic comparison for additions.

## Roll out an intentional change

1. Preserve the old JSON key when only the Go field name is changing.
2. When the wire format must change, plan compatibility with callers. Review requiredness, null and error responses in each direction.
3. Compile the same client application against the new generated SDK and replay live examples.
4. After approval, update the reference document in the same review as the change. See the [CI workflow](/gospec/docs/ci/).

@@Command line|watch|Watch & serve|Keep the last good file during edits, and understand what the local viewer is serving.
## Watch a directory

```sh
gospec watch -dir ./service -strict -o openapi.json -report diagnostics.json
```

The watcher scans the selected directory roughly every 500 milliseconds. It hashes the names and contents of regular Go files and files whose names start with `go.`. It skips `.git` and `node_modules`. A rename, removal or content change can trigger another analysis.

A failed analysis prints a diagnostic and preserves the last good output. After correcting the source, save it again. A new input digest triggers the next build. A dependency outside the watched directory, a changed environment variable or a transient error without an input change may require a restart.

## Serve a snapshot

```sh
gospec serve -strict -addr 127.0.0.1:8080
```

Visit `/docs/` for read-only Swagger UI, `/` for the local reader, `/openapi.json` for JSON and `/spec` for the original document. For interactive requests use the [one-process integration](/gospec/docs/swaggerui/). The server generates once. It does not automatically reload the file produced by a separate watch process. Stop with Ctrl+C. To use continuous updates with another viewer, point a local static server at the watched file and reload that viewer.

## Avoid accidental exposure

Generated contracts can contain internal route names, model names, source descriptions and examples. Review the document before sharing. Keep the development viewer bound to loopback. The built-in server does not provide your application's authentication layer.


@@Go library|library|Go library|Use a separate Go program when a service needs its own schema conventions, adapters or operation names.
## Keep the tool separate

Run these commands at the root of a service with an existing Go module. A nested tools module gives the generator a separate dependency graph. If you use a workspace, check whether it includes the tools module.

```sh
mkdir -p tools/openapi
cd tools/openapi
go mod init example.com/catalog/openapi
go get github.com/AlexAli29/gospec@v0.2.0
```

## Build a document

Save this complete program in `tools/openapi/main.go`. With the working directory set to `tools/openapi`, the service root is two levels up.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/AlexAli29/gospec"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
    defer cancel()

    b := gospec.New().
        Dir("../..").
        Title("Catalog").
        Version("1.0.0").
        Dialect("3.1.2").
        Strict(true)

    data, issues, err := b.Build(ctx)
    for _, issue := range issues {
        fmt.Fprintln(os.Stderr, issue.Code, issue.Source, issue.Message)
    }
    if err != nil {
        log.Fatal(err)
    }
    if err := gospec.WriteAtomic(ctx, "../../openapi.json", data); err != nil {
        log.Fatal(err)
    }
}
```

```sh
go mod tidy
go run .
gospec validate ../../openapi.json
```

Use `Version` for the version of your API. Use `Dialect` for the OpenAPI version. Setting the tool directory with `Dir` changes where packages are loaded. The output path is still relative to the process working directory.

## Choose an output

|API|Use it when|
|---|---|
|`Build(ctx)`|You want the bytes and diagnostics before deciding to write anything.|
|`Output(path).Generate(ctx)`|You want an atomic file replacement after a successful build.|
|`Writer(w).Generate(ctx)`|You want to write to an io.Writer. It takes priority over Output. A failed writer can expose partial output.|
|`Explain(ctx, match)`|You want a filtered list of evidence records.|
|`gospec.Decode(data)`|You need the decoded document object.|
|`gospec.Validate(data)`|You want the same local structural checks as the CLI.|
|`gospec.Diff(old, next)`|You need typed changes with Kind, Path and Detail fields.|

## Configuration lifetime

Builder methods configure the same builder. Create a fresh one for each independent policy. Finish configuration before concurrent use and make callbacks concurrency safe. Use a deadline when analyzing large modules. Reusing a [Cache](/gospec/docs/performance/) is optional.

See the [complete external Go example](https://github.com/AlexAli29/gospec/blob/v0.2.0/examples/tool/main.go) for a field rule, an operation rule, a document plugin and an adapter in a single program.

@@Go library|models|Models & nullability|Distinguish a missing JSON key from a present null, then encode those differences in Go and TypeScript.
## Three states of one field

In the Gin example, the PATCH body contains a pointer. A client can omit the property, send null, or send a string. The server may handle two of those states the same way.

```go
type Patch struct {
    Name *string `json:"name,omitempty"`
}
```

```ts
export interface Patch {
  name?: string | null;
}
```

|JSON input|What the client sends|Fresh Go value|
|---|---|---|
|`{}`|Field absent|nil|
|`{"name":null}`|Explicit null|nil|
|`{"name":""}`|Present empty string|Pointer to an empty string|
|`{"name":"oak"}`|Present value|Pointer to oak|

The `?` controls presence. The union controls nullability. A fresh Go pointer cannot distinguish omitted from explicit null after ordinary decoding. If the distinction matters, test a presence-aware wrapper and describe its actual wire format.

## Set directional defaults

Response fields are required by default subject to omission rules. Request fields start optional unless validation or policy adds a requirement. Configure each direction independently.

```go
b.Requests(
    gospec.RequiredByDefault(false),
    gospec.NullablePointers(true),
).Responses(
    gospec.RequiredByDefault(true),
    gospec.RespectOmitEmpty(true),
    gospec.RespectOmitZero(true),
    gospec.NullablePointers(true),
    gospec.NullableSlices(true),
    gospec.NullableMaps(true),
)
```

Explicit booleans replace inherited defaults. Later options in the same direction take precedence. The request body's own required flag is separate from the required properties inside it.

## Slices, maps and pointers

A nil slice often becomes `null` under encoding/json. An initialized empty slice becomes `[]`. With `omitempty` the key may be absent altogether. Setting `NullableSlices(false)` cannot turn a nil Go value into a JSON array. Initialize the slice on every response path before requiring an array.

GoSpec can report `WIRE_NULL` for a known zero value that conflicts with an override. An indirectly constructed value still needs a runtime assertion. Repeat the test for maps, nested fields and pointer chains.

## Embedded fields and recursion

Field selection accounts for exported visibility, depth, JSON tags and equal-depth ambiguity. An outer field can hide an embedded field of a different type. Nil embedded pointers can also make a promoted key disappear. Check a zero instance and a populated instance.

A named recursive model refers back to its own component. Generic instantiations and separate input and output uses may need different components. Inspect the [recursive groups example](https://github.com/AlexAli29/gospec/tree/v0.2.0/examples/groups) with and without its archive build tag.

```sh
go -C examples/group-tool run . > groups.json
go -C examples/group-tool run . -tags archive > groups-archive.json
gospec validate groups-archive.json
```

@@Go library|validation|Validation tags & codecs|Identify what a binding tag contributes, and supply a reviewed schema for types with custom JSON representations.
## Read validation tags

The default input tag keys are `binding` and `validate`. Replace the list with `ValidationTags`. The analyzer interprets supported constraints on the request, independently of response serialization.

```go
type CreateProduct struct {
    Name  string   `json:"name" binding:"required,min=2,max=80"`
    Mode  string   `json:"mode" validate:"omitempty,oneof=draft live"`
    Items []string `json:"items" validate:"min=1,dive,required"`
}
```

|Tag|Review in the emitted schema|
|---|---|
|`required`|Presence and nullability. On a string, also check the minimum length.|
|`min`, `max`, `len`|String length, collection size or numeric bounds according to the type.|
|`gte`, `lte`, `gt`, `lt`|Inclusive or exclusive limits. Validate the endpoints themselves.|
|`oneof`|An enum of recognized literal choices.|
|`email`, `uuid`, `uri`|A format annotation that a consumer may enforce differently.|
|`dive`, `keys`, `endkeys`|Constraints on nested values or map keys.|

A Go validator can reject a zero value that is present in JSON. A custom cross-field check may have no equivalent simple schema. Compare the binder, validator and actual response on the same inputs.

## Override a wire representation

A type that implements a custom marshaler may have a wire shape unrelated to its struct fields. Describe it only after checking real samples. This example assumes a decimal amount is serialized as a string.

```go
b.WireType(
    gospec.Selector{Package: "example.com/catalog/money", Name: "Amount"},
    gospec.Object{
        "type": "string",
        "pattern": `^-?[0-9]+([.][0-9]{2})?$`,
        "example": "12.50",
    },
)
```

Use a package and declared type name, without a receiver. The builder stores a JSON copy of the schema. Duplicate or invalid mappings cause a build error. If a callback changes the output further, validate the final document separately.

## Keep opaque data honest

The codec suite includes JSON implementations, YAML, XML, MessagePack, protobuf and protojson. Binary protobuf and arbitrary streams need the actual media type and representation. A successful JSON example says nothing about the byte encoding of the same Go type in another codec. See [the codec fixtures](https://github.com/AlexAli29/gospec/tree/v0.2.0/testdata/codecs) and [the test report](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/verification.md).

@@Go library|identity|Stable SDK names|Preserve public component names across package moves and protect existing imports when two Go models share a short name.
## Reserve a public name

When two packages expose the same short type name, choose their public identities explicitly. Use the Go import path, including any major version suffix.

```go
b.Alias("example.org/groups/models", "ProductGroup", "ProductGroup").
    Alias("example.org/groups/archive", "ProductGroup", "ArchivedGroup")
```

`Naming(gospec.QualifiedNames)` selects qualified names with deterministic suffixes. Changing a naming strategy in an established API can rename generated types. Compare the consumer before adopting it.

## Move a DTO

An identity can list the old and new selectors for a single model. Keep only one declaration active in any particular build.

```go
b.Identities(gospec.Identity{
    ID: "product-group.v1",
    Name: "ProductGroup",
    Symbols: []gospec.Selector{
        {Package: "example.org/api/models", Name: "ProductGroup"},
        {Package: "example.org/contracts/groups", Name: "ProductGroup"},
    },
})
```

Empty identity IDs, colliding public names and selectors assigned to more than one identity are errors. Do not alias a symbol already reserved by an identity.

## Preserve an operation ID

Clients often name their functions after the operation ID. Explicitly set a reviewed ID for a public endpoint with a long-lived SDK.

```go
b.Operations(gospec.OperationRule{
    Name: "catalog item lookup",
    Apply: func(ctx context.Context, op *gospec.Operation) error {
        if op.Method == "GET" && op.Path == "/api/v1/items/{id}" {
            op.Definition["operationId"] = "getCatalogItem"
        }
        return nil
    },
})
```

GoSpec disambiguates distinct paths that normalize to the same name. Duplicate registrations of the same method and path are errors. After a package move, compare imports, exported types and client call signatures. For hooks also check the query key. The [compatibility tests](https://github.com/AlexAli29/gospec/blob/v0.2.0/scripts/evolution.py) use the same consumer across 22 profiles.

@@Go library|adapters|Custom routers|Teach GoSpec what a routing helper does by matching a Go declaration and identifying its arguments.
## Start with discovery

Run once with a diagnostic report. Check whether ordinary traversal already finds every operation in the wrapper. Add a selector if a route is unresolved or a library call needs explicit semantics.

```sh
gospec generate -o candidate.json -report issues.json
gospec explain '/items'
```

Selectors match the declaration package, receiver base type and symbol name. The name can be unexported. An import alias in the calling package is irrelevant.

## Map a registration

For a method `func (r *Registry) Add(handler http.HandlerFunc, path string)` that always registers GET, the handler is argument zero and the path argument one. The receiver is excluded.

```go
sel := gospec.Selector{
    Package: "example.org/app/transport",
    Receiver: "Registry",
    Name: "Add",
}
b.Adapters(gospec.Adapter{
    Symbol: sel, Action: gospec.Register,
    Method: "GET", Path: 1, Handler: 0,
})
```

For `Mount(handler, options, method, path)` use an explicit argument position instead of a fixed method. Use `Argument(0)` when the method itself is the first argument.

```go
b.Adapters(gospec.Adapter{
    Symbol: gospec.Selector{
        Package: "example.org/transport", Name: "Mount",
    },
    Action: gospec.Register,
    MethodArg: gospec.Argument(2), Path: 3, Handler: 0,
})
```

## Action reference

|Action|Important fields|
|---|---|
|`Register`|Set Method or MethodArg, plus Path and Handler.|
|`Group`|Path selects the group prefix.|
|`Bind`|Body selects the target input. Media describes its wire encoding.|
|`Getter`|Path selects the parameter name. In accepts query, path, header or cookie.|
|`Respond`|Body selects the payload. Code selects a status argument or Status supplies a fixed code.|
|`Wrap`|Handler selects the wrapped function.|
|`Authorize`|Security describes credential alternatives. See [authorization](/gospec/docs/security/).|

Indexes start at zero after the receiver. Explicit variadic arguments have separate positions. Handler -1 selects the final expanded argument. A method value carries its receiver. Invalid media types, fixed status codes and selector configurations can fail before package analysis. Out-of-range arguments on matched calls produce `ADAPTER`.

## Verify both paths

Compare discovery with a second builder that registers the same adapter and then calls `WithoutAdapters(sel)`. Ordinary traversal remains enabled. Try a deliberately dynamic route and confirm that it reports a diagnostic instead of fabricating a path. Compare the operation set with a [trusted runtime inventory](/gospec/docs/observe/).

For an accessible named type use `gospec.TypeOf[MyType]()`. For a method expression use `gospec.Method[*Registry]("Add", (*Registry).Add)`. The method helper checks signatures. It cannot prove the identity of two different functions that have the same signature.

@@Go library|extensions|Rules & plugins|Choose the smallest extension point that can express your API policy and keep changes auditable.
## Pick the right stage

|Extension|Runs when|Typical change|
|---|---|---|
|Adapter|During HTTP analysis|Describe a custom request binder.|
|Rule|During schema construction|Set a field description or constraint.|
|OperationRule|Before dialect conversion|Set a public operation ID or tags.|
|Plugin|After dialect conversion|Add a reviewed document-level extension.|

## Configure a field

```go
b.Rules(gospec.Rule{
    Name: "display name",
    Type: "Create",
    Field: "Name",
    Apply: func(ctx context.Context, f *gospec.Field) error {
        if f.Input && f.Operation == "POST /api/v1/items" {
            f.Description = "Display name shown in the catalog."
        }
        return nil
    },
})
```

Rule filters are optional. A Field filter uses the Go field name. Inside the callback, `f.Name` is the wire name. Inspect `Original` for the original required and nullable decisions, `Chain` for enclosing types, `Tag` for declared tags and `Source` for the source position. `Schema` contains the current schema object.

Rules apply from broad to specific. The priorities are general, package, type, operation and field. Within a priority, registration order wins. Use the smallest applicable scope when a shared DTO serves several endpoints.

## Edit the final document

```go
b.Plugins(gospec.Plugin{
    Name: "service ownership",
    Apply: func(ctx context.Context, doc gospec.Object) error {
        doc["x-owner"] = "catalog"
        return nil
    },
})
```

A plugin receives the converted dialect. A plugin targeting OpenAPI 3 components must account for Swagger 2 definitions separately. GoSpec checks local invariants after plugins. Run an independent validator for keywords or third-party extensions.

## Handle errors safely

Return an error to reject generation. Do not put credentials, personal data or raw requests in that error. A panic from a named callback aborts generation. Pass the same context to nested work to preserve cancellation and recursion guards. Builders with field rules, operation rules and document plugins bypass the result cache.

@@Go library|security|Authentication|Describe reviewed middleware requirements, including alternatives, and verify what anonymous requests actually receive.
## Look for uncertainty

An HTTP 401 or 403 alone cannot identify a bearer scheme or prove that an operation is public. Review `SECURITY` diagnostics and the `x-gospec-security` marker. Check the group registration, middleware order and any routes that opt out.

## Describe alternatives

The following adapter describes middleware that accepts either an HTTP bearer token or a session cookie. Match the actual package and symbol in your application.

```go
b.Adapters(gospec.Adapter{
    Symbol: gospec.Selector{
        Package: "example.org/routes", Name: "protect",
    },
    Action: gospec.Authorize,
    Security: []gospec.Requirement{
        {{
            ID: "Token",
            Definition: gospec.Object{
                "type": "http", "scheme": "bearer",
            },
        }},
        {{
            ID: "Session",
            Definition: gospec.Object{
                "type": "apiKey", "in": "cookie", "name": "session",
            },
        }},
    },
})
```

Each requirement is a conjunction. Put two credentials in one requirement if both are necessary. Separate requirements mean alternatives. An empty requirement explicitly allows anonymous access. `Scopes` belong to the credential requirement. Store definitions and names only.

## Test the boundary

Exercise a public route, a missing credential, an invalid credential and an authorized request in a trusted integration environment. Verify status, documented response shape and headers. If a route was intended to be public, test it inside the protected group too. These are independent assertions about the real application. Documentation settings cannot enforce access.

See [the access fixtures](https://github.com/AlexAli29/gospec/tree/v0.2.0/testdata/access) and [security tests](https://github.com/AlexAli29/gospec/blob/v0.2.0/security_test.go).

@@Go library|observe|Runtime inventory|Compare three sets of operations in a trusted test: registered routes, static analysis and requests that were actually made.
## Wrap a registered template

The optional observe package records the request method, supplied route template and response status. Use it in a trusted integration test. Give it the route template instead of a raw URL or customer identifier.

```go
package catalog

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/AlexAli29/gospec/observe"
)

func TestInventory(t *testing.T) {
    var inv observe.Inventory
    h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusNoContent)
    })
    req := httptest.NewRequest("DELETE", "/items/42", nil)
    inv.Handler("/items/{id}", h).ServeHTTP(httptest.NewRecorder(), req)

    registered := []string{"DELETE /items/{id}"}
    static := []string{"DELETE /items/{id}"}
    delta := inv.Compare(registered, static)
    if len(delta.Missed)+len(delta.Extra)+len(delta.Uncalled) != 0 {
        t.Fatal(delta)
    }
}
```

This small example supplies both inventories directly. In your test, obtain one set from the router's own route list and the other from the generated document. Normalize both to the same method and path syntax first.

## Read the comparison

|Field|Meaning|
|---|---|
|`Missed`|Registered but missing from static analysis.|
|`Extra`|Present in the static output but absent from the supplied registry.|
|`Uncalled`|Registered but never observed by this inventory.|

`Events()` returns a copy of the recorded metadata. A single observed 200 does not prove the absence of a 404. Exercise error paths separately. Use a fresh inventory per independent test to keep the event list bounded.


@@Integration|frameworks|Go frameworks|Find the registration style closest to your service, then compare it with a runnable versioned example.
## Pick a reference

The [compatibility table](/gospec/compatibility/) links to 44 server configurations. These include different versions of the same router and several combinations with middleware. Use the module path and observed version to choose a starting point.

|Registration family|Examples in the release suite|Inspect first|
|---|---|---|
|Standard library|Classic and method-aware ServeMux, nested mux, Handler, HandlerFunc, ServeHTTP, manual dispatch|Method checks and where a path prefix is added or removed|
|HTTP routers|chi, Gorilla Mux, HttpRouter, BunRouter, Goji, Ozzo|Groups, mounts, path templates and middleware order|
|Frameworks|Gin, Echo v4 and v5, Fiber v2 and v3, Iris, Beego, Buffalo, go-restful|Context binding, request validation, JSON helpers and errors|
|Fast HTTP|fasthttp, fasthttp/router|Dispatch and response construction|
|Service layers|Go kit, Kratos, go-zero|Registration in the transport layer and return types in the endpoint layer|
|Generated and typed routes|Huma with Gin or chi, Goa, oapi-codegen with Gin or chi, ogen, go-swagger, gRPC-Gateway|Current generated sources, typed responses and HTTP bindings|
|Other combinations|Gorilla handlers, chi with httprate, custom HTTP and fasthttp routers, a registry, dual dispatch and an external transport|Adapter declarations, wrappers and actual route inventory|

A supported example shows which code patterns worked at the recorded version. Check custom binders, error handlers and route tables separately. A plain method-independent registration may have no recoverable HTTP verb.

## Try a different stack

From the GoSpec v0.2.0 checkout, choose one of the directories above the example's `go.mod`. Here the reference application uses Echo v5.

```sh
go -C integration/echo5 mod download
gospec generate -dir integration/echo5 -strict -o echo.json
gospec validate echo.json
gospec explain -dir integration/echo5 'GET /api/v1/items/:id'
```

The explanation uses Echo's original `:id` syntax. The document uses `{id}`. For comparison, try [Fiber v3](https://github.com/AlexAli29/gospec/tree/v0.2.0/integration/fiber3), [chi](https://github.com/AlexAli29/gospec/tree/v0.2.0/integration/chi) or [gRPC-Gateway](https://github.com/AlexAli29/gospec/tree/v0.2.0/integration/gateway). Inspect the source before copying a package pattern to your service.

## Review one real endpoint

1. Locate the function that installs the route. Include the packages that provide its helpers.
2. Trace the final prefix, HTTP verb and path variables with `explain`. Compare them with the public URL behind your reverse proxy.
3. Exercise success, malformed input, missing credentials and one application error. Inspect the actual headers and bodies.
4. Compare the registered operations with the [runtime inventory](/gospec/docs/observe/). Describe unresolved application functions with a [symbol adapter](/gospec/docs/adapters/).

@@Integration|dialects|OpenAPI versions|Choose a document dialect for the generator or validator that will consume the result.
## Select a version

The CLI flag selects the language of the document. The API's own release number lives in `info.version`, configured by `Builder.Version`. JSON and YAML are two serializations of the selected language.

|CLI|Document|Scope|
|---|---|---|
|`-spec 3.1`|OpenAPI 3.1.2|Default. Preserves explicit null branches and directional components.|
|`-spec 3.2`|OpenAPI 3.2.1|Common operation subset. Check any feature specific to 3.2 independently.|
|`-spec 3.0`|OpenAPI 3.0.4|Simple nullable values, bounds and base64. Complex null unions may fail conversion.|
|`-spec 2.0`|Swagger 2.0|Basic body, parameters and responses. Mixed media by status or nullable unions can prevent a faithful export.|

```sh
gospec generate -strict -spec 3.1 -o api-31.json
gospec generate -strict -spec 3.0 -format yaml -o api-30.yaml
gospec validate api-31.json
gospec validate api-30.yaml
```

## Inspect a nullable value

The Gin patch input permits omission of `name`. When the key is present the value can be a string or null. The simplified 3.1 schema below describes the value. The enclosing object's required list determines presence.

```yaml
name:
  anyOf:
    - type: string
    - type: "null"
```

A corresponding simple 3.0 value uses a nullable flag.

```yaml
name:
  type: string
  nullable: true
```

Test three requests against the real application, `{}`, `{"name":null}` and `{"name":"alpha"}`. A plain pointer field can decode the first two to the same Go value even when the schema distinguishes the two inputs.

## When conversion fails

All 44 common APIs contain nullable models. The release checks required explicit rejection of their Swagger 2.0 exports. A separate representable Swagger 2.0 sample passed. Keep a generated 3.1 source of truth and review any legacy projection with the consumers that still need it.

The RTK Query and NSwag examples use 3.0.4. The other 20 profiles in this matrix use 3.1.2. Test the actual client and the selected dialect together. A version label alone cannot verify the generated types. See [Swagger UI and validation](/gospec/docs/swagger/).

@@Integration|orval|TypeScript with Orval|Reproduce the overview by generating a Fetch client, calling the Gin service and watching the compiler catch a removed field.
## Start the sample server

Use a GoSpec v0.2.0 checkout, the installed CLI, Node.js 24 or 26 and npm. In one terminal, run the server and keep it open.

```sh
go -C integration/gin mod download
go -C integration/gin run .
```

It prints a URL beginning with `http://127.0.0.1:` and a random port. In a second terminal at the checkout root, generate the document. Use a new working directory for the client.

```sh
mkdir item-client
gospec generate -strict -dir integration/gin -o item-client/openapi.json
cd item-client
npm init -y
npm install --save-dev --save-exact orval@8.54.0 typescript@5.9.3
```

## Configure the generator

Save the following as `orval.config.mjs`. Set `BASE_URL` to the address the server printed, without a trailing slash. The URL is captured when the client is generated. Regenerate after the development server changes its port.

```js
if (!process.env.BASE_URL) throw new Error("Set BASE_URL first")

export default {
  api: {
    input: "./openapi.json",
    output: {
      target: "./client.ts",
      client: "fetch",
      mode: "single",
      baseUrl: process.env.BASE_URL
    }
  }
}
```

In Bash, the following prompt lets you paste the URL directly.

```sh
read -r -p 'Server URL: ' BASE_URL
export BASE_URL
npx --no-install orval --config orval.config.mjs
```

## Call a typed endpoint

Save this consumer as `app.ts`. The status check narrows the response to the success shape before reading `id`. The 404 response has a separate Problem body.

```ts
import { getApiV1ItemsId } from "./client.js"

async function readItem() {
  const result = await getApiV1ItemsId("42")
  if (result.status === 200) {
    console.log(result.status, result.data.id, result.data.name)
  } else {
    console.error(result.status, result.data.message)
  }
}

readItem()
```

```sh
npx --no-install tsc --strict --target ES2022 --module commonjs \
  --noEmitOnError app.ts
node app.js
```

Expect `200 42 alpha`. Try a different ID to obtain `404 missing`. Keep the generated file separate from application code so regeneration does not overwrite your changes.

## Reproduce the type error

Keep `app.ts` unchanged. Download the [second document](/gospec/assets/example/after.json), where the response key became `identifier`. Compare it with the first document. The expected exit status is 3.

```sh
curl -fsSLo renamed.json https://alexali29.github.io/gospec/assets/example/after.json
gospec diff openapi.json renamed.json
```

In the config, change `input` to `"./renamed.json"`, then generate and type-check again.

```sh
npx --no-install orval --config orval.config.mjs
npx --no-install tsc --strict --target ES2022 --module commonjs \
  --noEmit app.ts
```

The compiler reports `TS2339` because `id` is missing from `Item`. The server in this exercise still speaks the original contract. Restore the original input, regenerate and compile again before making another request. In a real migration, keep the old key available until deployed clients can use its replacement.

## Adapt it to your project

Commit the lockfile and generator configuration. In CI run `npm ci`, regenerate from the checked contract and type-check the application. For caching libraries, also verify the generated hook names, parameter order, query keys and invalidation behavior. Compare [other client profiles](/gospec/compatibility/?client=F02) and the [recursive React Query example](https://github.com/AlexAli29/gospec/blob/v0.2.0/integration/sdk/groups.mjs).

@@Integration|transport|Browser clients & files|Check what crosses the network when a generated client sends parameters, credentials, uploads, ranges and cancellation.
## Follow a request in the browser

A successful compilation checks the consumer's use of the generated types. Send the request to a real handler to check serialization. The [Axios example](https://github.com/AlexAli29/gospec/blob/v0.2.0/docs/axios.md) starts the test server and a production Vite build on separate loopback origins.

|Case|What to assert|
|---|---|
|Repeated query|Preserve order, empty values, Unicode, literal plus and slash. Inspect the raw request URI as well as parsed values.|
|Credentials|Confirm the intended scheme is used. Check a request without the credential and inspect the browser preflight.|
|Multipart|Send two files and an ordinary field. Confirm the actual file count and part names. Let the browser set the multipart boundary.|
|Ranges|Request bytes 1 through 2. Expect status 206 and exactly those two bytes. Check the response headers visible through CORS.|
|Cancellation|Abort after the server starts handling the request. Confirm both client cancellation and server-side context cancellation.|

## Check parameter serialization

The browser fixture passes five labels. Spaces use `+` in this particular client. The literal plus sign must survive as data.

```ts
const result = await api.getRecords(["a b", "+", "/", "я", ""])
console.log(result.status, result.data.count)
```

```text
GET /records?label=a+b&label=%2B&label=%2F&label=%D1%8F&label=
```

The expected count is five. A single comma-separated value describes a different request. Check arrays, separators and percent encoding whenever changing a generator or its template.

## Inspect a download

The browser profile uses a Blob mapping and sets the runtime response type. Both matter. Check the actual bytes before passing the file to a user.

```ts
const download = await api.getDownload(
  "bytes=1-2", undefined, undefined, undefined,
  undefined, undefined, { responseType: "blob" }
)
const bytes = new Uint8Array(await download.data.arrayBuffer())
console.log(download.status, [...bytes])
```

Here `api` is the configured Axios DefaultApi from the linked example. This call should return `206` and `[1, 2]`. The example uses a reviewed template to avoid unsafe casts in generated multipart code. Inspect template changes when upgrading OpenAPI Generator.

## Streams and cancellation

GoSpec can describe a stream as a string with `x-gospec-stream` metadata. Check message framing, flush behavior, partial reads, disconnects and retry rules separately. An OpenAPI response schema cannot predict whether your proxy buffers data. Keep an integration test that observes a canceled request on both sides. The [browser test source](https://github.com/AlexAli29/gospec/blob/v0.2.0/integration/sdk/extended/transfers.mjs) is a starting point.


@@Integration|migration|Migrating from Swaggo|Move one service at a time, keep the published API available and preserve consumer behavior during the switch.
## Keep a baseline

Save the exact document and generator configuration that current consumers use. Record the build tags, public base path, hosts, security schemes, generated client version and any manual edits. Pick an endpoint with an input DTO, an error response and authentication. Start there before converting the rest of the application.

Keep Swaggo generation working while evaluating GoSpec. Existing Swaggo directives do not configure GoSpec. The analyzer follows typed registrations, Go fields, normal source comments, codec behavior it recognizes and selected validation tags.

## Generate a candidate

```sh
gospec generate -strict -report analysis.json -o candidate.json
gospec validate candidate.json
gospec explain 'POST /api/v1/items'
```

Use a filter from your own route table. Keep the old document and candidate at separate paths. For an existing Swagger 2.0 deployment, compare the behavior of the clients across the two dialects. A text diff between Swagger 2.0 and OpenAPI 3.1 includes a large amount of structural noise.

## Map existing decisions

|Existing behavior|Review in GoSpec|
|---|---|
|Router annotation|Match the handler registration and final method, path and prefix. Check generated route files.|
|Parameter annotation|Review how the handler reads path, query, header and cookie values. Test empty and repeated parameters.|
|Request body|Verify binding, media type, required body, required properties and nullability separately.|
|Response annotation|Check every final status, headers and error envelope. Exercise middleware errors and 204 responses.|
|Security annotation|Supply a reviewed [authorization rule](/gospec/docs/security/) and test the endpoint.|
|Custom schema name or ID|Use [identities](/gospec/docs/identity/), aliases and an operation rule to preserve imports.|
|Document metadata|Set `Title` and `Version` in a tool module. Apply reviewed document-wide changes in a [plugin](/gospec/docs/extensions/).|

## Switch consumers safely

Compare a trusted route inventory with the candidate. Generate the SDK into a new directory using a pinned generator. Compile the existing application without editing its imports first. Run integration tests for valid calls, denied access and malformed requests. List intentional incompatibilities and the consumers that need an update.

Once consumers have migrated, change the published document path and CI configuration together. Keep the previous document and client available for rollback. Remove obsolete annotations only after the application no longer depends on them.

@@Integration|ci|GitHub Actions|Check a committed contract against the Go source on every pull request, and make intentional changes easy to review.
## Commit the initial contract

This example assumes one trusted Go module at the repository root and a checked-in file called `openapi.json`. Generate the baseline with your production build tags and review it before committing it. Run the same command in CI.

```sh
gospec generate -strict -o openapi.json
gospec validate openapi.json
```

## Add a consistency check

Save the following as `.github/workflows/contract.yml`. Run this example on an isolated GitHub-hosted runner. Keep secrets out of workflows that analyze untrusted changes. Adapt the Go version, package selections and code generation steps to the target application.

```yaml
name: API contract
on: [pull_request]
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@v7.1.0
        with:
          go-version: '1.27.5'
      - name: Generate and compare
        shell: bash
        run: |
          set -euo pipefail
          go install github.com/AlexAli29/gospec/cmd/gospec@v0.2.0
          go mod download
          gospec generate -strict -report diagnostics.json -o candidate.json
          gospec validate candidate.json
          code=0
          gospec diff openapi.json candidate.json || code=$?
          case "$code" in
            0) ;;
            3) echo "Review API changes and update openapi.json"; exit 3 ;;
            *) exit "$code" ;;
          esac
          diff -u openapi.json candidate.json
```

The final text comparison also catches new routes, descriptions and formatting changes. Use the same serialization format and line endings for both files. This example enforces a policy that the checked-in file must match the source exactly.

## Review changes against the base branch

A contributor can change both Go code and `openapi.json` in one pull request. The consistency job then passes. To see what changes for existing clients, compare the candidate to the contract from the base revision as well.

For that separate check, configure checkout with `fetch-depth: 0` so that the base revision is available. Add this step after generation in the pull request workflow.

```yaml
      - name: Compare with the base contract
        env:
          BASE_SHA: ${{ github.event.pull_request.base.sha }}
        shell: bash
        run: |
          set -euo pipefail
          git show "$BASE_SHA:openapi.json" > baseline.json
          gospec diff baseline.json candidate.json
```

This stricter policy blocks every reported change. Decide how your maintainers will approve intentional changes before making it a required check. Treat invalid inputs and analysis failures as errors. Review additions in the pull request diff even when the command exits 0.

## Check the downstream build

Point the pinned client generator at `candidate.json`. Run the consumer's type checks, tests and real HTTP examples before publishing a new SDK. The [Orval walkthrough](/gospec/docs/orval/) includes a deliberate failure that verifies the consumer really depends on the field being tested.

@@Operations|diagnostics|Diagnostics|Use a source position, an operation and a focused HTTP test to resolve an incomplete inference.
## Collect a report

```sh
gospec generate -strict -report diagnostics.json -o candidate.json
```

The CLI prints a short message to stderr. The separate report includes `Code`, `Severity`, `Source`, `Message`, `Operation` and `Recommendation` for each issue. A package loading or registration problem may have no operation yet. Use different filenames for the report and the document. Always check the exit status before reading a previous output file.

For a focused explanation, run `gospec explain` with a substring of the path, type name or source position. Use the router's original syntax. For example, the Gin registration uses `:id` where the document shows `{id}`.

## Triage common codes

|Code|Check|Next action|
|---|---|---|
|`LOAD`|Imports, missing generated files, build tags or Go version|Run `go list -deps ./...` from the same directory with the selected toolchain. Fix package loading first.|
|`EMPTY`|No selected routes|Check the entry package, build tags and any independent modules.|
|`DYNAMIC_ROUTE`, `MOUNT`, `HOST`, `HANDLER`|Method, prefix, host or handler could not be resolved|Trace the registration and compare it with the router's actual route list. Add a reviewed adapter where appropriate.|
|`ADAPTER`|Wrapper signature or argument indexes|Count arguments after the receiver. Check expanded variadic arguments.|
|`STATUS`|Dynamic HTTP response status|Exercise each status. Use a fixed response adapter only if the symbol always emits that status.|
|`SECURITY`, `MIDDLEWARE`|Incomplete access requirements|Review the chain and test missing, invalid and accepted credentials.|
|`CUSTOM_CODEC`, `XML_MAPPING`, `MEDIA`|Uncertain serialization|Capture a safe example of the actual encoding and review a wire schema.|
|`TYPE`, `VALIDATION`, `PARAMETER`|Unknown type, validation or input convention|Compare accepted and rejected examples. Add a narrow rule.|
|`WIRE_NULL`|A nil collection can violate a non-null policy|Initialize it on all response paths or admit null in the contract.|
|`IDENTITY`, `DUPLICATE_FIELD`|Conflicting model identity or JSON key|Remove conflicting declarations and check existing SDK imports.|
|`PLUGIN`|A callback failed|Review the named callback and the document before and after conversion.|
|`LIMIT`|The selected source or interpreter budget was exhausted|Narrow the packages first. Inspect the [analysis budgets](/gospec/docs/performance/) before increasing a limit.|

## A dynamic status

When a status comes from an arbitrary runtime expression, permissive generation may record a default response and emit `STATUS`. A default response covers otherwise unspecified status codes. It does not tell a client whether the intended success status is 200 or 201.

Check the final write on each branch. An informational 103 can precede the actual response. Preserve that distinction in tests. The [dynamic status test](https://github.com/AlexAli29/gospec/blob/v0.2.0/defensive_test.go) contains both cases. Run strict generation again after the change.

## Troubleshoot the environment

If Go reports a version older than the one shown by `go version`, check `GOTOOLCHAIN=local go version` and `go env GOROOT`. Automatic toolchain selection in your shell can differ from the local Go executable on PATH. Put a compatible Go installation first, then rerun the same package selection. Check workspace replacements and the vendor tree before disabling the network.


@@Operations|performance|Limits & performance|Measure a first build, repeat it with the same inputs and check that an edit invalidates the result.
## Bound the work

The CLI deadline applies to one analysis. Use a narrower package selection to reduce work before increasing limits. The source budget bounds aggregate parsed source. It does not cap total resident memory or compiler subprocesses.

```sh
gospec generate -strict -timeout 1m -source-bytes 67108864 \
  -packages ./cmd/api,./internal/http -o bounded.json
```

|Builder limit|Default when zero|Meaning|
|---|---|---|
|`Steps`|1,000,000|Interpreter step budget|
|`Depth`|40|Call traversal depth|
|`Variants`|16,384|Bound on range expansion and related branches|
|`SourceBytes`|134,217,728|Aggregate parsed Go source bytes|

Treat `LIMIT` as incomplete analysis. Exceeding the aggregate source budget discards the package set. Use a context deadline in a library integration and keep a previous successful output until the new build is valid.

## Reuse a verified result

Use one in-memory cache for repeated builds in the same process. This fragment fits inside the [Go tool example](/gospec/docs/library/) after creating the context. It uses the same imports.

```go
var cache gospec.Cache
builder := gospec.New().Dir("../..").Strict(true).
    Cache(&cache).
    Metrics(func(m gospec.Metrics) {
        fmt.Fprintln(os.Stderr, "visited", m.Visits)
    })

for i := 0; i < 2; i++ {
    data, _, err := builder.Build(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(len(data), cache.Hits())
}
```

A cache lookup still asks Go for package and dependency build identities. The cache holds one successful result and returns a copy. It checks the stored digest before reuse. An unchanged second build can increase `Hits()` without another metrics callback. Rules, operation callbacks, document plugins and explanation tracing disable reuse.

## Read the measurements

Five runs on Linux amd64 with Go 1.27.5 and a populated Go build cache gave the following medians, in milliseconds. The first build used a fresh source tree. The warm build reused the cache in process. The edit changed one field type.

|Operations|First build|Warm|After edit|
|---:|---:|---:|---:|
|100|228|63|229|
|1,000|280|63|268|
|10,000|878|73|861|

These are measurements of a synthetic service with a fixed route shape. Dependency graph size, hardware and compiler cache state can dominate the result on your project. Inspect [all samples](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/bench-samples.json) and [profiling instructions](https://github.com/AlexAli29/gospec/blob/v0.2.0/docs/budgets.md). When comparing two runs, require identical cold and warm documents and a changed output after the edit.

@@Operations|reference|Go API reference|Find the builder method or package function that controls a specific part of contract generation.
## Configure a builder

Import `github.com/AlexAli29/gospec`. Call `gospec.New()` to initialize the defaults. Configuration methods return the same builder for chaining. Use a separate builder for an independent set of rules.

|Method|Responsibility|
|---|---|
|`Dir`, `Packages`, `BuildTags`, `Tests`|Select the directory, package patterns, build constraints and test file policy.|
|`Title`, `Version`|Set document metadata. Defaults are API and 1.0.0.|
|`Dialect`, `Format`|Choose the [OpenAPI dialect](/gospec/docs/dialects/) and JSON or YAML.|
|`Strict`|Reject incomplete analysis indicated by warnings.|
|`Requests`, `Responses`|Set directional presence and nullability [policies](/gospec/docs/models/).|
|`ValidationTags`|Choose field validation tags. The initial pair is binding and validate.|
|`Naming`, `Alias`, `Identities`|Select a naming strategy, pin a public name or describe a stable identity across moves.|
|`WireType`|Attach an explicit wire schema to an exact named Go type.|
|`Adapters`, `WithoutAdapters`|Register behavior for known symbols or disable selected adapters.|
|`Rules`, `Operations`, `Plugins`|Register field decisions, operation edits and document callbacks.|
|`Limits`, `Metrics`, `Cache`|Bound work, inspect visits on a fresh analysis and enable result reuse.|
|`Writer`, `Output`|Choose the destination for Generate. A writer takes precedence over a path.|

## Analyze and inspect

|Call|Returns|
|---|---|
|`b.Build(ctx)`|Serialized bytes, diagnostic slice and error. Does not write the document.|
|`b.Generate(ctx)`|Error from analysis or writing to the configured writer or path.|
|`b.Explain(ctx, match)`|Evidence slice and error. Each decision includes Operation, Source, Subject and Decision.|
|`gospec.Decode(data)`|A document object and a parse error, if any. Use validation separately.|
|`gospec.Validate(data)`|An error when a local invariant fails.|
|`gospec.Diff(before, after)`|Changes with Kind, Path and Detail, or an error for invalid input.|
|`gospec.WriteAtomic(ctx, path, data)`|An error if an atomic file replacement fails.|

## Select options and types

Use `RequiredByDefault`, `NullablePointers`, `NullableMaps`, `NullableSlices`, `RespectOmitEmpty` and `RespectOmitZero` with either directional policy. Pass `true` or `false` explicitly when you need to override an inherited decision.

`TypeOf[T]()` builds a selector for a named type. `Method[T](name, expr)` checks the named method's signature. Two expressions with identical signatures still require a correct name. `Argument(i)` supplies a pointer for an optional argument index, including zero. See [custom routers](/gospec/docs/adapters/) and [the compiling tool](https://github.com/AlexAli29/gospec/blob/v0.2.0/examples/tool/main.go).

## Serve a verified document

The optional `github.com/AlexAli29/gospec/swaggerui` package accepts serialized JSON or YAML from `b.Build(ctx)` or an embedded file. Check the build error first.

|Call|Behavior|
|---|---|
|`swaggerui.Mount(mux, data)`|Adds the documentation routes to an existing `*http.ServeMux` and returns a validation error on invalid input.|
|`swaggerui.Wrap(router, data)`|Returns an `http.Handler` and an error. Routes outside the documentation paths go to the application unchanged.|
|`swaggerui.ReadOnly()`|Optional final argument to Mount or Wrap. Hides interactive requests in the UI.|

See [Embedded Swagger UI](/gospec/docs/swaggerui/) for complete examples, middleware placement and startup checks.

## Inspect the installed version

Inside the tool module, ask Go for the API selected by your module graph.

```sh
go list -m github.com/AlexAli29/gospec
go doc github.com/AlexAli29/gospec.Builder
go doc github.com/AlexAli29/gospec.Diagnostic
go doc github.com/AlexAli29/gospec/observe.Inventory
go doc github.com/AlexAli29/gospec/swaggerui
```

@@Operations|verification|Verification & limits|Read the release evidence, replay one client and decide what still needs verification for your own application.
## Read a matrix result

Open [Compatibility](/gospec/compatibility/) and filter the server or client list. Each server links to its Go sources. Each profile links to a Gin log. The downloadable [matrix JSON](/gospec/compatibility/matrix.json) contains all 968 records. A record pairs a server with one client configuration, its generator, document dialect, result and log path.

The common suite checks successful reads, a list with pagination, create, partial update, deletion, bad input and a missing ID. It generates the OpenAPI document, builds a fresh SDK or validator, compiles the TypeScript consumer and makes real HTTP calls. The 44 configurations include multiple versions, middleware combinations and custom transports.

## Follow the evidence

The [v0.2.0 release run](https://github.com/AlexAli29/gospec/actions/runs/50636233355) includes the one-process Swagger UI browser tests. The [downloadable matrix](/gospec/compatibility/matrix.json) comes from an independent build of that tag. The detailed wire, format, evolution and codec reports below preserve the v0.1.0 baseline for comparison.

|Evidence|What it checks|
|---|---|
|[Native jobs](https://github.com/AlexAli29/gospec/actions/runs/50636233355)|Core Go tests on Linux, macOS and Windows with two Go versions. Linux client checks with two Node versions.|
|[Wire results](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/wire.json)|572 requests over 44 servers, including Unicode, encoded queries and missing or empty patch values.|
|[Formats](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/formats.json)|132 JSON and YAML comparisons and explicit Swagger 2.0 rejection on incompatible models.|
|[Advanced profiles](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/advanced/results.json)|22 additional checks on a separate application for nested values, nullability and event variants.|
|[SDK evolution](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/evolution.json)|22 baseline consumers, 22 stable package moves and 22 intentional field removals detected.|
|[Codec pairs](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/codec-pairs.json)|1,470 cases across 275 pairs on an isolated codec fixture.|
|[Release report](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/verification.md)|Pre-publication measurements, tool versions, coverage, browser exercises and limitations.|

## Reproduce a single profile

Use a clean, trusted checkout on Linux amd64 with the documented [test prerequisites](https://github.com/AlexAli29/gospec/blob/v0.2.0/docs/testing.md). The complete toolchain downloads pinned generators and browser dependencies. The ordinary CLI installation is much smaller.

```sh
make bootstrap
make test-e2e ARGS="-id gin/F01-fetch -out .work/one-client"
```

Use a separate output directory for partial runs. Inspect the resulting matrix and log before expanding the test. For a full release reproduction install all three browser engines and their system libraries, then run the gate in a disposable checkout.

```sh
integration/sdk/node_modules/.bin/playwright install --with-deps chromium firefox webkit
ALL_BROWSERS=1 make release-check
```

The [v0.2.0 tag workflow](https://github.com/AlexAli29/gospec/actions/runs/50636233355) runs all ten jobs before completing a release. The publication step checks the five binary hashes against the [reviewed checksum list](https://github.com/AlexAli29/gospec/blob/v0.2.0/reports/v0.2.0/SHA256SUMS) before publication. Keep the earlier evidence with its original commit and tool versions. Use `go run ./cmd/matrix -fingerprint` to compare the analysis inputs.

## Set a deployment boundary

The [external project comparison](https://github.com/AlexAli29/gospec/blob/v0.1.0/reports/corpus.md) matched 15 selected operations. Some method-independent registrations remained unsupported. Reflection, runtime configuration, arbitrary codecs, generated transports, authorization and streaming all deserve application-specific checks. Start with a route inventory and replay representative requests using a known client before replacing a published document.
