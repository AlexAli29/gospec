#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d "$PWD/.work/clients-XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir "$work/oapi" "$work/ogen"
for ext in sum mod; do cp "integration/contracts/_clients/clients.$ext" "$work/go.$ext"; done
cp integration/contracts/_clients/client_test.go "$work"
go -C integration/gin build -o "$work/server" .
go run ./cmd/gospec generate -strict -spec 3.0.4 -dir integration/gin -o "$work/openapi.json"
.work/bin/oapi-codegen -package oapi -generate types,client -o "$work/oapi/client.go" "$work/openapi.json"
.work/bin/ogen -package ogen -target "$work/ogen" "$work/openapi.json"
SERVER="$work/server" go -C "$work" test -mod=readonly -count=1 -v .
