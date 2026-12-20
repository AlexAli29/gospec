# Verification

Run from the repository root. Use a trusted checkout with Go, Node, npm, make and a Playwright-compatible browser installation. The complete toolchain uses Linux amd64, Bash, curl and Python 3.12 or newer. For a full build install Playwright system libraries as well. Versions for target selection are listed in [the generated plan](../PLAN.md). Module sums and the SDK lockfile pin executed dependencies.

```sh
make bootstrap
make test
make test-go
make test-dialects
integration/sdk/node_modules/.bin/playwright install chromium firefox webkit
make test-codegen
ALL_BROWSERS=1 make groups test-extra
make test-pairs
make test-advanced
make lifecycle
make licenses
make regenerate-check
python3 scripts/evolution.py
make test-e2e ARGS="-id gin/F02-react-query -out .work/single"
make test-e2e ARGS="-shard 0 -shards 2 -out .work/shard0"
make test-e2e ARGS="-shard 0 -shards 2 -out .work/shard0 -resume"
make test-e2e ARGS="-full"
FUZZ_JOBS=3 FUZZTIME=10m make test-fuzz
make bench
make verify
make build
make release-check
```

A [disconnected Go module check](offline.md) uses a downloaded database with a recorded digest. The local Chromium alternative is `CHROMIUM=/usr/bin/chromium` if installed. `make test` includes the native contract comparisons and a live Gin Fetch client. `make test-go` visits go.mod files including testdata. `make test-codegen` targets the available Gin profiles. `make test-e2e` exercises implemented server/client combinations. `-full` returns nonzero for remaining NOT_RUN cells. The matrix command records wall time and the source fingerprint, updates a JSON checkpoint after each result, and emits JUnit and Markdown when all jobs exit. Always give partial runs their own output directory. Resume reuses passing results only for matching fingerprints, platform, Go, Node and logs. Merge disjoint shards with `go run ./cmd/matrix -merge .work/shard0,.work/shard1 -out .work/merged -full`. All parts must use the same platform, tools, input fingerprint, registry and flags. Duplicates and missing evidence fail the merge. Use `-j 2` on smaller machines. The release gate accepts MATRIX_JOBS and FUZZ_JOBS to limit subprocesses. Use `make release-check RESUME=1` after an interruption that left reports/matrix.json. The SDK matrix and evolution checks validate the inputs and evidence before reuse. All other gates run again. Do not change sources during a run.

The common consumer checks successful reads, list pagination, creation, updates and deletion, plus invalid input and an unknown ID. The server's X-Route header echoes the actual method and request URI. The independent contract expectations live in internal/registry and TestNativeContracts. Two validators check the common document. TypeScript compilation uses strict mode, exact optional properties, unchecked indexed access protection and full declaration checking. React and Vue run compiled applications with generated hooks and a real QueryClient, forwarding local requests to the native fixture. The group example builds with and without the archive build tag and exercises a recursive GORM model with two packages sharing a type name.

## GitHub Actions

The [verification workflow](https://github.com/AlexAli29/gospec/actions/workflows/check.yml) runs the core suite on Ubuntu, macOS and Windows with both pinned Go versions on pushes to `main` and `codex/**`, as well as on pull requests. It also runs the Linux client checks on both pinned Node versions. The full acceptance job runs on a schedule, on manual dispatch and for version tags.

## Additional release checks

Before running the release suite again, verify the saved v0.1.0 evidence with `(cd reports && sha256sum --check --quiet evidence.sha256)`. For the v0.2.0 binaries built with Go 1.27.5, run `(cd dist && sha256sum --check ../reports/v0.2.0/SHA256SUMS)`. The publishing job compares the build with the manifest for the requested tag under `reports/<tag>/SHA256SUMS`.

### Embedded Swagger UI

Run `go test ./swaggerui ./examples/swaggerui ./cmd/gospec` to check registration, content types, validation, caching, exact regeneration and the CLI. Run `ALL_BROWSERS=1 node integration/sdk/swaggerui.mjs` after bootstrap and browser installation. It checks the bundled distribution against the npm lockfile installation, builds the example and runs it from an isolated directory without Go on PATH. Each browser executes a real request through Swagger UI and checks the live response on the same port at desktop and mobile widths. The existing local reader and the read-only Swagger UI are covered by `ALL_BROWSERS=1 node integration/sdk/documentation.mjs`. Both tests run under `make test-extra`.

The [HTTP report](../reports/wire.json) includes six additional requests per server. They exercise Unicode names, encoded query values, a zero-like query string and the difference between missing and empty PATCH values. To replay all thirteen requests per server after bootstrap, run the following from the repository root. It verifies the original harness and supplies the extra cases in memory.

```sh
python3 - <<'PY'
import hashlib, json, subprocess
from pathlib import Path

report = json.loads(Path("reports/wire.json").read_text())
script = Path("integration/sdk/wire.mjs")
data = script.read_bytes()
assert hashlib.sha256(data).hexdigest() == report["harnessSHA256"]
marker = "const checks = ["
assert data.decode().count(marker) == 1
cases = json.dumps(report["additionalCases"])
source = data.decode().replace(marker, marker + "..." + cases + ",", 1)
subprocess.run(["node", "--input-type=module"], input=source, text=True,
               cwd=script.parent, check=True)
PY
```

The [format comparison](../reports/formats.json) records independent JSON and YAML generation for every registered server. The following check uses PyYAML 6.0.4 and the standard Python JSON parser. The Swagger 2.0 control expects an explicit rejection of a nullable schema on these fixtures. The separate `make test-dialects` target exercises successful Swagger 2.0 output on a compatible fixture.

```sh
go build -o .work/gospec ./cmd/gospec
python3 - <<'PY'
import json, subprocess, tempfile, yaml
from pathlib import Path

servers = sorted(Path("integration").glob("*/main.go"))
assert len(servers) == 44
with tempfile.TemporaryDirectory() as work:
    for main in servers:
        for version in ("3.1.2", "3.0.4", "3.2.1", "2.0"):
            outputs = []
            for fmt in ("json", "yaml"):
                path = Path(work) / f"{main.parent.name}-{version}.{fmt}"
                run = subprocess.run([".work/gospec", "generate", "-strict", "-dir",
                    main.parent, "-spec", version, "-format", fmt, "-o", path],
                    capture_output=True, text=True, timeout=90)
                if version == "2.0":
                    assert run.returncode == 1 and not path.exists()
                    assert "nullable reference or union" in run.stderr
                    outputs.append(run.stderr)
                else:
                    run.check_returncode()
                    subprocess.run([".work/gospec", "validate", path], check=True)
                    parse = json.loads if fmt == "json" else yaml.safe_load
                    doc = parse(path.read_text())
                    assert doc["openapi"] == version
                    outputs.append(json.dumps(doc, sort_keys=True))
            assert outputs[0] == outputs[1], (main, version)
        print(main.parent.name, "checked")
PY
```

## Reproducing third-party behavior

The Vue Query 5.108.9 declarations fail on isMutating even without any SDK. Run the following separately. The release consumer uses 5.90.7.

```sh
cd integration/sdk/regression
npm ci --ignore-scripts
node node_modules/typescript/bin/tsc -p .
node node_modules/typescript6/bin/tsc -p .
node node_modules/typescript7/bin/tsc -p .
```

## Independent source corpus

On Linux with bubblewrap, curl, Python 3 and Go under /usr, run `bash scripts/corpus.sh`. Dependency installation uses the public Go proxy. Analysis uses read-only snapshots, a separate module cache, empty environment, no network and no CGO. Logs and generated documents stay under .work/corpus/out. See [sampling notes](../reports/corpus.md). Avoid interpreting partial output as route coverage.

## Engineering choices and sources

- [go/packages](https://pkg.go.dev/golang.org/x/tools/go/packages) supplies typed syntax, build selection and identity. A bounded interpreter tracks call-specific values, positions and payloads. [APISpec](https://github.com/ehabterra/apispec) also targets source inference. No generator output serves as the sole oracle.
- [Swaggo](https://github.com/swaggo/swag) uses annotations. [Huma](https://huma.rocks/) and [swaggest](https://github.com/swaggest/rest) couple endpoint descriptions to programmatic API definitions. GoSpec reads existing handler registrations without importing these frameworks into the CLI.
- [kin-openapi](https://github.com/getkin/kin-openapi) and [libopenapi](https://github.com/pb33f/libopenapi) provide independent OpenAPI implementations. The exercised external checks use [Swagger Parser](https://github.com/APIDevTools/swagger-parser) and [Redocly](https://github.com/Redocly/redocly-cli). Internal checks cover local invariants and do not replace schema validation.
- [OpenAPI publications](https://spec.openapis.org/oas/) provide dialect versions. [Orval](https://orval.dev/) and [openapi-fetch](https://openapi-ts.dev/openapi-fetch/) exercise SDKs. The pinned target registry records Go module and npm versions as queried on the host date. Go license labels come from pkg.go.dev and npm labels from package metadata. These labels do not certify the complete transitive license closure.

## Strict generator regressions

Run `node integration/sdk/reproduce.mjs` against a hand-written one-operation contract. It first requires the historical exact optional property diagnostics, then compiles again with the compatible configuration. The main runner never patches installed packages or emitted SDKs. Hey API uses 0.87.0 with the standalone 0.13.1 Fetch client in the SDK profiles. The Zod profile uses 0.99.0. The generator configuration and transport templates are in [generators.mjs](../integration/sdk/generators.mjs), [templates.mjs](../integration/sdk/templates.mjs) and [native.mjs](../integration/sdk/native.mjs).

The 3.0.4 profiles compare a freshly generated 3.1.2 document with the restored 3.0.4 representation before invoking RTK or NSwag. A failure to restore a field, description, status, constraint or name fails the cell. Keep both strict declaration checking and exact optional property types enabled.

## Generated servers and clients

`make regenerate-check` requires protoc 36.1 and its include files. It compares fresh output from oapi-codegen, ogen, grpc-gateway, go-swagger, Goa, sqlc and Wire. The source protocols, HTTP mapping, DSL and generated fixtures are separate. Two server template overrides correct go-swagger's deprecated UI call and oapi-codegen's capitalized error text. The Go clients are generated in an isolated temporary module from a document derived from Gin, then built against the checked module sums.

Use `python3 scripts/evolution.py F01-fetch F02-react-query` for a focused compatibility check. The unfiltered command compares all registered variants in an isolated tree. The source changes move the DTOs into a new package, reorder declarations and add an unrelated model. The expected contract stays byte-identical. The runner collects relative source paths, public exports, imports and query key declarations with the TypeScript API. An independent control renames the JSON key for Item.id and requires a consumer or model-check failure.

## Browser and matrix boundaries

`make test-extra` runs seven additional SDK consumers including Orval Angular, UI renderers, a boundary consumer, local documentation and the browser transfers application. Use ALL_BROWSERS=1 to include Firefox and WebKit for transfers and the groups example. CORS is exercised across different loopback origins. The server checks for a preflight and signals when it observes cancellation. The [independent F08 browser example](axios.md) checks Axios file and range handling on the same HTTP server. The three UI renderers use local bundles. The Redoc bundle references one decorative CDN image, which the test explicitly declines offline. Other external requests fail the test.

`make test-pairs` uses the current Go and Node installations plus Go 1.26.12 and a pinned Linux Node 24.24.0. Its report enumerates wire test cases, document hashes, participating tools and uncovered pairs for the codec fixture. The ten non-experimental codecs run on both Go lines. The v2 codec fixture requires Go 1.27. The suite requires an explicit Swagger 2 rejection for the mixed-media fixture. It keeps that negative control outside the successful dialect combinations.

## Extended generated types and runtime

Run `make test-advanced` on Linux for all 22 profiles. Use `make test-advanced PROFILES="F03-zod F05-zod F06-zod"` for a focused run. The runner builds testdata/boundaries and generates two documents through testdata/eventtool. The Go configuration declares disjoint kind enums and a discriminator over the two actual response types. The runner validates the documents, inverts the 3.0.4 nullable and byte projection and compares the result with 3.1.2. It checks both event branches and three presence states against live HTTP. Invalid recursive children and incorrect kind values must be rejected. Generated consumers check nested arrays, nullable fields, special keys, timestamps, byte strings and numbers beyond the JavaScript safe range. For hooks, this additional exercise uses the underlying generated transport. The common matrix runs the framework applications.

Use `node integration/sdk/advanced-repro.mjs` to isolate upstream behavior on small independently authored documents. The advanced profile selects [Orval reusable Zod schemas](https://github.com/orval-labs/orval/blob/master/docs/content/docs/reference/configuration/output.mdx), [Hey API dates.offset](https://heyapi.dev/docs/openapi/typescript/plugins/zod) and [Kubb stringOffset](https://kubb.dev/extensions/kubb-labs/adapter-oas/options). Fetch templates keep wire keys and absent properties. The NSwag template derives a union from named 200-response members before generation. No SDK or installed package is modified. This profile only supports local, named union members with TypeScript-safe identifiers. Review other discriminator structures independently.

## Fuzz and performance

Fuzz workers have separate temporary caches and use the seed corpus in testdata/fuzz. Short checks write to .work/fuzz. A run of at least ten minutes per target writes reports/fuzz.json. Zero observed test executions fail the gate. To reproduce the five-sample summary on Linux with a warm Go build cache, run

```sh
mkdir -p .work/bench
go build -o .work/bench/scale ./cmd/scale
for i in 1 2 3 4 5; do
  GOMAXPROCS=4 GOPROXY=off .work/bench/scale > ".work/bench/$i.json"
done
python3 scripts/bench-summary.py .work/bench/*.json
```

## Codec and binding fixtures

```sh
go -C testdata/codecs generate ./easy
go -C testdata/codecs test -v ./...
go -C testdata/validation test -v ./...
```

The codec suite exercises encoded bytes, missing values, malformed requests and recovered media types. Its successful samples do not establish codec equivalence for arbitrary DTOs. Go 1.27 includes encoding/json/v2 in this suite. The protobuf JSON sample uses a StringValue wrapper. The parser recognizes common direct Marshal-to-Write flows. The binding suite checks typed query decoding with repeated values and validation failures. An application-specific field rule remains an explicit diagnostic. Cross-field validation still needs separate contract review.

The actual matrix output and limitations are in [verification.md](../reports/verification.md).
When running in a development tree, prefer a separate output directory using
`-out .work/replay` so a reduced selection preserves the recorded reports.
The release task runs its independent gates even if an earlier one fails.
It returns a nonzero status for any failed gate.

## Negative response ordering

The legacy consumer requests an invalid create and a missing item. Both requests must have rejection handlers before either response arrives. The former loop awaited the first result while the second promise could reject unobserved. A clean run exposed this with HTTP 404. The test now waits for both checks through Promise.all and verifies the error class, status and message separately.

Run this additional regression from the repository root on Linux after bootstrap. It uses an isolated copy of the Gin fixture and creates a fresh client each time. The added latency changes response order without changing the SDK, status or body.

```sh
set -eu
repo=$PWD
work=$(mktemp -d "$repo/.work/order-XXXXXX")
tar --exclude=node_modules --exclude='run-*' -cf - *.go go.mod go.sum cmd internal observe swaggerui integration/gin integration/sdk | tar -C "$work" -xf -
for folder in integration/sdk integration/sdk/extended; do
  ln -s "$repo/$folder/node_modules" "$work/$folder/node_modules"
done
cd "$work"
sed -i '/^import ($/a\    "time"' integration/gin/main.go
sed -i '/c.JSON(http.StatusBadRequest/i\        time.Sleep(350 * time.Millisecond)' integration/gin/main.go
node integration/sdk/extended/profiles.mjs legacy
sed -i '/time.Sleep(350/d; /c.JSON(404, Problem/i\        time.Sleep(350 * time.Millisecond)' integration/gin/main.go
node integration/sdk/extended/profiles.mjs legacy
```


## Platform evidence

On each native host, use Go 1.26.12 and 1.27.5 in separate clean jobs. Run `go run ./cmd/check download` followed by `go test -shuffle=on ./...` with the target Go toolchain on PATH. The [CI workflow](../.github/workflows/check.yml) lists the host matrix. The Linux full release job needs the Java, .NET and browser dependencies installed by bootstrap and Playwright.

The [cross-build report](../reports/cross-build.json) was produced on Linux with CGO disabled. It records the file digest and compilation time of each test executable. To reproduce the compilation of one package, use the following from a checkout with the toolchain and modules already available.

```sh
mkdir -p .work/ports
GOTOOLCHAIN=go1.27.5 GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -mod=readonly -trimpath -c -o .work/ports/gospec.test.exe .
GOTOOLCHAIN=go1.26.12 GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go test -mod=readonly -trimpath -c -o .work/ports/gospec.test .
```

Repeat the commands with the other toolchain and the remaining packages in the report. See the [native job results](../reports/native-ci.json) for tests executed on each operating system. The seven-command CLI lifecycle check runs on Linux.
