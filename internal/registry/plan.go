// Package registry defines the acceptance set independently from the analyzer.
package registry

import (
	"fmt"
	"strings"
)

var Common = []string{
	"GET /api/v1/items/{id} 200 Item 404 Problem",
	"GET /api/v1/items?page=2 200 Page",
	"POST /api/v1/items Create 201 Item 400 Problem",
	"PATCH /api/v1/items/{id} Patch 200 Item",
	"DELETE /api/v1/items/{id} 204 empty",
}
var Scenarios = []string{
	"Outer name wins in either order", "Equal-depth ambiguity and nil promotion",
	"ProductGroup recursion and nil children", "Separate input/output", "Absent, zero, null and empty", "Stable DTO move",
	"Generic specialization", "Early errors and envelopes", "Authorization order", "Encoded paths and repeated query",
	"Media and multipart", "Headers and streaming", "JS precision and formats", "Identifier collisions",
	"Dynamic and broken packages", "Cancellation, watch and cache", "Compatibility changes",
}

var Profiles = strings.Fields(`
F01-fetch F01-tags F02-axios F02-react-query F03-vue-query F03-zod F04-openapi-fetch
F05-sdk F05-tanstack F05-zod F06-client F06-react-query F06-zod F07-fetch F08-axios F09-angular
F10-rtk F11-fetch F11-axios F11-modular-fetch F11-modular-axios F12-fetch`)

var Extra = strings.Fields("angular svelte-query swr solid-query openapi-react-query zodios legacy swagger-ui redoc scalar oapi-codegen ogen")

func Cells() []string {
	var ids []string
	for _, t := range Targets {
		if t.Group == "server" {
			for _, p := range Profiles {
				ids = append(ids, t.ID+"/"+p)
			}
		}
	}
	return ids
}
func Plan() string {
	var b strings.Builder
	b.WriteString(`# Acceptance plan

Generated from internal/registry by go run ./cmd/matrix -plan. Targets are obligations, not support claims.

|ID|Deliverable|Gate|
|---|---|---|
|R00|Target inventory and drift check|go test ./internal/registry|
|R01|Live Gin, validators and compiled Orval|make test|
|R02|Typed loading, provenance and bounded data flow|make test-go|
|R03|HTTP transport, runtime inventory, security|make test-go|
|R04|Directional schemas, codecs and policies|make test-go|
|R05|CLI, extensions, dialects and compatibility|make test-dialects|
|R06|All servers, external corpus and codecs|make test-go|
|R07|Client and browser product|make test-e2e|
|R08|Regression, race, security and scale|make verify|
|R09|Independent review, documentation, builds and reports|make release-check|

## Independent wire expectations

`)
	for _, s := range Common {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	for i, s := range Scenarios {
		fmt.Fprintf(&b, "- E%02d %s\n", i+1, s)
	}
	fmt.Fprintf(&b, "\n## %d required base cells\n\nEach server below × each of %d variants, including live success and errors.\n\n%s\n\nAdditional runs — %s\n", len(Cells()), len(Profiles), strings.Join(Profiles, ", "), strings.Join(Extra, ", "))
	b.WriteString("\n## Target pins\n\n|Group|ID|Source|Version|Declared license|\n|---|---|---|---|---|\n")
	for _, t := range Targets {
		fmt.Fprintf(&b, "|%s|%s|%s|%s|%s|\n", t.Group, t.ID, t.Module, t.Version, t.License)
	}
	return b.String()
}
