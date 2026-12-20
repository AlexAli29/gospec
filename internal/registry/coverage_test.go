package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Check every server, including code generators that are installed outside the runtime module.
func TestImplementedTargets(t *testing.T) {
	root := "../.."
	tools, err := os.ReadFile(filepath.Join(root, "scripts/server-tools.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range Targets {
		if target.Group != "server" {
			continue
		}
		id := target.ID
		dir := filepath.Join(root, "integration", id)
		if _, err := os.Stat(filepath.Join(dir, "main.go")); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			t.Fatal(err)
		}
		if target.Module == "std" {
			continue
		}
		if id == "swagger" || strings.HasPrefix(id, "oapi-") {
			if !strings.Contains(string(tools), target.Module+"/cmd/") || !strings.Contains(string(tools), "@"+target.Version+" ") {
				t.Fatal("tool version drift", id)
			}
		} else if !strings.Contains(string(data), target.Module+" "+target.Version+"\n") {
			t.Fatal("version drift", id)
		}
	}
	for _, file := range []string{"analyze_test.go", "schema_test.go", "api_test.go", "regressions_test.go", "document_test.go", "fuzz_test.go", "testdata/codecs/handlers_test.go", "testdata/validation/handlers_test.go", "integration/sdk/test.mjs", "integration/sdk/consumer.ts", "integration/sdk/typed.ts", "integration/sdk/browser.mjs", "integration/sdk/groups.mjs"} {
		if _, err := os.Stat(filepath.Join(root, file)); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "integration/sdk/package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var npm struct{ DevDependencies map[string]string }
	if err = json.Unmarshal(data, &npm); err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Fields("orval typescript @redocly/cli @apidevtools/swagger-parser openapi-typescript openapi-fetch @hey-api/openapi-ts swagger-typescript-api @playwright/test @tanstack/react-query @tanstack/vue-query vite") {
		wanted := name
		switch name {
		case "typescript":
			wanted = "ts-peer"
		case "@tanstack/vue-query":
			wanted = "vue-compatible"
		}
		match := false
		for _, target := range Targets {
			if target.ID == wanted && target.Version == npm.DevDependencies[name] {
				match = true
			}
		}
		if !match {
			t.Fatal("tool missing or version drift", name)
		}
	}
}
