# GoSpec handoff

**Native CI PASS. Linux baseline release-check PASS. Release BLOCKED.** Verified on 2026-12-20. Examples use ProductGroup, Product, Store, PriceChange, CatalogItem and InvoiceSummary.

The [baseline](https://github.com/AlexAli29/gospec/commit/ac7d62b375b59477b4794ed49df4aa57302174e0) matrix input digest is `b486fe88c979fce62e6c7971fb79c3ddd874099ab57e69df5c0cd65ddfd90acc`. The [acceptance plan](PLAN.md), [release manifest](reports/release.json), [verification summary](reports/verification.md) and [test guide](docs/testing.md) index the work.

## Native CI follow-up

Both macOS jobs failed during Go tests in the [first run](https://github.com/AlexAli29/gospec/actions/runs/50613355817). A symlinked temporary directory reproduced a workspace cache miss locally. The cache now preserves the logical working directory when invoking `go list`. The regression test and shuffled suite passed locally on both Go versions with a symlinked temporary directory.

The [retest of f6f8f9c](https://github.com/AlexAli29/gospec/actions/runs/50614238141) passed all eight push jobs. The separate acceptance job was skipped by the push trigger.

|Native runner|Go 1.26.12|Go 1.27.5|
|---|---|---|
|Ubuntu 24.04|[PASS](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267772)|[PASS](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267782)|
|macOS 15|[PASS](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267870)|[PASS](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267768)|
|Windows 2025|[PASS](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267627)|[PASS](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267788)|

The Linux client, dialect and short fuzz checks passed on [Node 24.24.0](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267859) and [Node 26.15.1](https://github.com/AlexAli29/gospec/actions/runs/50614238141/job/156177267961).

On the [documentation follow-up](https://github.com/AlexAli29/gospec/actions/runs/50614916931/job/156179416883), Node 24 stopped at `make bootstrap` before testing. The public check reported exit 2 without the underlying error. CI now annotates installation errors and retries once for recognized transient download failures. Check the [latest workflow](https://github.com/AlexAli29/gospec/actions/workflows/check.yml) for the outcome. On the same source fingerprint, local checks passed for 55 Go modules, two generated Go clients and 308 requests to 44 servers.

The fixed tree has fingerprint `ccddabd1fcd692292f81158fe5e3340380ca0ade9e9f5b4456d6b0639607479c`. In a clean Linux checkout of f6f8f9c, Go 1.27.5 passed race tests and all 44 regenerated contracts matched the [baseline hashes](reports/common-spec-sha256.txt). The five CLI builds matched the workspace builds. Run `make release-check` without RESUME for a fresh release matrix on this tree.

## Completed locally

- R00–01 — 44 HTTP targets and 22 mandatory SDK profiles. Gin, the extracted OpenAPI document, Orval, strict TypeScript and real HTTP passed.
- R02–03 — Typed workspace loading, bounded evaluation, native and generated dispatch, middleware, observation and transport checks passed. Five custom router fixtures passed four modes. The external corpus has 15 matching sampled operations and two unsupported applications.
- R04–05 — Schema resolution, wire overrides, serialization, callbacks, identity, four dialect samples and the lifecycle of all seven commands passed. The local viewer passed twelve width/browser cases. Swagger UI, Redoc and Scalar rendered the spec independently.
- R06 — 44 independent contracts, 308 live checks and two generated Go consumers passed. Generated server sources, Wire and sqlc passed regeneration with pinned tools and protoc 36.1.
- R07 — 968/968 common cells on the baseline digest with 968 logs and JUnit cases. 880 use 3.1.2 and 88 use 3.0.4. All 22 advanced clients passed. All 66 evolution logs were verified, including 22 breaking controls. The corrected legacy consumer passed both delayed error orders. The codec suite covered 275 pairs in 1,470 checks on Linux.
- R08 — The two initial fuzz regressions have minimized seeds. Ten campaigns of at least 600 seconds each passed with 13,184,605 executions during release-check. A separate pass completed 14,586,930. All 55 modules passed vet, race, Staticcheck and govulncheck. The historical chi 5.4.0 dependency is flagged outside detected call paths. Core coverage 3,142/3,421 statements, four critical groups 96.55–99.13%. Go 1.26.12 and 1.27.5 passed shuffled Linux tests.
- R09 — Five CLI builds and SHA-256 checks passed. Quick start and separate library tool ran in a fresh directory. The Linux executable generated identical bytes. Five benchmark samples passed the budgets. For 10,000 operations median times were 861 ms cold, 68 ms warm and 830 ms after a DTO edit.

## Reproduction and remaining work

The Linux run resumed from verified checkpoints after interruptions. The final `make release-check RESUME=1 MATRIX_JOBS=4 FUZZ_JOBS=10` exited 0 and revalidated the common matrix and SDK evolution logs. See the [selected lines](reports/release-check.log). For a new checkout, follow [the test guide](docs/testing.md) starting without RESUME. Never merge different input digests.

1. Compare `go run ./cmd/matrix -fingerprint` with the intended release inputs and check the [workflow for the target commit](https://github.com/AlexAli29/gospec/actions/workflows/check.yml).
2. Verify application-specific validation, dynamic registration and streaming against a reviewed contract. The advanced suite uses a separate catalog application. See [the external corpus](reports/corpus.md) for the limits of route recovery.
3. Refresh the Go advisory database before release and review the outstanding coverage boundaries. This checkout does not publish a release.
