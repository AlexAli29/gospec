package main

import (
	"encoding/json"
	"net/http"
)

type Input struct {
	Name string `json:"name"`
}
type Result struct {
	Code int `json:"code"`
}
type unrelated struct{}

func (unrelated) GET(s string, h http.HandlerFunc) {}
func init()                                        { panic("the analyzer must never run this package") }
func save(w http.ResponseWriter, r *http.Request) {
	var v Input
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		http.Error(w, "bad", 400)
		return
	}
	w.WriteHeader(201)
	w.WriteHeader(202)
	json.NewEncoder(w).Encode(Result{1})
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /items/{id}", save)
	unrelated{}.GET("/ghost", save)
}
