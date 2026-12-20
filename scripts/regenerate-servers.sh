#!/usr/bin/env bash
# Compare fresh upstream-generated sources against the versioned fixtures.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
export PATH="$root/.work/bin:$PATH"
test "$(protoc --version)" = 'libprotoc 36.1'
work=$(mktemp -d "$root/.work/generate-XXXXXX")
trap 'rm -rf "$work"' EXIT
cp -R integration/contracts "$work/contracts"
# Use the generator's template extension point to make its error messages
# conform to Go's lowercase initial when embedded in other errors.
mkdir -p "$work/templates/gin"
sed 's/fmt.Errorf("Invalid format/fmt.Errorf("invalid format/g' \
  "$(go env GOMODCACHE)/github.com/oapi-codegen/oapi-codegen/v2@v2.9.0/pkg/codegen/templates/gin/gin-wrappers.tmpl" > "$work/templates/gin/gin-wrappers.tmpl"
for fw in chi gin; do
  mkdir -p "$work/oapi-$fw/api"
  oapi-codegen -templates "$work/templates" -package api -generate "types,$fw-server" -o "$work/oapi-$fw/api/items.gen.go" integration/contracts/items.yaml
  diff -r "integration/oapi-$fw/api" "$work/oapi-$fw/api"
done
mkdir -p "$work"/{ogen/api,gateway/api,goa,swagger}
ogen -package api -target "$work/ogen/api" integration/contracts/items.yaml
diff -r integration/ogen/api "$work/ogen/api"
protoc -I integration/contracts -I/usr/include \
  --go_out="paths=source_relative:$work/gateway/api" \
  --go-grpc_out="paths=source_relative:$work/gateway/api" \
  --grpc-gateway_out="paths=source_relative,grpc_api_configuration=integration/contracts/gateway.yaml:$work/gateway/api" \
  integration/contracts/items.proto
diff -r integration/gateway/api "$work/gateway/api"
# Use the replacement API for the deprecated Swagger UI middleware.
mkdir -p "$work/st/server"
sed -e 's/APIHandlerSwaggerUI(builder)/APIHandlerWithUI(builder, docui.UseSwaggerUI)/' \
  -e '/^import (/a\    "github.com/go-openapi/runtime/server-middleware/docui"' \
  "$(go env GOMODCACHE)/github.com/go-swagger/go-swagger@v0.37.0/generator/templates/server/builder.gotmpl" > "$work/st/server/builder.gotmpl"
cp integration/swagger/go.{mod,sum} "$work/swagger"
(cd "$work/swagger" && swagger generate server -T ../st --exclude-main -A Items -f ../contracts/swagger.yaml)
if [[ "${1:-}" == "--write-swagger" ]]; then cp -R "$work/swagger"/{models,restapi} integration/swagger/; fi
for part in models restapi; do diff -r "integration/swagger/$part" "$work/swagger/$part"; done
cp integration/goa/go.{mod,sum} "$work/goa"
cp -R integration/contracts/_design "$work/goa/design"
(cd "$work/goa" && goa gen example.org/goa/design)
diff -r -x 'openapi*' integration/goa/gen "$work/goa/gen"
mkdir -p "$work/storage"
cp testdata/storage/{*.sql,sqlc.yaml} "$work/storage"
(cd "$work/storage" && sqlc generate)
diff -r testdata/storage/data "$work/storage/data"
(cd testdata/storage && wire diff .)
