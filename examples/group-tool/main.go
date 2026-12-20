package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/AlexAli29/gospec"
)

func main() {
	tags := flag.String("tags", "", "application tags")
	flag.Parse()
	spec := gospec.New().Dir("../groups").BuildTags(*tags).
		Title("Product groups").Version("1.0.0").
		Requests(gospec.RequiredByDefault(false), gospec.NullablePointers(true)).
		Responses(gospec.RequiredByDefault(true), gospec.RespectOmitEmpty(true), gospec.NullablePointers(true), gospec.NullableSlices(false), gospec.NullableMaps(false)).
		Alias("example.org/groups/models", "ProductGroup", "ProductGroup").
		Alias("example.org/groups/archive", "ProductGroup", "ArchivedGroup").
		ValidationTags("binding", "validate").Strict(true).Writer(os.Stdout)
	if err := spec.Generate(context.Background()); err != nil {
		log.Fatal(err)
	}
}
