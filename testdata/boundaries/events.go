package main

import (
	"encoding/json"
	"net/http"
)

// Empty slices and nil are intentionally distinct on the wire.
type Branch struct {
	Name     string   `json:"name"`
	Children []Branch `json:"children"`
}

type CreatedKind string
type RemovedKind string
type Created struct {
	Kind CreatedKind `json:"kind"`
	Root Branch      `json:"root"`
}
type Removed struct {
	Kind   RemovedKind `json:"kind"`
	Reason string      `json:"reason"`
}

func events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.URL.RequestURI())
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Query().Get("kind") == "removed" {
		json.NewEncoder(w).Encode(Removed{"removed", "expired"})
		return
	}
	json.NewEncoder(w).Encode(Created{"created", Branch{"root", []Branch{{"empty", []Branch{}}, {"nil", nil}}}})
}
