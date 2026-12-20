.PHONY: bootstrap test test-go test-codegen test-e2e test-dialects test-fuzz bench verify release-check build groups

bootstrap:
	go run ./cmd/check bootstrap
	bash scripts/server-tools.sh

test:
	go test ./...
	node integration/sdk/test.mjs

test-go:
	node integration/sdk/wire.mjs
	go run ./cmd/check test
	bash scripts/test-go-clients.sh

test-codegen:
	go run ./cmd/matrix -run -id gin -out .work/codegen

groups:
	node integration/sdk/groups.mjs

test-e2e:
	go run ./cmd/matrix -run $(ARGS)

test-dialects:
	go test -run 'TestDialects|TestRejectCorruption' .
	node integration/sdk/dialects.mjs

test-fuzz:
	go run ./cmd/check fuzz

bench:
	mkdir -p reports
	go run ./cmd/scale > reports/bench.json

.PHONY: analyze verify-all test-extra regenerate-check test-pairs licenses test-evolution lifecycle test-advanced
test-advanced:
	node integration/sdk/advanced-run.mjs $(PROFILES)

test-evolution:
	python3 scripts/evolution.py $(if $(filter 1,$(RESUME)),--resume) $(PROFILES)

lifecycle:
	python3 scripts/lifecycle.py

test-pairs:
	GO_PREVIOUS=go1.26.12 NODE_PREVIOUS=integration/sdk/node24/node_modules/node-linux-x64/bin/node node integration/sdk/pairs.mjs

licenses:
	python3 scripts/licenses.py

test-extra:
	node integration/sdk/test.mjs gin extra-angular
	node integration/sdk/extended/profiles.mjs
	node integration/sdk/extended/render.mjs
	node integration/sdk/extended/transfers.mjs
	node integration/sdk/boundaries.mjs
	node integration/sdk/documentation.mjs
	node integration/sdk/swaggerui.mjs

regenerate-check:
	bash scripts/regenerate-servers.sh

analyze:
	go run ./cmd/check verify

verify-all: test-go test-dialects test-codegen groups test-extra test-pairs test-advanced lifecycle analyze licenses

verify:
	$(MAKE) -k verify-all

build:
	go run ./cmd/check build

# Bound concurrent work independently from the build and measurement gates.
FUZZ_JOBS ?= 3
MATRIX_JOBS ?= 4
.PHONY: release-fuzz release-matrix release-verify
release-fuzz:
	FUZZ_JOBS=$(FUZZ_JOBS) FUZZTIME=10m $(MAKE) test-fuzz

release-matrix:
	$(MAKE) test-e2e ARGS="-full -j $(MATRIX_JOBS) $(if $(filter 1,$(RESUME)),-resume)"

release-verify:
	ALL_BROWSERS=1 $(MAKE) -j1 -k verify test-evolution

release-check: bootstrap
	@status=0; \
	$(MAKE) -k -j3 release-verify release-fuzz release-matrix || status=1; \
	$(MAKE) bench || status=1; \
	$(MAKE) build || status=1; \
	exit $$status
