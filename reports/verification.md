# GoSpec release verification

**PASS for the registered HTTP matrix and release checks.** Verified [commit a2ceeab](https://github.com/AlexAli29/gospec/commit/a2ceeabe02aac01a14308e61e7f7e64e8d03aedf) on 2026-12-20. [GitHub Actions](https://github.com/AlexAli29/gospec/actions/runs/50619677618) passed all eight push jobs. The full release suite ran locally on Linux. No release was published.

[Manifest](release.json) · [JUnit](junit.xml) · [Matrix](matrix.json) · [Selected output](release-check.log) · [Native jobs](native-ci.json) · [Reproduction guide](../docs/testing.md)

## Reproducibility

The command `make release-check MATRIX_JOBS=5 FUZZ_JOBS=4` exited 0 on source digest `9f086ca95cd26ff43dc996ab74b258e995dcd3be7630bd5a7929bdb1d672d753`. The source directory contained 432 files verified against Git, an empty reports directory and no generated clients. The runner installed locked dependencies and regenerated clients from scratch. Go build caches were available. No earlier SDK or compatibility checkpoints were reused.

The machine ran Linux amd64 with 12 logical CPUs, an Intel Core i7-10750H and 31 GiB of RAM. Tools included Go 1.27.5, Node.js 26.15.1 and npm 11.21.3. The [server inventory](server-versions.json) distinguishes Go 1.27.4 at registry selection from the Go 1.27.5 standard library used in this run. The module files and generator build metadata confirmed the other pins. Check the saved reports with `(cd reports && sha256sum --check --quiet evidence.sha256)`. The [checksum list](evidence.sha256) includes the individual evidence files.

## Common HTTP matrix

Every combination built a server, extracted an OpenAPI document, ran the selected generator, compiled a strict TypeScript consumer or validator and exercised loopback HTTP. The independent review matched the Cartesian product of 44 servers and 22 variants against 968 unique JSON records, [logs](logs/) and JUnit cases. The separate 22-cell Gin subset ran again under `make verify`. Its unselected cells add nothing to the totals.

|Profile|Variants on each server|PASS|FAIL|NOT_RUN|
|---|---|---:|---:|---:|
|F01|Orval single Fetch, tag split|88|0|0|
|F02|Orval Axios, React Query|88|0|0|
|F03|Orval Vue Query, Zod|88|0|0|
|F04|openapi-typescript with openapi-fetch|44|0|0|
|F05|Hey API SDK, TanStack, Zod|132|0|0|
|F06|Kubb client, React Query, Zod|132|0|0|
|F07|OpenAPI Generator Fetch|44|0|0|
|F08|OpenAPI Generator Axios|44|0|0|
|F09|OpenAPI Generator Angular|44|0|0|
|F10|RTK Query|44|0|0|
|F11|swagger-typescript-api Fetch and Axios, both output layouts|176|0|0|
|F12|NSwag Fetch|44|0|0|
|Total|44 servers × 22 variants|968|0|0|

All 44 [source document hashes](common-spec-sha256.txt) matched the reference run. The 880 OpenAPI 3.1.2 cells and 88 OpenAPI 3.0.4 cells passed. RTK Query and NSwag use the 3.0.4 projection after verifying that restoring nullability preserves the original contract.

The [HTTP checks](wire.json) covered 308 base requests and 264 additional requests across all 44 servers. Each server handled 13 cases, including missing and empty PATCH values, Unicode names and encoded query values. The harness checked route, HTTP status, response data and request and response schemas. The extended run also repeated the seven original cases. The two generated Go clients passed against Gin.

## Dialects and diagnostics

[Format comparisons](formats.json) verified 132 pairs of independently generated JSON and YAML documents across OpenAPI 3.0.4, 3.1.2 and 3.2.1. GoSpec validated both files. The standard Python JSON parser and PyYAML 6.0.4 produced equal documents for each pair. The 3.1.2 JSON hashes also matched the SDK inputs.

All 44 common fixtures require nullable types that GoSpec cannot represent exactly in Swagger 2.0. They returned explicit errors in both formats. These cases are UNSUPPORTED. A separate compatible fixture passed Swagger 2.0 checks. The dialect suite ran Redocly, Swagger Parser for supported versions, dated OAI schemas for 3.1 and 3.2, Ajv checks and a route-removal control with GoSpec and oasdiff.

An additional comparison on 24ff7b7 found that conflicting conversions could report different first errors. The converter now traverses object keys in lexical order. Both pinned Go versions passed 30 focused repetitions. All 24 separate CLI runs for the same invalid conversion agreed. The full matrix was run again after the fix. See [the regression test](../document_test.go) and [repeatable comparisons](../docs/testing.md#additional-release-checks).

## Extended clients and browsers

- The [boundary application](advanced/results.json) passed all 22 profiles for nested values, nullable field presence, two event variants and negative cases. Hook profiles use their underlying transports in this test. The common matrix also runs framework applications.
- The [evolution suite](evolution.json) verified 66 log digests across 22 baseline builds, 22 unchanged consumers after the DTO package move and 22 intentional breaks. Every negative control detected the removal of Item.id. This suite fingerprints its own input subset.
- Additional client checks covered Orval Angular, Svelte Query, Solid Query, SWR, openapi-react-query, Zodios and the legacy client. Both orders of the delayed error responses passed. The strict TypeScript workarounds and pinned template settings are recorded in [testing](../docs/testing.md#strict-generator-regressions).
- The Hey API SDK fixture pins the deprecated standalone client-fetch 0.13.1 for strict compatibility. The client tools also reported a deprecated TypeScript helper and a browser chunk-size warning. Keep these test dependencies isolated from application dependencies.
- Chromium 159.0.8154.112, Firefox 162.0.1 and WebKit 27.2 ran the recursive groups application, browser transfers, the [Axios example](../docs/axios.md) and local documentation at 320, 768, 1024 and 1440 pixels. The transfer tests exercised CORS, credentials, file upload, partial download and cancellation. Swagger UI, Redoc and Scalar rendered the API in Chromium. The offline browser test declined Redoc's decorative logo request.

## Platform, quality and build results

|Check|Result|Evidence|
|---|---|---|
|Native Go tests|PASS|[Ubuntu 24.04, macOS 15 and Windows 2025](https://github.com/AlexAli29/gospec/actions/runs/50619677618), Go 1.26.12 and 1.27.5 on each|
|Linux client jobs|PASS|[Node.js 24.24.0 and 26.15.1](native-ci.json), dialects, short fuzz runs|
|Remote full acceptance|NOT_RUN|The push trigger skips this job. The local Linux run covered it.|
|Separate native Linux runs|PASS|[Shuffled tests](native-go.log) with both Go versions|
|Cross-compilation|PASS|[24 test binaries](cross-build.json) built on Linux. Native checks ran independently.|
|CLI and regeneration|PASS|Seven commands, six concurrent processes, watch recovery, local serving and shutdown. The README quick start and library example passed. Generated server files, Wire and sqlc matched after regeneration using protoc 36.1.|
|Codec checks|PASS|[275 of 275 pairs across 1,470 checks](codec-pairs.json) on the Linux codec fixture|
|Fuzzing|PASS|[8,004,066 executions](fuzz.json) and [7,900,035 independent executions](fuzz-standalone.json). Each of ten targets ran for at least 600 seconds in each series.|
|Coverage|PASS|[3,149 of 3,428 core statements](coverage.json), 91.86%. [Four critical groups](critical-coverage.md) ranged from 96.55% to 99.13%. [Function coverage](coverage.txt) includes lower-coverage code paths.|
|Module checks|PASS|All 55 modules passed verification, vet, shuffled race tests, Staticcheck and govulncheck. [Main](dependencies.json) and [offline](offline.json) results matched.|
|Dependency inventory|PASS|[261 Go dependencies and 901 npm packages](licenses.json). Identification is based on file signatures and package metadata. Review applicable notices before redistribution.|

The Go database was refreshed for this run. [GO-2026-6824](https://pkg.go.dev/vuln/GO-2026-6824) appeared at module level in the historical chi 5.4.0 fixture. The scanner found no affected call path there. The current fixture uses 5.5.0 and the CLI has no chi dependency.

## Scale and packages

Medians below are milliseconds from [five isolated samples](bench-samples.json) with GOMAXPROCS=4. Peak RSS is the highest parent process measurement. Cache hits matched the cold, warm and mutation expectations. See [budgets](../docs/budgets.md), [CPU cost](scale-cpu.txt) and [allocation cost](scale-alloc.txt).

|Operations|First analysis|Warm|After edit|Peak RSS, KiB|Cold visits|Cold output bytes|
|---:|---:|---:|---:|---:|---:|---:|
|100|228|63|229|17,152|1,913|41,445|
|1,000|280|63|268|27,396|19,013|399,645|
|10,000|878|73|861|125,476|190,013|3,999,645|

All five [CLI checksums](SHA256SUMS) matched between the clean copy and the workspace. The Linux amd64 binary generated the same Gin contract as the quick start. Run `(cd dist && sha256sum --check ../reports/SHA256SUMS)` on the release machine.

## Production scope

The 968 cells cover the common HTTP contract. The additional server probes and the separate boundary application have different scopes. They cannot establish behavior for custom middleware, dynamic registration, authorization, arbitrary codecs or streaming in an unseen service.

In the [read-only external corpus](corpus.md), all 15 selected operations matched in go-httpbin and Memos. The two method-independent registration samples in whoami and blackbox_exporter remained UNSUPPORTED. The analyzer emitted explicit diagnostics. For those cases, preserve the reviewed API contract, configure explicit HTTP method adapters where applicable and compare routes and responses against the actual service. Reproduce one sample with `APP=whoami bash scripts/corpus.sh` or `APP=blackbox_exporter bash scripts/corpus.sh`.
