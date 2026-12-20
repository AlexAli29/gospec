# GoSpec local verification

**Linux release-check PASS. Release BLOCKED.** This report covers the local Linux run. [GitHub Actions](https://github.com/AlexAli29/gospec/actions/workflows/check.yml) records native checks separately.

On 2026-12-20 the command `make release-check RESUME=1 MATRIX_JOBS=4 FUZZ_JOBS=10` exited 0 in the verified clean copy. See the [release manifest](release.json), [selected log lines](release-check.log), [Go toolchain logs](native-go.log) and [reproduction commands](../docs/testing.md). The log includes a 22-cell Gin subset. Its 946 unselected cells belong to that focused rerun. The separate full matrix below has no unselected cases.

The host ran Linux amd64 on an Intel Core i7-10750H with 12 logical CPUs and 31 GiB RAM. The local verification predates the first commit and identifies its inputs by digest. Its results exclude remote CI jobs.

## Common HTTP matrix

[JSON](matrix.json) · [JUnit](junit.xml) · [cell logs](logs/) · [contract hashes](common-spec-sha256.txt)

The matrix used source digest `b486fe88c979fce62e6c7971fb79c3ddd874099ab57e69df5c0cd65ddfd90acc`, Go 1.27.4, Node 26.15.1 and npm 11.21.3 on Linux amd64. The initial copy was clean, with a populated Go cache. After SIGTERM, interrupted jobs resumed only after checking the same source, toolchain and evidence. A checkpoint at 862 passed cells advanced to 916, then the remaining 52 passed with `make release-matrix RESUME=1 MATRIX_JOBS=5`. Earlier interruptions are excluded from the pass count. The final invocation verified the completed matrix checkpoint and 66 evolution log hashes. The runner repeated the Gin subset and the other gates, including fresh ten-minute fuzzing for each target.

Every cell built a server, extracted a specification, generated a fresh SDK or validator, compiled strict TypeScript and used loopback HTTP. All 968 IDs, evidence paths, success markers and JUnit cases were checked. Results are limited to the common HTTP contract. Typed consumers and application code are in [integration/sdk](../integration/sdk/).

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

The initial 17-server attempt had 102 compiler failures. The minimized reproducer retains both the rejected and compatible configurations. The clean profile uses the Hey API 0.87.0 external fetch client for SDKs, 0.99.0 for Zod, Vue Query 5.90.7, and pre-generation template selection for swagger-typescript-api, OpenAPI Generator and NSwag. No generated SDK files or installed dependency sources are edited. TypeScript 5.9.3 is the main compiler. Angular uses its own pinned TypeScript 6.0.3. The upstream package @hey-api/client-fetch is deprecated. Its use here tracks the tested strict declaration boundary.

All 44 documents passed 3.1.2 validation. F10 and F12 additionally generated 3.0.4 directly from Go and asserted equivalence of the common contract after reversing the nullable representation. Their 88 results apply to 3.0.4. The other 880 use 3.1.2. The current matrix includes the X-Route header correction on oapi-gin. The [historical retest](followup/matrix.md) is retained separately and contributes no additional cells. Each server produced a consistent 3.1.2 input digest across its profiles. Eight distinct byte sequences were found among the 44 servers.

## Extended checks

The [boundary suite](advanced/results.json) passed 22/22 on the same source digest. All clients used a real loopback Go application, a compiled strict consumer, two event alternatives and three states of an optional nullable property. The two dialects were regenerated from Go and checked for equivalent content. The advanced check of hook profiles used their generated transport. The common product includes framework applications. The [F08 example](../docs/axios.md) separately verified two-file multipart requests, authorization, repeated query values, preflight, ranged downloads and server-observed cancellation on Chromium, Firefox and WebKit.

A first boundary run passed 20/22. The other two validators rejected timestamps with an explicit offset. After enabling the published timezone options for Hey API and Kubb, a full rerun passed. The independent [small contracts](../integration/sdk/advanced-repro.mjs) also reproduce lost recursion in default Orval Zod output, a blank Unicode property name in OpenAPI Generator Fetch and incomplete oneOf typing in NSwag. Pre-generation settings and templates retain these properties.

The legacy consumer once rejected a 404 before attaching its handler. The corrected consumer attaches both handlers immediately. Both orders passed with a delayed response, followed by a successful standalone extra suite. See the [timing regression](../docs/testing.md#negative-response-ordering).

The [evolution runs](evolution.json) covered all 22 baseline clients, 22 unchanged consumers after a Go package move and 22 negative controls. The controls deliberately changed a required wire key and each rejected the change. These results have their own input fingerprint. The local documentation was exercised at 320, 768, 1024 and 1440 pixels across three browser engines. The Linux CLI quick start, external tool and five cross-build checksums passed. Only Linux amd64 was executed natively.

## Independent checks

- The native registry test compared five operations for every HTTP target. The independent wire harness checked 308 interactions with status, headers, response data and Ajv. Four analysis modes were exercised for five custom integrations. Generated servers use the Go dispatch and encoder code. Their source contracts live outside the analyzed directories. The gateway connects to a TCP gRPC service on loopback.
- The two extra Go clients exercised Gin. Orval Angular, Svelte Query, Solid Query, SWR, openapi-react-query, legacy openapi-typescript-codegen and Zodios passed separately. Swagger UI, Redoc and Scalar rendered the API locally. The browser harness declined Redoc's decorative CDN logo request offline. A generated React application and a separate transfers application passed on Chromium 159.0.8154.112, Firefox 162.0.1 and WebKit 27.2. The latter checked repeated parameters, URL encoding, bearer credentials, preflight, multiple files, whole and partial downloads, and abort propagation. Node 24.24.0 passed the Gin Fetch, React Query and Vue Query smoke tests.
- [Codec combinations](codec-pairs.json) cover 275 pairs across 1,470 checks on Linux. Each selected Go version ran the live cases once. Reusing the resulting documents for Node validator runs is recorded. The sample suite checked JSON, XML, YAML, MsgPack, protobuf, protojson, actual binders and validators. This does not cover arbitrary custom formatters or arbitrary validation dependencies.
- The four dialect samples passed Redocly, plus Swagger Parser for 2.0, 3.0.4 and 3.1.2. The [dated OAI schemas](https://spec.openapis.org/oas/) for 3.1 and 3.2 were checked with jsonschema/v6, alongside Ajv validation of DTO schemas. Removing info.version failed validation. Both GoSpec and oasdiff detected operation removal. The official envelope schema uses dynamic anchors. Standalone Ajv failed on that envelope, so it is restricted here to the DTO and wire checks.
- [Corpus](corpus.md) covers four pinned third-party trees in a read-only, network-isolated namespace. Fifteen manually selected operations matched across go-httpbin and Memos. The other two applications produced expected diagnostics, which do not count as supported operations.
- [Fuzzing](fuzz.json) covers 13,184,605 executions during the combined release gate. Each of the ten targets ran for at least 600 seconds. The runner recorded 600.94 to 602.45 seconds per job including setup. An [independent pass](fuzz-standalone.json) completed 14,586,930 executions on the same tree. The first serialization experiments found JSON tag discrepancies involving a control character and malformed UTF-8. Reduced inputs are in testdata/fuzz. Interrupted attempts receive no credit.
- [Function coverage](coverage.txt) and [package totals](coverage.json) show 91.8% library coverage, 97.1% for observe and 51.4% for the CLI in the current race run. The [critical branch review](critical-coverage.md) gives the grouping, denominators and missed decisions. CLI lifecycle and browser tests run the compiled program outside this profile.
- The [offline module run](offline.json) passed all 55 modules with go mod verify, go vet, shuffled race tests, Staticcheck and govulncheck. The official database archive was last modified on 2026-12-16. A prior live fetch reset at Echo 5. All 5,002 uncompressed database members matched a fresh official archive on 2026-12-20. The module scan used the verified local file URI. The historical compatibility fixture uses chi v5.4.0 and reports [GO-2026-6824](https://pkg.go.dev/vuln/GO-2026-6824) at module level. The scanner reported no affected call paths. The main chi fixture uses v5.5.0. Both profiles remain in the acceptance set.
- [Cross-build evidence](cross-build.json) records 24 compiled test binaries for six root packages, two Go versions and two non-Linux targets. Each has execution status NOT_RUN. Linux amd64 is the only host used for execution.
- [License inventory](licenses.json) covers 261 Go dependencies and 901 npm packages across the selected build and test imports and SDK lockfiles. It uses file signatures and package declarations. Redistribution requires separate review of applicable license and notice terms.
- [Five scale runs](bench-samples.json) use GOMAXPROCS=4 and populated Go caches. They report medians, median absolute deviations, allocations, high-water process RSS and actual samples. See [predefined limits](../docs/budgets.md). The warm case is a one-entry cache hit. An edited dependency invalidates the whole result. RSS does not include child processes.

## Scale

Each time is the median of five runs in milliseconds with the catalog fixture. Peak RSS is the largest observed high-water mark of the parent process across those samples. The warm run had a cache hit and no interpreter visits. A dependency edit performed a fresh analysis. Raw profiles are local. See [CPU](scale-cpu.txt) and [allocation](scale-alloc.txt) summaries from a separate instrumented benchmark.

|Operations|First analysis|Warm|After edit|Peak RSS, KiB|Cold visits|Cold output bytes|
|---:|---:|---:|---:|---:|---:|---:|
|100|209|58|205|16,656|1,913|41,445|
|1,000|278|63|260|26,468|19,013|399,645|
|10,000|861|68|830|126,968|190,013|3,999,645|

## Platform and release status

|Check|Status|Scope|
|---|---|---|
|Linux amd64|PASS|Go 1.26.12 and 1.27.5 shuffled tests, Go 1.27.4 race tests and release matrix|
|macOS arm64|NOT_RUN|Six packages compiled on both toolchains. No native execution.|
|Windows amd64|NOT_RUN|Six packages compiled on both toolchains. No native execution.|
|Remote CI|NOT_RUN|Outside the scope of this local baseline.|
|External corpus|UNSUPPORTED in two applications|15 selected operations matched in the other two applications.|
|Release|BLOCKED|Review native jobs and project-specific advanced contracts before release.|

The five locally built CLI checksums matched between the clean copy and the workspace. The README example ran in a fresh directory and produced the same document as the Linux amd64 release executable. Generated server sources, Wire and sqlc also passed regeneration checks with protoc 36.1.

## Remaining scope

The common product covers all registered server and client variants. The advanced suite exercises a separate boundary application. Project-specific combinations beyond those examples remain unverified. Broader conformance includes user-defined validators, branch joins through arbitrary calls, runtime-only registrations, streaming semantics, richer security policies, package migrations and client-specific schema features. Native macOS and Windows results require actual runs. Cross-compilation and a CI definition do not provide them. See [STATUS.md](../STATUS.md) for current commands and evidence.


For an application using unresolved registrations, supply a reviewed symbol adapter and compare with a trusted test inventory. Keep the reviewed API contract in use until generated routes, security and serialization match live samples. Reproduce the unsupported public slices with `APP=whoami bash scripts/corpus.sh` or `APP=blackbox_exporter bash scripts/corpus.sh` and inspect the corresponding .work/corpus/out log. The unfiltered corpus command also checks the sampled route manifest.
