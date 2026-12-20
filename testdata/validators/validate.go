// Command validators checks a local OpenAPI document against the unmodified
// dated OAI schema using a Draft 2020-12 implementation with dynamic anchors.
package main

import (
	"fmt"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"os"
)

func read(path string) (any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return jsonschema.UnmarshalJSON(f)
}
func validate(schemaPath, documentPath string) error {
	raw, err := read(schemaPath)
	if err != nil {
		return err
	}
	def, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("expected a schema object")
	}
	uri, ok := def["$id"].(string)
	if !ok {
		return fmt.Errorf("missing schema ID")
	}
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.AssertFormat()
	if err = compiler.AddResource(uri, def); err != nil {
		return err
	}
	schema, err := compiler.Compile(uri)
	if err != nil {
		return err
	}
	doc, err := read(documentPath)
	if err != nil {
		return err
	}
	return schema.Validate(doc)
}
func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: validators schema.json document.json")
		os.Exit(2)
	}
	if err := validate(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
