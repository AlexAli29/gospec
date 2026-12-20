#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOBIN="$PWD/.work/bin"
mkdir -p "$GOBIN"
for cmd in \
 github.com/google/wire/cmd/wire@v0.7.0 \
 github.com/oasdiff/oasdiff@v1.46.0 \
 github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 \
 github.com/ogen-go/ogen/cmd/ogen@v1.27.0 \
 goa.design/goa/v3/cmd/goa@v3.38.0 \
 github.com/go-swagger/go-swagger/cmd/swagger@v0.37.0 \
 google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12 \
 google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2 \
 github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.35.0
do
 go install "$cmd"
done
