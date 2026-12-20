package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCLI(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	out := filepath.Join(dir, "doc.json")
	check := func(want int, args ...string) {
		t.Helper()
		got, err := run(ctx, args)
		if got != want {
			t.Fatal(args, got, err)
		}
	}
	check(0, "generate", "-strict", "-dir", "../../testdata/http", "-o", out)
	check(0, "validate", out)
	check(0, "diff", out, out)
	check(0, "explain", "-dir", "../../testdata/http", "Input")
	check(0, "init", "-dir", dir)
	check(1, "init", "-dir", dir)
	check(2, "missing")
	check(1, "generate", "-strict", "-dir", dir, "-o", out)
	if _, err := os.Stat(out); err != nil {
		t.Fatal(err)
	}
}
