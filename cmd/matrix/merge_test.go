package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMerge(t *testing.T) {
	base := report{"tree", "os", "go", "node", []result{{ID: "one/f", Status: "NOT_RUN"}, {ID: "two/f", Status: "NOT_RUN"}}}
	write := func(id int, mutate func(*report)) string {
		t.Helper()
		dir := t.TempDir()
		r := base
		r.Results = append([]result(nil), base.Results...)
		v := &r.Results[id]
		v.Log = logName(v.ID)
		v.Status = "PASS"
		v.Seconds = 1
		if err := os.Mkdir(filepath.Join(dir, "logs"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, v.Log), []byte("Contract SHA256 example\nPASS "+v.ID+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if mutate != nil {
			mutate(&r)
		}
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "matrix.json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	a, b := write(0, nil), write(1, nil)
	out := t.TempDir()
	r, err := mergeReports(base, []string{b, a}, out)
	if err != nil || len(r.Results) != 2 {
		t.Fatal(err)
	}
	for _, v := range r.Results {
		if _, err := evidence(out, v); err != nil {
			t.Fatal(err)
		}
	}
	for _, dirs := range [][]string{
		{a, a}, {a, write(1, func(r *report) { r.Tree = "stale" })},
		{write(0, func(r *report) { r.Results[1] = r.Results[0] })},
		{write(0, func(r *report) { r.Results[0].Codegen = "other" })},
		{write(0, func(r *report) { r.Results[0].Log = "../../bad" })},
		{write(0, func(r *report) { r.Results[0].Status = "typo" })},
	} {
		if _, err := mergeReports(base, dirs, t.TempDir()); err == nil {
			t.Fatal("accepted bad shard")
		}
	}
}
