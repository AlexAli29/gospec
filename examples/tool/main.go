// Run from examples/tool with go run . after installing fixture dependencies.
package main

import (
	"context"
	"log"
	"os"

	"github.com/AlexAli29/gospec"
)

func main() {
	b := gospec.New().Dir("../../integration/gin").
		Title("Items").Version("1.0.0").
		Requests(gospec.RequiredByDefault(false), gospec.NullablePointers(true)).
		Responses(gospec.RequiredByDefault(true), gospec.RespectOmitEmpty(true),
			gospec.NullablePointers(true), gospec.NullableSlices(false), gospec.NullableMaps(false)).
		ValidationTags("binding", "validate").
		Adapters(gospec.Adapter{Symbol: gospec.Selector{Package: "example.org/ginapi", Name: "mount"}, Action: gospec.Register, Method: "GET", Path: 0, Handler: 1}).
		Rules(gospec.Rule{Name: "display name", Type: "Create", Field: "Name", Apply: func(ctx context.Context, f *gospec.Field) error {
			f.Description = "Human-readable item name."
			return nil
		}}).
		Operations(gospec.OperationRule{Name: "item tags", Apply: func(_ context.Context, op *gospec.Operation) error {
			op.Definition["tags"] = []string{"items"}
			return nil
		}}).
		Plugins(gospec.Plugin{Name: "ownership", Apply: func(ctx context.Context, doc gospec.Object) error { doc["x-owner"] = "inventory"; return nil }}).
		Strict(true).Writer(os.Stdout)
	if err := b.Generate(context.Background()); err != nil {
		log.Fatal(err)
	}
}
