package main

import (
	"bytes"
	"testing"

	"github.com/AlexAli29/gospec"
)

func TestEmbeddedContract(t *testing.T) {
	for _, pattern := range []string{"./api", "./..."} {
		got, _, err := gospec.New().Packages(pattern).Strict(true).Build(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, spec) {
			t.Fatalf("%s differs from embedded specification. Run go generate ./examples/swaggerui", pattern)
		}
	}
}
