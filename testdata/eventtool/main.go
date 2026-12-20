// Command eventtool configures the application-specific event discriminant.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/AlexAli29/gospec"
)

func discriminate(_ context.Context, op *gospec.Operation) error {
	if op.Path != "/events" {
		return nil
	}
	schema := op.Definition
	for _, name := range []string{"responses", "200", "content", "application/json", "schema"} {
		var ok bool
		schema, ok = schema[name].(gospec.Object)
		if !ok {
			return fmt.Errorf("missing event schema at %s", name)
		}
	}
	variants, ok := schema["anyOf"].([]any)
	if !ok || len(variants) != 2 {
		return fmt.Errorf("expected both event responses, got %v", schema)
	}
	// Required, disjoint kind enums make this union exclusive.
	schema["oneOf"] = variants
	delete(schema, "anyOf")
	schema["discriminator"] = gospec.Object{"propertyName": "kind", "mapping": gospec.Object{
		"created": "#/components/schemas/Created",
		"removed": "#/components/schemas/Removed",
	}}
	return nil
}
func main() {
	if len(os.Args) != 3 {
		panic("expected dialect and output path")
	}
	b := gospec.New().Dir("testdata/boundaries").Strict(true).Dialect(os.Args[1]).Output(os.Args[2])
	const pkg = "github.com/AlexAli29/gospec/testdata/boundaries"
	for name, kind := range map[string]string{"CreatedKind": "created", "RemovedKind": "removed"} {
		b.WireType(gospec.Selector{Package: pkg, Name: name}, gospec.Object{"type": "string", "enum": []string{kind}})
	}
	b.Operations(gospec.OperationRule{Name: "event discriminator", Apply: discriminate})
	if err := b.Generate(context.Background()); err != nil {
		panic(err)
	}
}
