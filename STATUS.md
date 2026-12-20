# GoSpec handoff

## v0.2.0 · Embedded Swagger UI

**[GoSpec v0.2.0](https://github.com/AlexAli29/gospec/releases/tag/v0.2.0) was published on 2026-12-20 at 15:32 UTC.** All ten [tag jobs](https://github.com/AlexAli29/gospec/actions/runs/50636233355) passed, including the independent release suite on Ubuntu. The five public downloads and the published checksum list matched the reviewed manifest. The downloaded Linux amd64 binary served Swagger UI with the generated JSON and original YAML.

The [one-process example](examples/swaggerui/) and [integration guide](docs/swaggerui.md) cover the new `swaggerui.Mount`, `swaggerui.Wrap` and `swaggerui.ReadOnly` APIs. The application owns the server. The CLI exposes read-only Swagger UI at `/docs/` and retains the reader and raw specification.

- [Tag v0.2.0](https://github.com/AlexAli29/gospec/tree/v0.2.0) points to 9bdc285. The final source fingerprint is `6139d2e4f0fc0b735506f48edb0637a2c397d94a5b8c4f2a89d419f4e2891bca`. The tagged copy of this file recorded the fingerprint before the final line-ending rule in .gitattributes. The five [versioned checksums](reports/v0.2.0/SHA256SUMS) reproduced from the clean tag with Go 1.27.5.
- On 2026-12-20 the local Linux amd64 run of `make release-check MATRIX_JOBS=5 FUZZ_JOBS=4` exited 0 at 14:56 UTC. It started at 14:21 UTC from a fresh archive with an empty reports directory. All 968 matrix entries had passing logs and JUnit cases. The 22 additional client profiles, 66 evolution checks, 275 codec pairs, 55 module checks and ten fuzz targets passed. Fuzzing completed 14,165,648 executions.
- The [branch workflow](https://github.com/AlexAli29/gospec/actions/runs/50636233182) passed all eight platform checks. Installing the versioned module in a separate Gin application exposed its five operations on the same port. The tagged CLI and the embedded example produced the same contract.
- Local Go 1.26.12 tests and Go 1.27.5 race tests, vet, Staticcheck, CLI lifecycle, dialect checks and the Gin client passed. Core coverage reached 91.8% and the new package reached 94.1%. Regeneration preserved the Gin JSON exactly.
- Chromium, Firefox and WebKit used the embedded distribution on desktop and mobile. Each executed `GET /hello/Ada` from Swagger UI against the example binary running without Go on PATH. The read-only CLI passed separately. The regression suite checks the embedded assets against the pinned npm distribution.

[GitHub Pages](https://github.com/AlexAli29/gospec/actions/runs/50644429315) deployed cd9ba32. All 89 public files matched the site checkout over HTTPS. The 28 chapters include the [embedded guide](https://alexali29.github.io/gospec/docs/swaggerui/). The [video overview](https://alexali29.github.io/gospec/watch/) shows a live request to Gin at 0:33. The [full matrix](https://alexali29.github.io/gospec/compatibility/matrix.json) contains the new tag's local results. The detailed historical reports below belong to the previous release.

## v0.1.0 · Archived verification

**[GoSpec v0.1.0](https://github.com/AlexAli29/gospec/releases/tag/v0.1.0) was published on 2026-12-20 at 13:47 UTC.** The [guide and video](https://alexali29.github.io/gospec/) are live on GitHub Pages. The checked-in manifest describes the pre-publication run on [a2ceeab](https://github.com/AlexAli29/gospec/commit/a2ceeabe02aac01a14308e61e7f7e64e8d03aedf).

[Verification report](reports/verification.md) · [Release manifest](reports/release.json) · [Acceptance plan](PLAN.md) · [Reproduction guide](docs/testing.md)

## Publication

- [Tag v0.1.0](https://github.com/AlexAli29/gospec/tree/v0.1.0) points to 435b087 with the same source fingerprint. All ten [tag workflow jobs](https://github.com/AlexAli29/gospec/actions/runs/50626359896) passed, including full acceptance and publication. The five public downloads passed SHA-256 verification against [the reviewed list](reports/SHA256SUMS). Both the downloaded Linux amd64 binary and the versioned Go installation reproduced the published Gin contract byte for byte.
- [GitHub Pages](https://alexali29.github.io/gospec/) deployed from [gh-pages](https://github.com/AlexAli29/gospec/tree/gh-pages) in [run 50633755930](https://github.com/AlexAli29/gospec/actions/runs/50633755930). All 66 public files matched f5cf3b4 over HTTPS. The guide has 27 chapters, a searchable compatibility table, a read-only Swagger UI and a [95-second video](https://alexali29.github.io/gospec/watch/) with English and Russian captions. See [site maintenance](https://github.com/AlexAli29/gospec/blob/gh-pages/_source/README.md) for the independent static build.
- Public checks passed on Chromium, Firefox and WebKit at 320, 390, 768, 1024 and 1440 pixels. They covered navigation, nine code examples, search, contract comparison, matrix filters, all five Swagger operations, captions and seeking. Verified the separate Go tool, a live standard library handler and the guide's Orval client against Gin. The unchanged consumer reported TS2339 after the field rename.
- A separate [branch run](https://github.com/AlexAli29/gospec/actions/runs/50626360010) hit HTTP 429 during the Node 24 dependency download. The same job passed on the tag. The branch bootstrap now backs off for 60 and 120 seconds on rate limits. Eight regression cases cover retry timing, final exit status and permanent failures. [All eight branch checks](https://github.com/AlexAli29/gospec/actions/runs/50630291433) passed on 4e0768b.

## Verified inputs

- Source fingerprint `9f086ca95cd26ff43dc996ab74b258e995dcd3be7630bd5a7929bdb1d672d753`. Use `go run ./cmd/matrix -fingerprint` to compare a checkout.
- Linux amd64, Go 1.27.5 and Node.js 26.15.1. The clean `make release-check MATRIX_JOBS=5 FUZZ_JOBS=4` run exited 0 between 11:32 and 12:30 UTC. It started with an empty report directory, verified source files and populated Go caches. No resume or SDK result reuse.
- [Native CI](https://github.com/AlexAli29/gospec/actions/runs/50619677618) passed all eight push jobs. Go 1.26.12 and 1.27.5 ran on Ubuntu 24.04, macOS 15 and Windows 2025. Node.js 24.24.0 and 26.15.1 ran on Ubuntu. The remote acceptance job was skipped by the push trigger. See the [job links](reports/native-ci.json).

## Results

|Work|Evidence|
|---|---|
|R00–R01|44 HTTP configurations and 22 client variants. [Server versions](reports/server-versions.json) include both registry targets and actual tools.|
|R02–R03|Five custom integrations in four modes, symlinked workspace cache, middleware and observation tests. [572 HTTP checks](reports/wire.json) across the 44 servers.|
|R04–R05|[132 JSON/YAML comparisons](reports/formats.json) across three OpenAPI versions. Seven CLI commands, concurrent output, watch recovery and shutdown. Swagger UI, Redoc and Scalar rendered the spec.|
|R06|Generated server sources matched fresh output. Two generated Go clients passed. [Codec runs](reports/codec-pairs.json) covered all 275 planned pairs across 1,470 cases.|
|R07|[968/968 SDK cells](reports/matrix.json), [968 JUnit cases](reports/junit.xml), [22 advanced profiles](reports/advanced/results.json) and [66 compatibility checks](reports/evolution.json). Chromium, Firefox and WebKit passed the selected browser scenarios.|
|R08|55 modules passed vet, race, Staticcheck, module verification and govulncheck. The [offline audit](reports/offline.json) matched. Two ten-target fuzz series completed 8,004,066 and 7,900,035 executions. [Core coverage](reports/critical-coverage.md) reached 91.86%.|
|R09|Five matching binary checksums, the README example and the external library tool passed. [Five scale runs](reports/bench-samples.json) met the budgets. At 10,000 operations the medians were 878 ms cold, 73 ms warm and 861 ms after an edit.|

## Regression and production boundaries

The first full matrix also passed on 24ff7b7. A separate check found that conversion failures could name different schemas in different runs. The fix makes error selection deterministic. Both Go versions passed 30 focused repetitions each. The Linux CLI returned the same error on 24 consecutive attempts. The results above belong to a2ceeab alone.

- Use OpenAPI 3.1.2 for the common contract. Its nullable models prevent exact Swagger 2.0 conversion. All 44 such requests were rejected explicitly. A separate compatible Swagger 2.0 sample passed.
- The [external corpus](reports/corpus.md) matched 15 selected operations. Method-independent registrations in whoami and blackbox_exporter remain UNSUPPORTED. Use reviewed adapters and compare the generated contract with the real service before replacing an existing API description.
- The extended client checks use a separate boundary application. Verify custom validation, authorization, dynamic routes and streaming for the target service. The historical chi 5.4.0 fixture is isolated from the CLI. The main fixture uses 5.5.0.

## Local evidence

Verify the logs and binaries with `(cd reports && sha256sum --check --quiet evidence.sha256)` and `(cd dist && sha256sum --check ../reports/SHA256SUMS)`. The clean run, its complete logs, SDK evolution logs and independent review remain under `.work/release-9f086ca/`. The previous checkout is separate. Start a fresh run after input changes.
