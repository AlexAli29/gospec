package registry

import (
	"os"
	"testing"
)

func TestInventory(t *testing.T) {
	b, err := os.ReadFile("../../PLAN.md")
	if err != nil || Plan() != string(b) {
		t.Fatalf("registry drift: review PLAN.md (%v)", err)
	}
	seen := map[string]bool{}
	for _, id := range Cells() {
		if seen[id] {
			t.Fatal(id)
		}
		seen[id] = true
	}
	if len(seen) != 44*22 || len(Scenarios) != 17 || len(Common) != 5 {
		t.Fatalf("scope changed: %d cells", len(seen))
	}
}
