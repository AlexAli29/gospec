// Package api owns the service routes independently of the embedded contract.
package api

import (
	"encoding/json"
	"net/http"
)

type Greeting struct {
	Message string `json:"message"`
}

// Greet a visitor.
func hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(Greeting{Message: "Hello, " + r.PathValue("name") + "!"})
}

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /hello/{name}", hello)
}
