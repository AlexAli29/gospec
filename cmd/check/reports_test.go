package main

import (
	"strings"
	"testing"
)

func TestCoverageByPackage(t *testing.T) {
	c, err := countStatements([]byte("mode: atomic\nsample.org/mod/a.go:1.1,2.2 13 2\nsample.org/mod/b.go:1.1,2.2 4 0\nsample.org/mod/cmd/app/main.go:3.1,3.2 1 1\n"))
	if err != nil || len(c) != 2 || c["sample.org/mod"] != (statementCounts{17, 13}) || c["sample.org/mod/cmd/app"] != (statementCounts{1, 1}) {
		t.Fatal(c, err)
	}
	for _, bad := range []string{"", "pkg/source.go 1 1", "pkg/source.go:1.2,3.4 1 -1", "pkg/source.go:1.2,3.4 x 2"} {
		if _, err := countStatements([]byte(bad)); err == nil {
			t.Error(bad)
		}
	}
}

func TestScanArguments(t *testing.T) {
	t.Setenv("GOSPEC_VULNDB", "")
	if got := strings.Join(scanArguments(), " "); got != "-show verbose ./..." {
		t.Fatal(got)
	}
	t.Setenv("GOSPEC_VULNDB", "file:///tmp/Go%20database")
	if got := strings.Join(scanArguments(), " "); got != "-db file:///tmp/Go%20database -show verbose ./..." {
		t.Fatal(got)
	}
}
